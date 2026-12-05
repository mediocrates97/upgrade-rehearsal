// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

//go:build e2e

package e2e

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

func TestDemoUpgradePaths(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	command(t, root, 30*time.Second, "docker", "info", "--format", "{{.ServerVersion}}")
	command(t, root, 8*time.Minute, "make", "build", "demo-images")
	fixture := filepath.Join(root, "examples", "demo-app")
	base, err := os.ReadFile(filepath.Join(fixture, "rehearsal.yaml"))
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
		{name: "direct-seeded", strategy: "direct", seed: true, wantExit: 1, failedSources: []string{"1.0.0", "1.1.0"}},
		{name: "direct-required-stop", strategy: "direct", requiredStop: true, seed: true},
		{name: "stepwise", strategy: "stepwise", seed: true},
		{name: "direct-empty", strategy: "direct", seed: false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			before := projects(t, root)
			t.Cleanup(func() { cleanupProjects(t, root, fixture, before) })
			content := strings.Replace(string(base), "strategy: direct", "strategy: "+scenario.strategy, 1)
			if scenario.requiredStop {
				content = strings.Replace(content, "requiredStops: []", `requiredStops: ["1.2.0"]`, 1)
			}
			if !scenario.seed {
				start := strings.Index(content, "seed:\n")
				end := strings.Index(content, "hooks:\n")
				if start < 0 || end < start {
					t.Fatal("cannot remove seed block from fixture")
				}
				content = content[:start] + "seed: []\n" + content[end:]
			}
			// Keep relative files anchored to a copied fixture directory.
			dir := t.TempDir()
			if err := os.MkdirAll(filepath.Join(dir, "seed"), 0o700); err != nil {
				t.Fatal(err)
			}
			for _, file := range []string{"compose.yaml", "seed/customers.sql"} {
				data, err := os.ReadFile(filepath.Join(fixture, file))
				if err != nil {
					t.Fatal(err)
				}
				if scenario.requiredStop && file == "compose.yaml" {
					data = withSlowDatabaseInitialization(t, dir, data)
				}
				if err := os.WriteFile(filepath.Join(dir, file), data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			manifestFile := filepath.Join(dir, "rehearsal.yaml")
			if err := os.WriteFile(manifestFile, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			out := reportDir(t, root, scenario.name)
			result := commandResult(t, root, 4*time.Minute, filepath.Join(root, "bin", "rehearse"), "run", "-f", manifestFile, "--out", out, "--format", "json,junit,html,markdown")
			if result.ExitCode != scenario.wantExit {
				t.Fatalf("exit = %d, want %d\nstdout:\n%s\nstderr:\n%s", result.ExitCode, scenario.wantExit, result.Stdout, result.Stderr)
			}
			data, err := os.ReadFile(filepath.Join(out, "result.json"))
			if err != nil {
				t.Fatal(err)
			}
			rehearsal, err := report.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			if rehearsal.ReportVersion != 1 || len(rehearsal.Paths) != 3 {
				t.Fatalf("report version %d, paths %d", rehearsal.ReportVersion, len(rehearsal.Paths))
			}
			for _, path := range rehearsal.Paths {
				want := runner.Passed
				if slices.Contains(scenario.failedSources, path.From) {
					want = runner.Failed
				}
				if path.Status != want {
					t.Errorf("%s: state = %s, want %s; %s", path.From, path.Status, want, path.Message)
				}
				if want == runner.Failed {
					if path.FailurePhase != "upgrade" || len(path.Stops) != 0 || path.BundleDir == "" {
						t.Errorf("%s: failed phase %q, stops %v, bundle %q", path.From, path.FailurePhase, path.Stops, path.BundleDir)
					}
					if _, err := os.Stat(filepath.Join(path.BundleDir, "logs.txt")); err != nil {
						t.Errorf("%s: missing failure logs: %v", path.From, err)
					}
				}
			}
			if leaked := difference(projects(t, root), before); len(leaked) != 0 {
				t.Errorf("Docker projects remain after %s: %v", scenario.name, leaked)
			}
		})
	}
}

func reportDir(t *testing.T, root, name string) string {
	t.Helper()
	base := os.Getenv("E2E_REPORT_DIR")
	if base == "" {
		base = t.TempDir()
	} else if !filepath.IsAbs(base) {
		base = filepath.Join(root, base)
	}
	return filepath.Join(base, name)
}

func withSlowDatabaseInitialization(t *testing.T, dir string, compose []byte) []byte {
	t.Helper()
	// Hold PostgreSQL's socket-only server open long enough for a socket
	// health probe to start the demo while its TCP connection still fails.
	if err := os.WriteFile(filepath.Join(dir, "delay-init.sql"), []byte("SELECT pg_sleep(6);\n"), 0o644); err != nil { //nolint:gosec // The database container runs as a different user and reads this public fixture.
		t.Fatal(err)
	}
	const dataMount = "      - data:/var/lib/postgresql/data\n"
	if !strings.Contains(string(compose), dataMount) {
		t.Fatal("demo Compose fixture no longer has the expected PostgreSQL volume")
	}
	return []byte(strings.Replace(string(compose), dataMount, dataMount+"      - ./delay-init.sql:/docker-entrypoint-initdb.d/delay-init.sql:ro\n", 1))
}

func command(t *testing.T, dir string, timeout time.Duration, program string, args ...string) {
	t.Helper()
	result := commandResult(t, dir, timeout, program, args...)
	if result.ExitCode != 0 {
		t.Fatalf("%s %v exited %d: %s", program, args, result.ExitCode, result.Stderr)
	}
}

func commandResult(t *testing.T, dir string, timeout time.Duration, program string, args ...string) execx.Result {
	t.Helper()
	// Cleanup runs after testing cancels t.Context, so use a bounded fresh context.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), timeout)
	defer cancel()
	result, err := (execx.Real{}).Run(ctx, execx.Cmd{Program: program, Args: args, Dir: dir})
	if err != nil {
		t.Fatalf("run %s %v: %v (stdout %s, stderr %s)", program, args, err, result.Stdout, result.Stderr)
	}
	return result
}

func projects(t *testing.T, root string) []string {
	t.Helper()
	var all []string
	for _, args := range [][]string{
		{"ps", "-a", "--filter", "label=com.docker.compose.project", "--format", `{{.Label "com.docker.compose.project"}}`},
		{"network", "ls", "--filter", "label=com.docker.compose.project", "--format", `{{.Label "com.docker.compose.project"}}`},
		{"volume", "ls", "--filter", "label=com.docker.compose.project", "--format", `{{.Label "com.docker.compose.project"}}`},
	} {
		result := commandResult(t, root, 30*time.Second, "docker", args...)
		if result.ExitCode != 0 {
			t.Fatalf("docker %v: %s", args, result.Stderr)
		}
		for line := range strings.SplitSeq(string(result.Stdout), "\n") {
			if strings.HasPrefix(line, "rehearse-") && !slices.Contains(all, line) {
				all = append(all, line)
			}
		}
	}
	return all
}

func difference(after, before []string) []string {
	var leaked []string
	for _, project := range after {
		if !slices.Contains(before, project) {
			leaked = append(leaked, project)
		}
	}
	return leaked
}

func cleanupProjects(t *testing.T, root, fixture string, before []string) {
	t.Helper()
	for _, project := range difference(projects(t, root), before) {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		args := []string{"compose", "-p", project, "-f", filepath.Join(fixture, "compose.yaml"), "--project-directory", fixture, "down", "--volumes", "--remove-orphans"}
		result, err := (execx.Real{}).Run(ctx, execx.Cmd{Program: "docker", Args: args, Dir: root, Env: []string{"APP_VERSION=2.0.0"}})
		cancel()
		if err != nil || result.ExitCode != 0 {
			t.Errorf("cleanup project %s: %v; %s", project, err, result.Stderr)
		}
	}
	if leaked := difference(projects(t, root), before); len(leaked) != 0 {
		t.Errorf("Docker projects still remain: %s", fmt.Sprint(leaked))
	}
}
