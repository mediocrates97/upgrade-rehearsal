// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
)

func TestDoctor(t *testing.T) {
	tests := []struct {
		name      string
		responses []execx.Response
		wantCode  int
		want      string
	}{
		{
			name: "all available", wantCode: 0,
			responses: []execx.Response{
				{Result: execx.Result{Stdout: []byte("Docker version 29\n")}},
				{Result: execx.Result{Stdout: []byte("Docker Compose version v5\n")}},
				{Result: execx.Result{Stdout: []byte("29.10.1\n")}},
			},
			want: "PASS docker: Docker version 29\nPASS compose: Docker Compose version v5\nPASS daemon: 29.10.1\n",
		},
		{
			name: "daemon down", wantCode: 3,
			responses: []execx.Response{
				{Result: execx.Result{Stdout: []byte("Docker version 29")}},
				{Result: execx.Result{Stdout: []byte("Docker Compose version v5")}},
				{Err: errors.New("connection refused")},
			},
			want: "PASS docker: Docker version 29\nPASS compose: Docker Compose version v5\nFAIL daemon: unavailable; start Docker Desktop or the Docker daemon and check access\n",
		},
		{
			name: "tools absent", wantCode: 3,
			responses: []execx.Response{
				{Err: errors.New("not found")},
				{Err: errors.New("not found")},
				{Err: errors.New("not found")},
			},
			want: "FAIL docker: unavailable; install Docker Desktop or Docker Engine and add docker to PATH\n" +
				"FAIL compose: unavailable; install the Docker Compose plugin\n" +
				"FAIL daemon: unavailable; start Docker Desktop or the Docker daemon and check access\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &execx.Fake{Responses: tt.responses}
			var output bytes.Buffer
			if code := doctor(context.Background(), fake, &output); code != tt.wantCode {
				t.Errorf("doctor exit code = %d, want %d", code, tt.wantCode)
			}
			if diff := cmp.Diff(tt.want, output.String()); diff != "" {
				t.Errorf("doctor output mismatch (-want +got):\n%s", diff)
			}
			wantArgs := [][]string{{"--version"}, {"compose", "version"}, {"info", "--format", "{{.ServerVersion}}"}}
			if len(fake.Calls) != len(wantArgs) {
				t.Fatalf("got %d command calls, want %d", len(fake.Calls), len(wantArgs))
			}
			for i, call := range fake.Calls {
				if call.Program != "docker" || !cmp.Equal(call.Args, wantArgs[i]) {
					t.Errorf("call %d = %+v, want docker %v", i, call, wantArgs[i])
				}
			}
		})
	}
}

func TestDoctorCommandExit(t *testing.T) {
	fake := &execx.Fake{Responses: []execx.Response{{Err: errors.New("missing")}, {Err: errors.New("missing")}, {Err: errors.New("missing")}}}
	command := newDoctorCommand(fake)
	command.SilenceUsage = true
	command.SilenceErrors = true
	var output bytes.Buffer
	command.SetOut(&output)
	err := command.ExecuteContext(context.Background())
	var exit commandExit
	if !errors.As(err, &exit) || int(exit) != 3 {
		t.Errorf("command error = %v, want exit 3", err)
	}
}

func TestDoctorHelm(t *testing.T) {
	var output bytes.Buffer
	if code := doctorHelm(t.Context(), &execx.Fake{}, "", &output); code != 3 || output.String() != "FAIL context: unavailable; name target.helm.kubeContext or pass --kube-context\n" {
		t.Fatalf("missing context = %d, %q", code, output.String())
	}
	fake := &execx.Fake{Responses: []execx.Response{
		{Result: execx.Result{Stdout: []byte("v4.3.2\n")}},
		{Result: execx.Result{Stdout: []byte("Client Version: v1.36\nKustomize Version: v5.8\n")}},
		{Result: execx.Result{Stdout: []byte("namespace/default\n")}},
	}}
	output.Reset()
	if code := doctorHelm(t.Context(), fake, "kind-test", &output); code != 0 {
		t.Fatalf("doctorHelm = %d, %q", code, output.String())
	}
	if !bytes.Contains(output.Bytes(), []byte("PASS kubectl: Client Version: v1.36 Kustomize Version: v5.8\n")) {
		t.Errorf("kubectl check was not one line: %q", output.String())
	}
	wantArgs := [][]string{
		{"version", "--short", "--kube-context", "kind-test", "--namespace", "default"},
		{"--context", "kind-test", "--namespace", "default", "version", "--client"},
		{"--context", "kind-test", "--namespace", "default", "get", "namespace", "default", "-o", "name"},
	}
	for i, call := range fake.Calls {
		if diff := cmp.Diff(wantArgs[i], call.Args); diff != "" {
			t.Errorf("call %d (-want +got):\n%s", i, diff)
		}
	}
	fake = &execx.Fake{Responses: []execx.Response{{Result: execx.Result{}}, {Result: execx.Result{}}, {Result: execx.Result{ExitCode: 1}}}}
	output.Reset()
	if code := doctorHelm(t.Context(), fake, "missing-context", &output); code != 3 || !bytes.Contains(output.Bytes(), []byte("FAIL context:")) {
		t.Errorf("missing named context = %d, %q", code, output.String())
	}
}
