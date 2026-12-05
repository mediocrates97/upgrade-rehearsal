// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package compose

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

// Exec runs a command without a TTY. Only a completed Engine exec can supply
// a command exit code. Compose and Engine errors stay environment failures.
func (c *Compose) Exec(ctx context.Context, service string, argv []string, stdin io.Reader) (result target.ExecResult, err error) {
	started := time.Now()
	defer func() {
		result.Duration = time.Since(started)
		if err != nil && result.ExitCode < 0 {
			err = &target.Failure{Kind: target.EnvironmentFailure, Operation: "exec", Err: err}
		}
	}()
	result.ExitCode = -1
	container, err := c.execContainer(ctx, service)
	if err != nil {
		return result, err
	}
	create := struct {
		AttachStdin  bool
		AttachStdout bool
		AttachStderr bool
		Cmd          []string
	}{AttachStdin: stdin != nil, AttachStdout: true, AttachStderr: true, Cmd: argv}
	var instance struct{ ID string }
	if err := c.engineJSON(ctx, http.MethodPost, "/containers/"+url.PathEscape(container)+"/exec", create, &instance); err != nil {
		return result, fmt.Errorf("create docker exec: %w", err)
	}
	if instance.ID == "" {
		return result, fmt.Errorf("docker did not return an exec id")
	}
	resource := "/exec/" + url.PathEscape(instance.ID)
	if err := c.engineRequest(ctx, http.MethodPost, resource+"/start", struct{ Tty bool }{}, &engineAttach{stdin: stdin, result: &result}, nil); err != nil {
		return result, fmt.Errorf("start or read docker exec: %w", err)
	}
	var status struct {
		Running  bool
		ExitCode *int
		Pid      int
	}
	if err := c.engineJSON(ctx, http.MethodGet, resource+"/json", nil, &status); err != nil {
		return result, fmt.Errorf("inspect docker exec: %w", err)
	}
	// The Engine can assign an exit code to a failed OCI launch, but an
	// exec that never acquired a process ID did not run the command.
	if status.Pid == 0 {
		return result, fmt.Errorf("docker did not start the command: %.512s", result.Stderr)
	}
	if status.Running || status.ExitCode == nil || *status.ExitCode < 0 {
		return result, fmt.Errorf("docker did not report a completed exec")
	}
	result.ExitCode = *status.ExitCode
	if result.ExitCode != 0 {
		return result, &target.Failure{Kind: target.ApplicationFailure, Operation: "exec", Err: fmt.Errorf("command exited %d", result.ExitCode)}
	}
	return result, nil
}

func (c *Compose) execContainer(ctx context.Context, service string) (string, error) {
	// Compose ps can find containers by project label even if its file is invalid.
	if _, err := c.run(ctx, "config", "--quiet"); err != nil {
		return "", err
	}
	const format = "{{.ID}} {{.Labels}}"
	containers, err := c.run(ctx, "ps", "--status", "running", "--format", format, "--", service)
	if err != nil {
		return "", err
	}
	if containers.StdoutTruncated {
		return "", fmt.Errorf("compose container list was cut")
	}
	var id string
	var lowest int
	for line := range strings.SplitSeq(strings.TrimSpace(string(containers.Stdout)), "\n") {
		containerID, labels, _ := strings.Cut(line, " ")
		if containerID == "" {
			continue
		}
		for label := range strings.SplitSeq(labels, ",") {
			number, ok := strings.CutPrefix(label, "com.docker.compose.container-number=")
			if !ok {
				continue
			}
			index, parseErr := strconv.Atoi(number)
			if parseErr == nil && index > 0 && (lowest == 0 || index < lowest) {
				id, lowest = containerID, index
			}
		}
	}
	if id == "" {
		return "", fmt.Errorf("service %q is not running", service)
	}
	return id, nil
}

type engineAttach struct {
	stdin  io.Reader
	result *target.ExecResult
}

func (c *Compose) engineJSON(ctx context.Context, method, path string, payload, destination any) error {
	return c.engineRequest(ctx, method, path, payload, nil, destination)
}

// The CLI tunnel uses the same Docker context, credentials and environment as
// Compose. Keep its input open until the daemon has accepted the HTTP request.
func (c *Compose) engineRequest(ctx context.Context, method, path string, payload any, attach *engineAttach, destination any) error {
	request, err := engineHTTP(ctx, method, path, payload, attach != nil)
	if err != nil {
		return err
	}
	var header bytes.Buffer
	if err := request.Write(&header); err != nil {
		return fmt.Errorf("encode docker request: %w", err)
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	toDocker, send := io.Pipe()
	defer func() { _ = send.Close() }()
	receive, fromDocker := io.Pipe()
	defer func() { _ = receive.Close() }()
	attached := make(chan struct{})
	inputDone := make(chan error, 1)
	go func() {
		if _, err := header.WriteTo(send); err != nil {
			inputDone <- err
			return
		}
		if attach != nil {
			select {
			case <-attached:
				if attach.stdin != nil {
					_, err := io.Copy(send, attach.stdin)
					inputDone <- err
				}
				_ = send.Close()
			case <-ctx.Done():
			}
		}
	}()
	tunnelDone := make(chan error, 1)
	go func() {
		got, err := c.runner.Run(ctx, execx.Cmd{
			Program: "docker", Args: []string{"system", "dial-stdio"},
			Dir: c.config.ManifestDir, Env: c.environment(c.lastVersion), Stdin: toDocker, StdoutSink: fromDocker,
		})
		if attach != nil {
			attach.result.Killed = got.Killed
		}
		if err == nil && got.ExitCode != 0 {
			err = fmt.Errorf("docker daemon connection exited %d: %.512s", got.ExitCode, got.Stderr)
		}
		_ = fromDocker.CloseWithError(err)
		tunnelDone <- err
	}()
	buffered := bufio.NewReader(receive)
	err = readEngineResponse(request, buffered, attached, attach, destination)
	_ = send.Close()
	if err != nil {
		_ = receive.Close()
		cancel()
	}
	if tunnelErr := <-tunnelDone; err == nil {
		err = tunnelErr
	}
	select {
	case inputErr := <-inputDone:
		if err == nil && inputErr != nil && !errors.Is(inputErr, io.ErrClosedPipe) {
			err = fmt.Errorf("send docker command input: %w", inputErr)
		}
	default:
	}
	return err
}

func engineHTTP(ctx context.Context, method, path string, payload any, attach bool) (*http.Request, error) {
	var body io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("encode docker request body: %w", err)
		}
		body = bytes.NewReader(data)
	}
	request, err := http.NewRequestWithContext(ctx, method, "http://docker"+path, body)
	if err != nil {
		return nil, fmt.Errorf("create docker request: %w", err)
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if attach {
		request.Header.Set("Connection", "Upgrade")
		request.Header.Set("Upgrade", "tcp")
	} else {
		request.Close = true
	}
	return request, nil
}

func readEngineResponse(request *http.Request, buffered *bufio.Reader, attached chan<- struct{}, attach *engineAttach, destination any) error {
	response, err := http.ReadResponse(buffered, request)
	if err != nil {
		return fmt.Errorf("read docker daemon response: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	if attach != nil && response.StatusCode == http.StatusSwitchingProtocols {
		close(attached)
		return readExecStreams(buffered, attach.result)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, 512))
		return fmt.Errorf("docker daemon returned %s: %s", response.Status, strings.TrimSpace(string(detail)))
	}
	if attach != nil {
		return fmt.Errorf("docker daemon did not switch to an attached exec stream")
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, execx.MaxOutputBytes)).Decode(destination); err != nil {
		return fmt.Errorf("decode docker daemon response: %w", err)
	}
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		return fmt.Errorf("drain docker daemon response: %w", err)
	}
	return nil
}

func readExecStreams(stream io.Reader, result *target.ExecResult) error {
	// Docker frames non-TTY output with a stream number and a big-endian size.
	var header [8]byte
	for {
		if _, err := io.ReadFull(stream, header[:]); err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("read docker exec frame: %w", err)
		}
		size := int64(binary.BigEndian.Uint32(header[4:]))
		switch header[0] {
		case 1:
			if err := captureExecFrame(stream, size, &result.Stdout, &result.StdoutTruncated); err != nil {
				return err
			}
		case 2:
			if err := captureExecFrame(stream, size, &result.Stderr, &result.StderrTruncated); err != nil {
				return err
			}
		case 3:
			message, _ := io.ReadAll(io.LimitReader(stream, min(size, 512)))
			return fmt.Errorf("docker exec stream failed: %s", strings.TrimSpace(string(message)))
		default:
			return fmt.Errorf("unknown docker exec stream %d", header[0])
		}
	}
}

func captureExecFrame(stream io.Reader, size int64, captured *[]byte, truncated *bool) error {
	remaining := min(size, int64(execx.MaxOutputBytes-len(*captured)))
	// Read only the bounded prefix with allocation proportional to that prefix.
	buf, err := io.ReadAll(io.LimitReader(stream, remaining))
	if err != nil {
		return fmt.Errorf("read docker exec output: %w", err)
	}
	*captured = append(*captured, buf...)
	*truncated = *truncated || size > remaining
	if int64(len(buf)) != remaining {
		return fmt.Errorf("read docker exec output: %w", io.ErrUnexpectedEOF)
	}
	if _, err := io.CopyN(io.Discard, stream, size-remaining); err != nil {
		return fmt.Errorf("drain docker exec output: %w", err)
	}
	return nil
}
