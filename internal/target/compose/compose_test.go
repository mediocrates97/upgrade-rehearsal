// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package compose

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

func testConfig() Config {
	return Config{ManifestDir: "/tmp/rehearsal", File: "compose.yaml", VersionEnv: "APP_VERSION", PathID: "path-0-1", InstallTimeout: time.Minute, UpgradeTimeout: 2 * time.Minute}
}

func TestVariantComposeLayersAndEnvironment(t *testing.T) {
	fake := &execx.Fake{Responses: []execx.Response{{Result: execx.Result{}}}}
	config := testConfig()
	config.VariantFiles = []string{"/tmp/rehearsal/db.yaml", "/tmp/rehearsal/custom.yaml"}
	config.Env = map[string]string{"DB_TYPE": "default"}
	config.Versions = map[string]VersionConfig{"2": {Env: map[string]string{"DB_TYPE": "version"}}}
	config.VariantEnv = map[string]string{"DB_TYPE": "postgres"}
	instance, err := newWithProject(fake, config, "rehearse-test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := instance.runVersion(t.Context(), "2", "config", "--services"); err != nil {
		t.Fatal(err)
	}
	want := []string{"compose", "-p", "rehearse-test", "-f", "/tmp/rehearsal/compose.yaml", "-f", "/tmp/rehearsal/db.yaml", "-f", "/tmp/rehearsal/custom.yaml", "--project-directory", "/tmp/rehearsal", "config", "--services"}
	if diff := cmp.Diff(want, fake.Calls[0].Args); diff != "" {
		t.Errorf("args (-want +got):\n%s", diff)
	}
	if !slices.Contains(fake.Calls[0].Env, "DB_TYPE=postgres") {
		t.Errorf("env = %v", fake.Calls[0].Env)
	}
}

func TestComposeImagesUsesContainerIdentity(t *testing.T) {
	fake := &execx.Fake{Responses: []execx.Response{
		{Result: execx.Result{Stdout: []byte("a\nb\n")}},
		{Result: execx.Result{Stdout: []byte(`{"service":"app","container":"/app-1","reference":"registry:5000/app:2","id":"sha256:local","manifest":{"digest":"sha256:manifest"},"state":"running"}
{"service":"db","container":"/db-1","reference":"db","id":"sha256:db","manifest":null,"state":"exited"}`)}},
		{Result: execx.Result{Stdout: []byte(`["docker.io/library/db@sha256:registry"]`)}},
	}}
	instance, err := newWithProject(fake, testConfig(), "rehearse-test")
	if err != nil {
		t.Fatal(err)
	}
	got, err := instance.Images(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []target.Image{
		{Service: "app", Container: "app-1", Name: "registry:5000/app", Tag: "2", ImageID: "sha256:local", Digest: "sha256:manifest"},
		{Service: "db", Container: "db-1", Name: "db", Tag: "latest", Digest: "sha256:registry", ImageID: "sha256:db"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("images (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"container", "inspect", "--format", imageInspectFormat, "--", "a", "b"}, fake.Calls[1].Args); diff != "" {
		t.Errorf("inspect args (-want +got):\n%s", diff)
	}
}

func TestSnapshotUsesComposePs(t *testing.T) {
	fake := &execx.Fake{Responses: []execx.Response{{Result: execx.Result{Stdout: []byte("db running\n")}}}}
	instance, err := newWithProject(fake, testConfig(), "rehearse-path-0-1-test")
	if err != nil {
		t.Fatal(err)
	}
	got, err := instance.Snapshot(context.Background())
	if err != nil || string(got) != "db running\n" {
		t.Errorf("snapshot = %q, %v", got, err)
	}
	if len(fake.Calls) != 1 || !cmp.Equal(fake.Calls[0].Args[len(fake.Calls[0].Args)-2:], []string{"ps", "--all"}) {
		t.Errorf("calls = %+v", fake.Calls)
	}
}

func TestComposeCommands(t *testing.T) {
	fake := &execx.Fake{Responses: []execx.Response{
		{Result: execx.Result{ExitCode: 0}}, // install pull
		{Result: execx.Result{ExitCode: 0}}, // install up
		{Result: execx.Result{ExitCode: 0}}, // upgrade pull
		{Result: execx.Result{ExitCode: 0}}, // stop old version
		{Result: execx.Result{Stdout: []byte("app\nlegacy\n")}},
		{Result: execx.Result{Stdout: []byte("app\nsidecar\n")}},
		{Result: execx.Result{ExitCode: 0}}, // remove old service and its anonymous volumes
		{Result: execx.Result{ExitCode: 0}}, // upgrade up
		{Result: execx.Result{ExitCode: 0}}, // validate Compose configuration
		{Result: execx.Result{Stdout: []byte("container-2 com.docker.compose.container-number=2\ncontainer-1 com.docker.compose.container-number=1\n")}},
		{Result: execx.Result{Stdout: engineReply(`{"Id":"exec-id"}`)}},
		{Result: execx.Result{Stdout: []byte("HTTP/1.1 101 UPGRADED\r\n\r\n\x01\x00\x00\x00\x00\x00\x00\x041\n2\n")}},
		{Result: execx.Result{Stdout: engineReply(`{"Running":false,"ExitCode":0,"Pid":123}`)}},
		{Result: execx.Result{ExitCode: 0, Stdout: []byte("out\n"), Stderr: []byte("err\n")}},
		{Result: execx.Result{ExitCode: 0}}, // teardown version 2
		{Result: execx.Result{ExitCode: 0}}, // teardown version 1
	}}
	config := testConfig()
	config.Env = map[string]string{"SHARED": "base", "MESSAGE": "one"}
	config.Versions = map[string]VersionConfig{"2": {File: "compose.v2.yaml", Env: map[string]string{"MESSAGE": "two", "NEW": "enabled"}}}
	instance, err := newWithProject(fake, config, "rehearse-path-0-1-test")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := instance.Install(ctx, "1"); err != nil {
		t.Fatal(err)
	}
	if err := instance.Upgrade(ctx, "2"); err != nil {
		t.Fatal(err)
	}
	if instance.DowntimeStarted().IsZero() {
		t.Error("upgrade did not record old stop time")
	}
	stdin := strings.NewReader("input")
	result, err := instance.Exec(ctx, "app", []string{"cat", "/data/versions"}, stdin)
	if err != nil || string(result.Stdout) != "1\n2\n" {
		t.Errorf("Exec result = %+v, err = %v", result, err)
	}
	var logs bytes.Buffer
	if err := instance.Logs(ctx, &logs); err != nil || logs.String() != "out\nerr\n" {
		t.Errorf("Logs = %q, err = %v", logs.String(), err)
	}
	if err := instance.Teardown(ctx); err != nil {
		t.Fatal(err)
	}
	prefix := []string{"compose", "-p", "rehearse-path-0-1-test", "-f", "/tmp/rehearsal/compose.yaml", "--project-directory", "/tmp/rehearsal"}
	wantActions := [][]string{
		{"pull", "--policy", "missing"},
		{"up", "-d", "--wait", "--remove-orphans"},
		{"pull", "--policy", "missing"},
		{"stop"},
		{"config", "--services"},
		{"config", "--services"},
		{"rm", "--stop", "--force", "--volumes", "--", "legacy"},
		{"up", "-d", "--wait", "--remove-orphans"},
		{"config", "--quiet"},
		{"ps", "--status", "running", "--format", "{{.ID}} {{.Labels}}", "--", "app"},
		{"system", "dial-stdio"},
		{"system", "dial-stdio"},
		{"system", "dial-stdio"},
		{"logs", "--no-color", "--timestamps"},
		{"down", "--volumes", "--remove-orphans"},
		{"down", "--volumes", "--remove-orphans"},
	}
	if len(fake.Calls) != len(wantActions) {
		t.Fatalf("got %d calls, want %d", len(fake.Calls), len(wantActions))
	}
	for i, call := range fake.Calls {
		wantArgs := append(append([]string(nil), prefix...), wantActions[i]...)
		wantEnv := []string{"APP_VERSION=1", "MESSAGE=one", "SHARED=base"}
		if i == 2 || i == 5 || (i >= 7 && i <= 14) {
			wantArgs[4] = "/tmp/rehearsal/compose.v2.yaml"
			wantEnv = []string{"APP_VERSION=2", "MESSAGE=two", "NEW=enabled", "SHARED=base"}
		}
		if wantActions[i][0] == "system" {
			wantArgs = wantActions[i]
			if call.StdoutSink == nil {
				t.Errorf("call %d does not stream the Engine response", i)
			}
		}
		if diff := cmp.Diff(wantArgs, call.Args); diff != "" {
			t.Errorf("call %d args mismatch (-want +got):\n%s", i, diff)
		}
		if call.Program != "docker" || call.Dir != "/tmp/rehearsal" || !cmp.Equal(call.Env, wantEnv) {
			t.Errorf("call %d command = %+v", i, call)
		}
	}
}

func engineReply(body string) []byte {
	return []byte(fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Length: %d\r\n\r\n%s", len(body), body))
}

func TestComposeFailureKinds(t *testing.T) {
	tests := []struct {
		name      string
		responses []execx.Response
		wantKind  target.FailureKind
		wantText  string
	}{
		{name: "missing image", responses: []execx.Response{{Result: execx.Result{ExitCode: 1, Stderr: []byte("image not found")}}}, wantKind: target.EnvironmentFailure, wantText: `version "missing"`},
		{name: "failed upgrade", responses: []execx.Response{{Result: execx.Result{ExitCode: 0}}, {Result: execx.Result{ExitCode: 1, Stderr: []byte("service unhealthy")}}}, wantKind: target.ApplicationFailure, wantText: "service unhealthy"},
		{name: "runner error", responses: []execx.Response{{Result: execx.Result{ExitCode: 0}}, {Err: errors.New("docker unavailable")}}, wantKind: target.EnvironmentFailure, wantText: "docker unavailable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &execx.Fake{Responses: tt.responses}
			instance, err := newWithProject(fake, testConfig(), "rehearse-test")
			if err != nil {
				t.Fatal(err)
			}
			err = instance.Install(context.Background(), "missing")
			var failure *target.Failure
			if !errors.As(err, &failure) || failure.Kind != tt.wantKind || !strings.Contains(err.Error(), tt.wantText) {
				t.Errorf("failure = %v, want kind %q and text %q", err, tt.wantKind, tt.wantText)
			}
		})
	}
}

func TestProjectNamesAreUniqueAndSafe(t *testing.T) {
	config := testConfig()
	config.PathID = "strange/path#1"
	first, err := New(&execx.Fake{}, config)
	if err != nil {
		t.Fatal(err)
	}
	second, err := New(&execx.Fake{}, config)
	if err != nil {
		t.Fatal(err)
	}
	if first.ProjectName() == second.ProjectName() || !regexp.MustCompile(`^rehearse-[a-z0-9-]+$`).MatchString(first.ProjectName()) {
		t.Errorf("unsafe or repeated project names: %q, %q", first.ProjectName(), second.ProjectName())
	}
}
