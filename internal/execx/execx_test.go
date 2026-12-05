// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package execx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func TestRealRun(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		mode     string
		exitCode int
		stdout   string
		stderr   string
	}{
		{name: "exit code and streams", mode: "basic", exitCode: 7, stdout: "hello|input", stderr: "oops"},
		{name: "output cap", mode: "flood", exitCode: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			result, err := (Real{}).Run(context.Background(), Cmd{
				Program: executable,
				Args:    []string{"-test.run=^TestHelperProcess$", "--", tt.mode},
				Env:     []string{"EXECX_HELPER=1", "EXECX_VALUE=hello"},
				Dir:     dir,
				Stdin:   strings.NewReader("input"),
			})
			if err != nil {
				t.Fatal(err)
			}
			if result.ExitCode != tt.exitCode || result.Killed || result.Duration <= 0 {
				t.Errorf("result metadata = %+v", result)
			}
			if tt.mode == "flood" {
				if !result.StdoutTruncated || result.StderrTruncated {
					t.Errorf("truncation flags = %t, %t", result.StdoutTruncated, result.StderrTruncated)
				}
				if len(result.Stdout) != MaxOutputBytes || len(result.Stderr) != MaxOutputBytes {
					t.Errorf("capped lengths = %d, %d", len(result.Stdout), len(result.Stderr))
				}
			} else if !strings.Contains(string(result.Stdout), tt.stdout) || string(result.Stderr) != tt.stderr || !strings.Contains(string(result.Stdout), dir) {
				t.Errorf("stdout = %q, stderr = %q", result.Stdout, result.Stderr)
			}
		})
	}
}

func TestRealRunOutputNotification(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	notices := make(chan []byte, 8)
	_, err = (Real{}).Run(t.Context(), Cmd{Program: executable, Args: []string{"-test.run=^TestHelperProcess$", "--", "basic"}, Env: []string{"EXECX_HELPER=1", "EXECX_VALUE=hello"}, OutputNotify: notices})
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	for len(notices) > 0 {
		_, _ = output.Write(<-notices)
	}
	if !strings.Contains(output.String(), "hello") || !strings.Contains(output.String(), "oops") {
		t.Errorf("notifications = %q", output.String())
	}
}

func TestRealRunCancellation(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "ready")
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	type outcome struct {
		result Result
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		result, err := (Real{}).Run(ctx, Cmd{
			Program: executable,
			Args:    []string{"-test.run=^TestHelperProcess$", "--", "ignore-interrupt"},
			Env:     []string{"EXECX_HELPER=1", "EXECX_READY=" + ready},
		})
		done <- outcome{result, err}
	}()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("helper did not become ready")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	got := <-done
	if !errors.Is(got.err, context.Canceled) || !got.result.Killed {
		t.Errorf("cancellation result = %+v, err = %v", got.result, got.err)
	}
}

func TestRealRunCancellationWithInheritedOutput(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	ready := make(chan []byte, 1)
	done := make(chan error, 1)
	go func() {
		_, err := (Real{}).Run(ctx, Cmd{
			Program: executable, Args: []string{"-test.run=^TestHelperProcess$", "--", "inherit-output"},
			Env: []string{"EXECX_HELPER=1", "GORACE=atexit_sleep_ms=0"}, OutputNotify: ready,
		})
		done <- err
	}()
	select {
	case notice := <-ready:
		pid, err := strconv.Atoi(strings.TrimSpace(string(notice)))
		if err != nil || pid <= 0 {
			t.Fatalf("invalid helper PID %q", notice)
		}
		t.Cleanup(func() {
			if process, err := os.FindProcess(pid); err == nil {
				_ = process.Kill()
				_ = process.Release()
			}
		})
	case err := <-done:
		t.Fatalf("helper exited before it was ready: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("helper did not become ready")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation error = %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("cancellation waited for a descendant's inherited output pipe")
	}
}

func TestFakeRun(t *testing.T) {
	fake := &Fake{Responses: []Response{{Result: Result{ExitCode: 7}}, {Err: errors.New("launch failed")}}}
	command := Cmd{Program: "docker", Args: []string{"compose", "up"}, Env: []string{"VERSION=1"}}
	first, err := fake.Run(context.Background(), command)
	if err != nil || first.ExitCode != 7 {
		t.Errorf("first result = %+v, err = %v", first, err)
	}
	command.Args[0] = "changed"
	command.Env[0] = "changed"
	if diff := cmp.Diff([]string{"compose", "up"}, fake.Calls[0].Args); diff != "" {
		t.Errorf("recorded args changed (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"VERSION=1"}, fake.Calls[0].Env); diff != "" {
		t.Errorf("recorded env changed (-want +got):\n%s", diff)
	}
	if _, err := fake.Run(context.Background(), command); err == nil || err.Error() != "launch failed" {
		t.Errorf("second error = %v", err)
	}
	if _, err := fake.Run(context.Background(), command); err == nil {
		t.Error("unscripted call should fail")
	}
}

func TestHelperProcess(_ *testing.T) {
	if os.Getenv("EXECX_HELPER") != "1" {
		return
	}
	mode := os.Args[len(os.Args)-1]
	switch mode {
	case "basic":
		cwd, _ := os.Getwd()
		input, _ := io.ReadAll(os.Stdin)
		_, _ = fmt.Fprintf(os.Stdout, "%s|%s|%s", os.Getenv("EXECX_VALUE"), input, cwd)
		_, _ = fmt.Fprint(os.Stderr, "oops")
		os.Exit(7)
	case "flood":
		_, _ = fmt.Fprint(os.Stdout, strings.Repeat("x", MaxOutputBytes+100))
		_, _ = fmt.Fprint(os.Stderr, strings.Repeat("y", MaxOutputBytes))
		os.Exit(0)
	case "ignore-interrupt":
		interrupts := make(chan os.Signal, 1)
		signal.Notify(interrupts, os.Interrupt)
		if err := os.WriteFile(os.Getenv("EXECX_READY"), []byte("ready"), 0o600); err != nil { //nolint:gosec // The parent test supplies a path inside its private directory.
			os.Exit(8)
		}
		<-interrupts
		time.Sleep(10 * time.Second)
		os.Exit(0)
	case "inherit-output":
		interrupts := make(chan os.Signal, 1)
		signal.Notify(interrupts, os.Interrupt)
		child := exec.Command(os.Args[0], "-test.run=^TestHelperProcess$", "--", "hold-output") //nolint:gosec // This invokes the current test binary.
		child.Stdout, child.Stderr = os.Stdout, os.Stderr
		if err := child.Start(); err != nil {
			os.Exit(8)
		}
		_, _ = fmt.Fprintln(os.Stdout, child.Process.Pid)
		<-interrupts
		os.Exit(0)
	case "hold-output":
		time.Sleep(8 * time.Second)
		os.Exit(0)
	}
}
