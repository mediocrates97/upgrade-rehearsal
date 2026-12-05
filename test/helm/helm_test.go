// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

//go:build helm_integration

package helmtest

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/report"
	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
)

func TestHelmDemoUpgradePaths(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, "examples", "demo-app")
	cluster := fmt.Sprintf("rehearse-helm-%d", time.Now().UnixNano())
	contextName := "kind-" + cluster
	// Register cleanup before creating any cluster resources.
	t.Cleanup(func() {
		result := runCommand(t, root, 3*time.Minute, "kind", "delete", "cluster", "--name", cluster)
		if result.ExitCode != 0 {
			t.Errorf("delete kind cluster: %s", result.Stderr)
		}
	})
	command(t, root, 30*time.Second, "docker", "info", "--format", "{{.ServerVersion}}")
	command(t, root, 8*time.Minute, "make", "build", "demo-images")
	command(t, root, 4*time.Minute, "kind", "create", "cluster", "--name", cluster, "--wait", "90s")
	command(t, root, 4*time.Minute, "kind", "load", "docker-image", "--name", cluster, "demo-app:1.0.0", "demo-app:1.1.0", "demo-app:1.2.0", "demo-app:2.0.0")
	base, err := os.ReadFile(filepath.Join(fixture, "helm-rehearsal.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []struct {
		name          string
		strategy      string
		requiredStop  bool
		seed          bool
		wantExit      int
		failedSources []string
	}{
		{"direct-seeded", "direct", false, true, 1, []string{"1.0.0", "1.1.0"}},
		{"direct-required-stop", "direct", true, true, 0, nil},
		{"stepwise", "stepwise", false, true, 0, nil},
		{"direct-empty", "direct", false, false, 0, nil},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			content := strings.Replace(string(base), "strategy: direct", "strategy: "+scenario.strategy, 1)
			content = strings.Replace(content, "chart: ./chart", "chart: "+filepath.Join(fixture, "chart"), 1)
			content = strings.Replace(content, "file: seed/customers.sql", "file: "+filepath.Join(fixture, "seed", "customers.sql"), 1)
			if scenario.requiredStop {
				content = strings.Replace(content, "requiredStops: []", `requiredStops: ["1.2.0"]`, 1)
			}
			if !scenario.seed {
				start := strings.Index(content, "seed:\n")
				end := strings.Index(content, "hooks:\n")
				if start < 0 || end < start {
					t.Fatal("cannot remove seed block")
				}
				content = content[:start] + "seed: []\n" + content[end:]
			}
			manifestFile := filepath.Join(t.TempDir(), "rehearsal.yaml")
			if err := os.WriteFile(manifestFile, []byte(content), 0o600); err != nil { //nolint:gosec // This test writes only its temporary manifest.
				t.Fatal(err)
			}
			out := filepath.Join(t.TempDir(), scenario.name)
			if reportDir := os.Getenv("HELM_REPORT_DIR"); reportDir != "" {
				if !filepath.IsAbs(reportDir) {
					reportDir = filepath.Join(root, reportDir)
				}
				out = filepath.Join(reportDir, scenario.name)
			}
			result := runCommand(t, root, 8*time.Minute, filepath.Join(root, "bin", "rehearse"), "run", "-f", manifestFile, "--kube-context", contextName, "--out", out, "--format", "json,junit,html,markdown")
			if result.ExitCode != scenario.wantExit {
				t.Fatalf("exit = %d, want %d\nstdout:\n%s\nstderr:\n%s", result.ExitCode, scenario.wantExit, result.Stdout, result.Stderr)
			}
			data, err := os.ReadFile(filepath.Join(out, "result.json")) //nolint:gosec // The path is the test's result directory.
			if err != nil {
				t.Fatal(err)
			}
			rehearsal, err := report.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if len(rehearsal.Paths) != 3 {
				t.Fatalf("paths = %d, want 3", len(rehearsal.Paths))
			}
			for _, path := range rehearsal.Paths {
				want := runner.Passed
				if slices.Contains(scenario.failedSources, path.From) {
					want = runner.Failed
				}
				if path.Status != want {
					t.Errorf("%s state = %s, want %s; %s", path.From, path.Status, want, path.Message)
				}
				if want == runner.Failed {
					if path.FailurePhase != "upgrade" || path.BundleDir == "" {
						t.Errorf("%s failure phase = %q, bundle = %q", path.From, path.FailurePhase, path.BundleDir)
					}
					for _, name := range []string{"logs.txt", "pods.txt"} {
						if _, err := os.Stat(filepath.Join(path.BundleDir, name)); err != nil {
							t.Errorf("%s missing %s: %v", path.From, name, err)
						}
					}
				}
			}
			remaining := runCommand(t, root, 30*time.Second, "kubectl", "--context", contextName, "--namespace", "default", "get", "namespaces", "-l", "rehearse.dev/owner", "-o", "name")
			if remaining.ExitCode != 0 || strings.TrimSpace(string(remaining.Stdout)) != "" {
				t.Errorf("namespaces remain: stdout %s stderr %s", remaining.Stdout, remaining.Stderr)
			}
		})
	}
}

func command(t *testing.T, dir string, timeout time.Duration, program string, args ...string) {
	t.Helper()
	result := runCommand(t, dir, timeout, program, args...)
	if result.ExitCode != 0 {
		t.Fatalf("%s %v exited %d: %s", program, args, result.ExitCode, result.Stderr)
	}
}

func runCommand(t *testing.T, dir string, timeout time.Duration, program string, args ...string) execx.Result {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), timeout)
	defer cancel()
	result, err := (execx.Real{}).Run(ctx, execx.Cmd{Program: program, Args: args, Dir: dir})
	if err != nil {
		t.Fatalf("run %s %v: %v (stdout %s, stderr %s)", program, args, err, result.Stdout, result.Stderr)
	}
	return result
}
