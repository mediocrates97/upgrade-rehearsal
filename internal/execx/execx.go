// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package execx runs external commands without a shell and bounds their output.
package execx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

// MaxOutputBytes is the maximum captured size of each output stream.
const MaxOutputBytes = 1 << 20

const (
	interruptGrace = 2 * time.Second
	pipeDrainGrace = 500 * time.Millisecond
)

// Cmd specifies one program invocation. Env entries override inherited values.
type Cmd struct {
	Program string
	Args    []string
	Env     []string
	Dir     string
	Stdin   io.Reader
	// StdoutSink receives stdout directly instead of capturing it in Result.
	StdoutSink io.Writer
	// OutputNotify receives bounded output chunks while the process runs.
	// A full channel drops notifications without blocking the process.
	OutputNotify chan<- []byte
}

// Result describes a completed command. Nonzero exit codes are results, not
// runner errors; a runner error means the command could not run or was canceled.
type Result struct {
	ExitCode int
	Stdout   []byte
	Stderr   []byte
	Duration time.Duration
	Killed   bool
	// StdoutTruncated and StderrTruncated report bytes discarded at the capture limit.
	StdoutTruncated bool
	StderrTruncated bool
}

// Runner executes a command and honors context cancellation.
type Runner interface {
	Run(ctx context.Context, command Cmd) (Result, error)
}

// Real runs commands through os/exec without invoking a shell.
type Real struct{}

// Run interrupts a canceled command, then kills it after a short grace period.
func (Real) Run(ctx context.Context, spec Cmd) (result Result, runErr error) {
	started := time.Now()
	defer func() { result.Duration = time.Since(started) }()
	result.ExitCode = -1
	if err := ctx.Err(); err != nil {
		return result, fmt.Errorf("run %s: %w", spec.Program, err)
	}
	if spec.Program == "" {
		return result, fmt.Errorf("run command: provide a program")
	}
	command := exec.Command(spec.Program, spec.Args...) //nolint:gosec // Running the caller's explicit program and argument slice is this package's purpose.
	command.WaitDelay = pipeDrainGrace
	command.Dir = spec.Dir
	command.Stdin = spec.Stdin
	command.Env = append(os.Environ(), spec.Env...)
	stdout := &limitedWriter{notify: spec.OutputNotify}
	stderr := &limitedWriter{notify: spec.OutputNotify}
	command.Stdout = stdout
	if spec.StdoutSink != nil {
		command.Stdout = spec.StdoutSink
	}
	command.Stderr = stderr
	if err := command.Start(); err != nil {
		return result, fmt.Errorf("start %s: %w", spec.Program, err)
	}
	waited := make(chan error, 1)
	go func() { waited <- command.Wait() }()
	var waitErr error
	select {
	case waitErr = <-waited:
	case <-ctx.Done():
		if err := command.Process.Signal(os.Interrupt); err != nil {
			if killErr := command.Process.Kill(); killErr == nil {
				result.Killed = true
			}
			waitErr = <-waited
		} else {
			timer := time.NewTimer(interruptGrace)
			select {
			case waitErr = <-waited:
			case <-timer.C:
				if err := command.Process.Kill(); err == nil {
					result.Killed = true
				}
				waitErr = <-waited
			}
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
		}
	}
	result.Stdout = stdout.bytes
	result.Stderr = stderr.bytes
	result.StdoutTruncated = stdout.truncated
	result.StderrTruncated = stderr.truncated
	if command.ProcessState != nil {
		result.ExitCode = command.ProcessState.ExitCode()
	}
	if err := ctx.Err(); err != nil {
		return result, fmt.Errorf("run %s: %w", spec.Program, err)
	}
	if waitErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(waitErr, &exitErr) {
			return result, fmt.Errorf("wait for %s: %w", spec.Program, waitErr)
		}
	}
	return result, nil
}

type limitedWriter struct {
	bytes     []byte
	truncated bool
	notify    chan<- []byte
}

func (w *limitedWriter) Write(p []byte) (int, error) {
	if w.notify != nil {
		chunk := append([]byte(nil), p[:min(len(p), 4096)]...)
		select {
		case w.notify <- chunk:
		default:
		}
	}
	remaining := MaxOutputBytes - len(w.bytes)
	w.truncated = w.truncated || len(p) > remaining
	if remaining > 0 {
		w.bytes = append(w.bytes, p[:min(len(p), remaining)]...)
	}
	return len(p), nil
}

var _ io.Writer = (*limitedWriter)(nil)
