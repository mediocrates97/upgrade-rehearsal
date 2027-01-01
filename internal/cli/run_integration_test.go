// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

//go:build integration

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target/compose"
)

func TestRunDockerScenarios(t *testing.T) {
	tests := []struct {
		file, name string
		code       int
		status     runner.Status
		phase      string
	}{
		{file: "pass.yaml", name: "pass", code: 0, status: runner.Passed},
		{file: "fail.yaml", name: "assertion fails", code: 1, status: runner.Failed, phase: "assertions"},
		{file: "missing-image.yaml", name: "missing tag", code: 3, status: runner.Error, phase: "upgrade"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var instances []*compose.Compose
			t.Cleanup(func() {
				for _, instance := range instances {
					ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
					if err := instance.Teardown(ctx); err != nil {
						t.Errorf("cleanup %s: %v", instance.ProjectName(), err)
					}
					cancel()
				}
			})
			out := filepath.Join(t.TempDir(), "results")
			var stdout, stderr bytes.Buffer
			code := runFile(t.Context(), filepath.Join("testdata", "run", tt.file), runOptions{out: out, formats: "json,junit,html,markdown"}, &stdout, &stderr, func(m *manifest.Manifest, path plan.Path, dir string) (target.Target, error) {
				instance, err := composeTarget(m, path, dir, nil)
				if err == nil {
					instances = append(instances, instance.(*compose.Compose))
				}
				return instance, err
			})
			if code != tt.code {
				t.Errorf("exit = %d, want %d; stdout = %q, stderr = %q", code, tt.code, stdout.String(), stderr.String())
			}
			for _, name := range []string{"result.json", "junit.xml", "report.html", "supported-paths.md"} {
				if _, err := os.Stat(filepath.Join(out, name)); err != nil {
					t.Errorf("missing %s: %v", name, err)
				}
			}
			data, err := os.ReadFile(filepath.Join(out, "result.json")) //nolint:gosec // The test reads its own result file.
			if err != nil {
				t.Fatal(err)
			}
			var result runResult
			if err := json.Unmarshal(data, &result); err != nil || len(result.Paths) != 1 {
				t.Fatalf("result.json = %s, err = %v", data, err)
			}
			path := result.Paths[0]
			if path.Status != tt.status || path.FailurePhase != tt.phase {
				t.Errorf("path = %+v, want status %s phase %s", path, tt.status, tt.phase)
			}
			if tt.phase != "" {
				for _, name := range []string{"logs.txt", "compose-ps.txt", "resolved-manifest.yaml", "timeline.tsv"} {
					if _, err := os.Stat(filepath.Join(out, path.ID, name)); err != nil {
						t.Errorf("missing bundle %s: %v", name, err)
					}
				}
			}
			if tt.name == "missing tag" && !strings.Contains(path.Message, "this-tag-does-not-exist-20261205") {
				t.Errorf("missing tag diagnostic: %q", path.Message)
			}
			if len(instances) != 1 {
				t.Fatalf("targets created = %d, want 1", len(instances))
			}
			assertNoDockerResources(t, instances[0].ProjectName())
		})
	}
}

func assertNoDockerResources(t *testing.T, project string) {
	t.Helper()
	runner := execx.Real{}
	checks := []struct {
		name string
		args []string
	}{
		{"containers", []string{"ps", "-a", "--filter", "label=com.docker.compose.project=" + project, "--format", "{{.ID}}"}},
		{"networks", []string{"network", "ls", "--filter", "label=com.docker.compose.project=" + project, "--format", "{{.ID}}"}},
		{"volumes", []string{"volume", "ls", "--filter", "label=com.docker.compose.project=" + project, "--format", "{{.Name}}"}},
	}
	for _, check := range checks {
		result, err := runner.Run(t.Context(), execx.Cmd{Program: "docker", Args: check.args})
		if err != nil || result.ExitCode != 0 || strings.TrimSpace(string(result.Stdout)) != "" {
			t.Errorf("%s remain for %s: stdout = %q, err = %v", check.name, project, result.Stdout, err)
		}
	}
}
