// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package helm

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target/targettest"
)

func testConfig() Config {
	return Config{ManifestDir: "/tmp/rehearsal", KubeContext: "kind-test", Release: "demo", Chart: "/tmp/rehearsal/chart", VersionMode: "imageTag", ImageTagValue: "image.tag", Values: []string{"/tmp/rehearsal/values.yaml"}, Set: map[string]string{"replicas": "1", "service.type": "ClusterIP"}, PathID: "path-0-1", InstallTimeout: time.Minute, UpgradeTimeout: 2 * time.Minute}
}

func testHelm(t *testing.T, fake *execx.Fake, config Config) *Helm {
	t.Helper()
	h, err := newWithIdentity(fake, config, "rehearse-path-0-1-test", "owned123")
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHelmImagesUsesPodScopeAndRuntimeIdentity(t *testing.T) {
	output := `{"items":[{"metadata":{"name":"demo-pod"},"spec":{"containers":[{"name":"app","image":"demo:2"}]},"status":{"containerStatuses":[
{"name":"app","image":"sha256:config","imageID":"docker-pullable://demo@sha256:manifest"},{"name":"waiting","image":"missing"}],
"initContainerStatuses":[{"name":"init","image":"busybox:1.36","imageID":"containerd://sha256:local"}]}}]}`
	fake := &execx.Fake{Responses: []execx.Response{{Result: execx.Result{Stdout: []byte(output)}}}}
	h := testHelm(t, fake, testConfig())
	h.created = true
	got, err := h.Images(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []target.Image{
		{Service: "demo-pod", Container: "app", Name: "demo", Tag: "2", Digest: "sha256:manifest", ImageID: "docker-pullable://demo@sha256:manifest"},
		{Service: "demo-pod", Container: "init", Name: "busybox", Tag: "1.36", ImageID: "containerd://sha256:local"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("images (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"--context", "kind-test", "--namespace", h.Namespace(), "get", "pods", "-o", "json"}, fake.Calls[0].Args); diff != "" {
		t.Errorf("pod args (-want +got):\n%s", diff)
	}
}

func TestHelmCommands(t *testing.T) {
	responses := make([]execx.Response, 0, 9)
	for range 4 {
		responses = append(responses, execx.Response{Result: execx.Result{ExitCode: 0}})
	}
	responses = append(responses,
		execx.Response{Result: execx.Result{Stdout: []byte("pod/demo-1\n")}},
		execx.Response{Result: execx.Result{Stdout: []byte("ready\n")}},
		execx.Response{Result: execx.Result{Stdout: []byte(`{"metadata":{"labels":{"rehearse.dev/owner":"owned123"}}}`)}},
		execx.Response{Result: execx.Result{}}, execx.Response{Result: execx.Result{}},
	)
	fake := &execx.Fake{Responses: responses}
	h := testHelm(t, fake, testConfig())
	ctx := context.Background()
	if err := h.Install(ctx, "1"); err != nil {
		t.Fatal(err)
	}
	if err := h.Upgrade(ctx, "2"); err != nil {
		t.Fatal(err)
	}
	stdin := strings.NewReader("input")
	if _, err := h.Exec(ctx, "app", []string{"cat", "/data"}, stdin); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	if err := h.Logs(ctx, &logs); err != nil || !strings.Contains(logs.String(), "ready") {
		t.Fatalf("Logs = %q, %v", logs.String(), err)
	}
	if err := h.Teardown(ctx); err != nil {
		t.Fatal(err)
	}
	if err := h.Teardown(ctx); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		program string
		args    []string
	}{
		{"kubectl", []string{"--context", "kind-test", "--namespace", "rehearse-path-0-1-test", "create", "-f", "-"}},
		{"helm", []string{"upgrade", "--install", "demo", "/tmp/rehearsal/chart", "--wait", "--timeout", "1m0s", "--values", "/tmp/rehearsal/values.yaml", "--set-literal", "replicas=1", "--set-literal", "service.type=ClusterIP", "--set-literal", "image.tag=1", "--kube-context", "kind-test", "--namespace", "rehearse-path-0-1-test"}},
		{"helm", []string{"upgrade", "--install", "demo", "/tmp/rehearsal/chart", "--wait", "--timeout", "2m0s", "--values", "/tmp/rehearsal/values.yaml", "--set-literal", "replicas=1", "--set-literal", "service.type=ClusterIP", "--set-literal", "image.tag=2", "--kube-context", "kind-test", "--namespace", "rehearse-path-0-1-test"}},
		{"kubectl", []string{"--context", "kind-test", "--namespace", "rehearse-path-0-1-test", "exec", "-i", "deployment/app", "--", "cat", "/data"}},
		{"kubectl", []string{"--context", "kind-test", "--namespace", "rehearse-path-0-1-test", "get", "pods", "-o", "name"}},
		{"kubectl", []string{"--context", "kind-test", "--namespace", "rehearse-path-0-1-test", "logs", "pod/demo-1", "--all-containers=true", "--timestamps=true"}},
		{"kubectl", []string{"--context", "kind-test", "--namespace", "rehearse-path-0-1-test", "get", "namespace", "rehearse-path-0-1-test", "--ignore-not-found", "-o", "json"}},
		{"helm", []string{"uninstall", "demo", "--ignore-not-found", "--kube-context", "kind-test", "--namespace", "rehearse-path-0-1-test"}},
		{"kubectl", []string{"--context", "kind-test", "--namespace", "rehearse-path-0-1-test", "delete", "namespace", "rehearse-path-0-1-test", "--wait=true"}},
	}
	if len(fake.Calls) != len(want) {
		t.Fatalf("got %d calls, want %d", len(fake.Calls), len(want))
	}
	for i, call := range fake.Calls {
		if diff := cmp.Diff(want[i].args, call.Args); diff != "" {
			t.Errorf("call %d args (-want +got):\n%s", i, diff)
		}
		if call.Program != want[i].program || call.Dir != "/tmp/rehearsal" {
			t.Errorf("call %d = %+v", i, call)
		}
	}
	created, err := io.ReadAll(fake.Calls[0].Stdin)
	if err != nil || !strings.Contains(string(created), `"rehearse.dev/owner":"owned123"`) {
		t.Errorf("namespace create stdin = %q, %v", created, err)
	}
}

func TestTeardownRefusesUnownedNamespace(t *testing.T) {
	fake := &execx.Fake{Responses: []execx.Response{
		{Result: execx.Result{}},
		{Result: execx.Result{}},
		{Result: execx.Result{Stdout: []byte(`{"metadata":{"labels":{"rehearse.dev/owner":"someone-else"}}}`)}},
	}}
	h := testHelm(t, fake, testConfig())
	if err := h.Install(t.Context(), "1"); err != nil {
		t.Fatal(err)
	}
	err := h.Teardown(t.Context())
	if err == nil || !strings.Contains(err.Error(), "refusing to delete") {
		t.Fatalf("Teardown = %v", err)
	}
	if len(fake.Calls) != 3 {
		t.Errorf("unowned namespace triggered more commands: %+v", fake.Calls)
	}
}

func TestHelmTargetContract(t *testing.T) {
	targettest.CheckFailedInstallTeardown(t, func() target.Target {
		fake := &execx.Fake{Responses: []execx.Response{
			{Result: execx.Result{}},
			{Result: execx.Result{ExitCode: 1, Stderr: []byte("migration failed")}},
			{Result: execx.Result{Stdout: []byte(`{"metadata":{"labels":{"rehearse.dev/owner":"owned123"}}}`)}},
			{Result: execx.Result{}},
			{Result: execx.Result{}},
		}}
		return testHelm(t, fake, testConfig())
	}, "bad")
}

func TestNewRequiresExplicitContext(t *testing.T) {
	config := testConfig()
	config.KubeContext = ""
	_, err := New(&execx.Fake{}, config)
	if err == nil || !strings.Contains(err.Error(), "kube context") {
		t.Fatalf("New = %v", err)
	}
}

func TestHelmFailureClassification(t *testing.T) {
	for _, tt := range []struct {
		name   string
		stderr string
		kind   target.FailureKind
	}{
		{"application", "migration failed", target.ApplicationFailure},
		{"chart fetch", "failed to download chart", target.EnvironmentFailure},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &execx.Fake{Responses: []execx.Response{{Result: execx.Result{}}, {Result: execx.Result{ExitCode: 1, Stderr: []byte(tt.stderr)}}}}
			h := testHelm(t, fake, testConfig())
			err := h.Install(t.Context(), "bad")
			var failure *target.Failure
			if !errors.As(err, &failure) || failure.Kind != tt.kind {
				t.Fatalf("Install = %v, want %s", err, tt.kind)
			}
		})
	}
}

func TestReadinessDeadlineClassification(t *testing.T) {
	for _, tt := range []struct {
		name string
		pods string
		want target.FailureKind
	}{
		{"crash loop", `{"items":[{"status":{"containerStatuses":[{"state":{"waiting":{"reason":"CrashLoopBackOff"}}}]}}]}`, target.ApplicationFailure},
		{"image pull", `{"items":[{"status":{"containerStatuses":[{"state":{"waiting":{"reason":"ImagePullBackOff"}}}]}}]}`, target.EnvironmentFailure},
		{"unschedulable", `{"items":[{"status":{"conditions":[{"type":"PodScheduled","status":"False"}]}}]}`, target.EnvironmentFailure},
		{"no pods", `{"items":[]}`, target.EnvironmentFailure},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &execx.Fake{Responses: []execx.Response{
				{Result: execx.Result{}},
				{Result: execx.Result{ExitCode: -1}, Err: context.DeadlineExceeded},
				{Result: execx.Result{Stdout: []byte(tt.pods)}},
			}}
			h := testHelm(t, fake, testConfig())
			err := h.Install(t.Context(), "2")
			var failure *target.Failure
			if !errors.As(err, &failure) || failure.Kind != tt.want {
				t.Fatalf("Install = %v, want %s", err, tt.want)
			}
			if len(fake.Calls) != 3 || !cmp.Equal(fake.Calls[2].Args, []string{"--context", "kind-test", "--namespace", "rehearse-path-0-1-test", "get", "pods", "-o", "json"}) {
				t.Errorf("probe calls = %+v", fake.Calls)
			}
		})
	}
}
