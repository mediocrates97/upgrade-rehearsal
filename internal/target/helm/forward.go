// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package helm

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

const forwardReadyTimeout = 10 * time.Second

// PortForward opens a localhost route to a service only in this namespace.
// It waits for kubectl's ready line before returning and always stops the
// process on setup failure, caller cancellation, or Close.
func (h *Helm) PortForward(ctx context.Context, service string, port int) (target.Forward, error) {
	if !h.created {
		return target.Forward{}, fmt.Errorf("port-forward: namespace was not created")
	}
	if service == "" || strings.Contains(service, "/") || port < 1 || port > 65535 {
		return target.Forward{}, fmt.Errorf("port-forward: provide a service name and port from 1 to 65535")
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return target.Forward{}, fmt.Errorf("choose port-forward port: %w", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		return target.Forward{}, fmt.Errorf("release port-forward port: %w", err)
	}
	localPort := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	forwardCtx, cancel := context.WithCancel(ctx)
	notices := make(chan []byte, 16)
	done := make(chan error, 1)
	args := []string{"--context", h.config.KubeContext, "--namespace", h.namespace, "port-forward", "--address", "127.0.0.1", "service/" + service, localPort + ":" + strconv.Itoa(port)}
	go func() {
		result, runErr := h.runner.Run(forwardCtx, execx.Cmd{Program: "kubectl", Args: args, Dir: h.config.ManifestDir, OutputNotify: notices})
		if runErr == nil && result.ExitCode != 0 {
			runErr = fmt.Errorf("kubectl port-forward exited %d: %s", result.ExitCode, boundedForwardError(result.Stderr))
		}
		done <- runErr
	}()
	var once sync.Once
	stop := func() error {
		var stopErr error
		once.Do(func() {
			cancel()
			if err := <-done; err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				stopErr = err
			}
		})
		return stopErr
	}
	timer := time.NewTimer(forwardReadyTimeout)
	defer timer.Stop()
	ready := "Forwarding from " + address + " -> "
	var output strings.Builder
	for {
		select {
		case chunk := <-notices:
			if output.Len()+len(chunk) > 1024 {
				output.Reset()
			}
			_, _ = output.Write(chunk)
			if strings.Contains(output.String(), ready) {
				return target.Forward{Address: address, Close: stop}, nil
			}
		case err := <-done:
			cancel()
			if err == nil {
				err = fmt.Errorf("kubectl exited before the port-forward became ready")
			}
			return target.Forward{}, fmt.Errorf("start port-forward: %w", err)
		case <-ctx.Done():
			_ = stop()
			return target.Forward{}, fmt.Errorf("start port-forward: %w", ctx.Err())
		case <-timer.C:
			_ = stop()
			return target.Forward{}, fmt.Errorf("start port-forward: timed out waiting for kubectl readiness")
		}
	}
}

func boundedForwardError(stderr []byte) string {
	message := strings.TrimSpace(string(stderr))
	if len(message) > 512 {
		message = message[:512]
	}
	return message
}

var _ target.PortForwarder = (*Helm)(nil)
