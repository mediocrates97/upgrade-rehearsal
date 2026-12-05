// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type readingRunner struct {
	fake  *execx.Fake
	input string
}

func (r *readingRunner) Run(ctx context.Context, command execx.Cmd) (execx.Result, error) {
	if command.Stdin != nil {
		data, err := io.ReadAll(command.Stdin)
		if err != nil {
			return execx.Result{}, err
		}
		r.input = string(data)
	}
	return r.fake.Run(ctx, command)
}

type fakeTarget struct {
	result  target.ExecResult
	err     error
	service string
	argv    []string
	input   string
}

func (*fakeTarget) Install(context.Context, string) error { return nil }
func (*fakeTarget) Upgrade(context.Context, string) error { return nil }
func (*fakeTarget) Logs(context.Context, io.Writer) error { return nil }
func (*fakeTarget) Teardown(context.Context) error        { return nil }
func (f *fakeTarget) Exec(_ context.Context, service string, argv []string, stdin io.Reader) (target.ExecResult, error) {
	f.service = service
	f.argv = append([]string(nil), argv...)
	if stdin != nil {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return target.ExecResult{}, err
		}
		f.input = string(data)
	}
	return f.result, f.err
}

func execStep(t *testing.T, spec manifest.Exec) Step {
	t.Helper()
	step, err := New(manifest.Step{Name: "check command", Exec: &spec})
	if err != nil {
		t.Fatal(err)
	}
	return step
}

func TestExecHostArgumentsAndStdin(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "input.txt"), []byte("seed data"), 0o600); err != nil {
		t.Fatal(err)
	}
	fake := &execx.Fake{Responses: []execx.Response{{Result: execx.Result{ExitCode: 0, Stdout: []byte("ready\n")}}}}
	runner := &readingRunner{fake: fake}
	step := execStep(t, manifest.Exec{
		Command: []string{"tool", "--check"}, StdinFile: "input.txt",
		Env:            map[string]string{"Z": "last", "A": "first"},
		StdoutContains: "ready", StdoutEquals: " ready ", StdoutMatches: "^ready",
	})
	outcome := step.Run(context.Background(), Env{Host: runner, ManifestDir: dir})
	if outcome.Status != Passed || runner.input != "seed data" {
		t.Errorf("outcome = %+v, stdin = %q", outcome, runner.input)
	}
	if len(fake.Calls) != 1 {
		t.Fatalf("calls = %d, want 1", len(fake.Calls))
	}
	call := fake.Calls[0]
	if call.Program != "tool" || call.Dir != dir || !cmp.Equal(call.Args, []string{"--check"}) || !cmp.Equal(call.Env, []string{"A=first", "Z=last"}) {
		t.Errorf("host command = %+v", call)
	}
}

func TestExecServiceEnvAndExpectedExit(t *testing.T) {
	failure := &target.Failure{Kind: target.ApplicationFailure, Operation: "exec", Err: errors.New("exit 7")}
	fake := &fakeTarget{result: target.ExecResult{ExitCode: 7, Stdout: []byte("done\n")}, err: failure}
	step := execStep(t, manifest.Exec{
		Service: "app", Command: []string{"/app/check", "--verbose"},
		ExitCode: 7, StdoutContains: "done", Env: map[string]string{"B": "2", "A": "1"},
	})
	outcome := step.Run(context.Background(), Env{Target: fake})
	if outcome.Status != Passed || fake.service != "app" || !cmp.Equal(fake.argv, []string{"env", "A=1", "B=2", "/app/check", "--verbose"}) {
		t.Errorf("outcome = %+v, service = %q, argv = %v", outcome, fake.service, fake.argv)
	}
}

func TestExecExpectations(t *testing.T) {
	tests := []struct {
		name    string
		spec    manifest.Exec
		result  execx.Result
		err     error
		status  Status
		message string
	}{
		{name: "exit", spec: manifest.Exec{Command: []string{"tool"}}, result: execx.Result{ExitCode: 2}, status: Failed, message: "expected 0, got 2"},
		{name: "contains", spec: manifest.Exec{Command: []string{"tool"}, StdoutContains: "ready"}, result: execx.Result{Stdout: []byte("starting")}, status: Failed, message: "stdoutContains"},
		{name: "equals", spec: manifest.Exec{Command: []string{"tool"}, StdoutEquals: "ready"}, result: execx.Result{Stdout: []byte("wrong\n")}, status: Failed, message: "stdoutEquals"},
		{name: "matches", spec: manifest.Exec{Command: []string{"tool"}, StdoutMatches: "^ready"}, result: execx.Result{Stdout: []byte("wrong")}, status: Failed, message: "stdoutMatches"},
		{name: "launch error", spec: manifest.Exec{Command: []string{"tool"}}, err: errors.New("not found"), status: Error, message: "could not run"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &execx.Fake{Responses: []execx.Response{{Result: tt.result, Err: tt.err}}}
			outcome := execStep(t, tt.spec).Run(context.Background(), Env{Host: fake})
			if outcome.Status != tt.status || !strings.Contains(outcome.Message, tt.message) {
				t.Errorf("outcome = %+v, want status %s and message %q", outcome, tt.status, tt.message)
			}
		})
	}
}

func TestExecRejectsInvalidRegex(t *testing.T) {
	_, err := New(manifest.Step{Name: "bad", Exec: &manifest.Exec{Command: []string{"tool"}, StdoutMatches: "["}})
	if err == nil || !strings.Contains(err.Error(), "stdoutMatches") {
		t.Errorf("constructor error = %v", err)
	}
}

func TestExecRejectsCutOutput(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		spec manifest.Exec
	}{
		{name: "matching prefix", spec: manifest.Exec{StdoutEquals: "ready"}},
		{name: "missing suffix", spec: manifest.Exec{StdoutContains: "suffix"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.spec.Command = []string{executable, "-test.run=^TestStepOutputHelper$"}
			tc.spec.Env = map[string]string{"REHEARSE_STEP_OUTPUT_HELPER": "1"}
			got := execStep(t, tc.spec).Run(t.Context(), Env{Host: execx.Real{}})
			if got.Status != Error || !strings.Contains(got.Message, "output was cut") {
				t.Errorf("outcome = %s, %q", got.Status, got.Message)
			}
		})
	}
}

func TestStepOutputHelper(_ *testing.T) {
	if os.Getenv("REHEARSE_STEP_OUTPUT_HELPER") != "1" {
		return
	}
	_, _ = fmt.Fprint(os.Stdout, "ready", strings.Repeat(" ", execx.MaxOutputBytes-len("ready")), "suffix")
	os.Exit(0)
}

func TestExecServiceRejectsCutOutput(t *testing.T) {
	step := execStep(t, manifest.Exec{Service: "app", Command: []string{"tool"}, ExitCode: 7})
	fake := &fakeTarget{
		result: target.ExecResult{ExitCode: 7, Stderr: []byte("warning"), StderrTruncated: true},
		err:    &target.Failure{Kind: target.ApplicationFailure, Err: errors.New("exit 7")},
	}
	got := step.Run(t.Context(), Env{Target: fake})
	if got.Status != Error || !strings.Contains(got.Message, "output was cut") {
		t.Errorf("outcome = %s, %q", got.Status, got.Message)
	}
}
