// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type runFakeTarget struct {
	stdout   string
	block    bool
	started  chan struct{}
	teardown int
}

func TestRunVariantFilterAndResult(t *testing.T) {
	file := runFixture(t, "\nvariants:\n  - name: sqlite\n  - name: postgres\n")
	var stdout, stderr bytes.Buffer
	called := 0
	out := t.TempDir()
	code := runFile(t.Context(), file, runOptions{out: out, variants: []string{"postgres"}}, &stdout, &stderr, func(_ *manifest.Manifest, path plan.Path, _ string) (target.Target, error) {
		called++
		if path.Variant != "postgres" {
			t.Errorf("ran variant %q", path.Variant)
		}
		return &runFakeTarget{}, nil
	})
	if code != 0 || called != 1 {
		t.Fatalf("code = %d, called = %d, stderr = %q", code, called, stderr.String())
	}
	data, err := os.ReadFile(filepath.Join(out, "result.json")) //nolint:gosec // The file is inside this test's temporary output directory.
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`"variant": "postgres"`)) || bytes.Contains(data, []byte(`"variant": "sqlite"`)) {
		t.Errorf("result = %s", data)
	}
}

func TestHelmRunRequiresExplicitContext(t *testing.T) {
	file := filepath.Join("..", "manifest", "testdata", "valid", "helm.yaml")
	var stdout, stderr bytes.Buffer
	called := false
	code := runFile(t.Context(), file, runOptions{out: t.TempDir()}, &stdout, &stderr, func(*manifest.Manifest, plan.Path, string) (target.Target, error) {
		called = true
		return &runFakeTarget{}, nil
	})
	if code != 0 || !called {
		t.Fatalf("manifest context run = %d, called = %v, stderr = %q", code, called, stderr.String())
	}
	data, err := os.ReadFile(file) //nolint:gosec // This fixed test fixture is read to test a missing context.
	if err != nil {
		t.Fatal(err)
	}
	withoutContext := filepath.Join(t.TempDir(), "rehearsal.yaml")
	data = bytes.ReplaceAll(data, []byte("    kubeContext: kind-rehearse\n"), nil)
	data = bytes.ReplaceAll(data, []byte("    chart: chart\n"), []byte("    chart: oci://example.test/demo\n"))
	data = bytes.ReplaceAll(data, []byte("    values: [chart/values.yaml]\n"), nil)
	if err := os.WriteFile(withoutContext, data, 0o600); err != nil { //nolint:gosec // The test writes only its own temporary manifest fixture.
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	called = false
	code = runFile(t.Context(), withoutContext, runOptions{out: t.TempDir()}, &stdout, &stderr, func(*manifest.Manifest, plan.Path, string) (target.Target, error) {
		called = true
		return &runFakeTarget{}, nil
	})
	if code != 2 || called || !strings.Contains(stderr.String(), "target.helm.kubeContext") {
		t.Fatalf("missing context = %d, called = %v, stderr = %q", code, called, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	code = runFile(t.Context(), withoutContext, runOptions{out: t.TempDir(), kubeContext: "kind-override"}, &stdout, &stderr, func(m *manifest.Manifest, _ plan.Path, _ string) (target.Target, error) {
		if m.Target.Helm.KubeContext != "kind-override" {
			t.Errorf("context override = %q", m.Target.Helm.KubeContext)
		}
		return &runFakeTarget{}, nil
	})
	if code != 0 {
		t.Fatalf("context override run = %d, stderr = %q", code, stderr.String())
	}
}

func (f *runFakeTarget) Install(ctx context.Context, _ string) error {
	if f.block {
		close(f.started)
		<-ctx.Done()
		return ctx.Err()
	}
	return nil
}
func (*runFakeTarget) Upgrade(context.Context, string) error { return nil }
func (f *runFakeTarget) Exec(context.Context, string, []string, io.Reader) (target.ExecResult, error) {
	return target.ExecResult{Stdout: []byte(f.stdout)}, nil
}
func (*runFakeTarget) Logs(context.Context, io.Writer) error { return nil }
func (f *runFakeTarget) Teardown(context.Context) error {
	f.teardown++
	return nil
}

func runFixture(t *testing.T, assertions string) string {
	t.Helper()
	dir := t.TempDir()
	source, err := os.ReadFile("../manifest/testdata/valid/minimal.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "compose.yaml"), []byte("services: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "rehearsal.yaml")
	if err := os.WriteFile(file, append(source, []byte(assertions)...), 0o600); err != nil { //nolint:gosec // The path is inside this test's temporary directory.
		t.Fatal(err)
	}
	return file
}

func TestRunFilePassAndFailureBundle(t *testing.T) {
	for _, tt := range []struct {
		name       string
		assertions string
		stdout     string
		wantCode   int
		wantStatus runner.Status
	}{
		{"pass", "", "", 0, runner.Passed},
		{"fail", "\nassertions:\n  - name: row count\n    exec:\n      service: app\n      command: [check]\n      stdoutEquals: '3'\n", "2", 1, runner.Failed},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := runFixture(t, tt.assertions)
			out := filepath.Join(t.TempDir(), "out")
			fake := &runFakeTarget{stdout: tt.stdout}
			var stdout, stderr bytes.Buffer
			code := runFile(context.Background(), file, runOptions{out: out}, &stdout, &stderr, func(*manifest.Manifest, plan.Path, string) (target.Target, error) { return fake, nil })
			if code != tt.wantCode || fake.teardown != 1 || !strings.Contains(stdout.String(), string(tt.wantStatus)) || !strings.Contains(stderr.String(), "path-0-1 install 1 passed") {
				t.Errorf("code = %d, teardown = %d, stdout = %q, stderr = %q", code, fake.teardown, stdout.String(), stderr.String())
			}
			data, err := os.ReadFile(filepath.Join(out, "result.json")) //nolint:gosec // The test reads its own result file.
			if err != nil {
				t.Fatal(err)
			}
			var result runResult
			if err := json.Unmarshal(data, &result); err != nil || len(result.Paths) != 1 || result.Paths[0].Status != tt.wantStatus {
				t.Errorf("result = %+v, %v", result, err)
			}
			if tt.wantStatus == runner.Failed {
				if _, err := os.Stat(filepath.Join(out, "path-0-1", "timeline.tsv")); err != nil {
					t.Errorf("missing failure bundle: %v", err)
				}
			}
		})
	}
}

func TestRunFileInterruptTeardownAndResult(t *testing.T) {
	file := runFixture(t, "")
	out := filepath.Join(t.TempDir(), "out")
	fake := &runFakeTarget{block: true, started: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-fake.started
		cancel()
	}()
	var stdout, stderr bytes.Buffer
	code := runFile(ctx, file, runOptions{out: out}, &stdout, &stderr, func(*manifest.Manifest, plan.Path, string) (target.Target, error) { return fake, nil })
	if code != 3 || fake.teardown != 1 {
		t.Errorf("interrupted path code = %d, teardown = %d", code, fake.teardown)
	}
	if _, err := os.Stat(filepath.Join(out, "result.json")); err != nil {
		t.Errorf("interrupted run missing result.json: %v", err)
	}
}

func TestExitForPaths(t *testing.T) {
	if got := exitForPaths([]runner.PathResult{{Status: runner.Error}, {Status: runner.Failed}}, nil); got != 1 {
		t.Errorf("failed path exit = %d", got)
	}
	if got := exitForPaths([]runner.PathResult{{Status: runner.Error}}, nil); got != 3 {
		t.Errorf("error path exit = %d", got)
	}
}

func TestRunFileSelectionAndFailFast(t *testing.T) {
	file := runFixture(t, "\nassertions:\n  - name: row count\n    exec:\n      service: app\n      command: [check]\n      stdoutEquals: '3'\n")
	data, err := os.ReadFile(file) //nolint:gosec // This is the test's own temporary manifest.
	if err != nil {
		t.Fatal(err)
	}
	data = []byte(strings.Replace(string(data), `versions: ["1", "2"]`, `versions: ["1", "2", "3"]`, 1))
	if err := os.WriteFile(file, data, 0o600); err != nil { //nolint:gosec // This is the test's own temporary manifest.
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name      string
		opts      runOptions
		wantCalls int
		wantPaths int
	}{
		{"filter", runOptions{out: filepath.Join(t.TempDir(), "filtered"), paths: []string{"path-1-2"}}, 1, 1},
		{"fail fast", runOptions{out: filepath.Join(t.TempDir(), "fast"), failFast: true}, 1, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			var stdout, stderr bytes.Buffer
			code := runFile(context.Background(), file, tt.opts, &stdout, &stderr, func(*manifest.Manifest, plan.Path, string) (target.Target, error) {
				calls++
				return &runFakeTarget{stdout: "2"}, nil
			})
			resultData, err := os.ReadFile(filepath.Join(tt.opts.out, "result.json"))
			if err != nil {
				t.Fatal(err)
			}
			var result runResult
			if err := json.Unmarshal(resultData, &result); err != nil {
				t.Fatal(err)
			}
			if code != 1 || calls != tt.wantCalls || len(result.Paths) != tt.wantPaths {
				t.Errorf("code = %d, calls = %d, paths = %+v, stderr = %q", code, calls, result.Paths, stderr.String())
			}
			if tt.name == "fail fast" && result.Paths[1].Status != runner.Skipped {
				t.Errorf("second path = %+v", result.Paths[1])
			}
		})
	}
}
