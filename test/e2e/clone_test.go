// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

//go:build e2e

package e2e

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/report"
	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
)

func TestComposeCloneIsolation(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	command(t, root, 2*time.Minute, "make", "build")
	fixture := filepath.Join(root, "test", "e2e", "testdata", "clone")
	base, err := os.ReadFile(filepath.Join(fixture, "rehearsal.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	source := "s22-source-" + strings.ToLower(rand.Text())
	sourceCompose := []string{"compose", "-p", source, "-f", filepath.Join(fixture, "compose.yaml")}
	t.Cleanup(func() {
		command(t, fixture, 30*time.Second, "docker", append(sourceCompose, "down", "--volumes", "--remove-orphans")...)
	})
	command(t, fixture, 90*time.Second, "docker", append(sourceCompose, "up", "-d", "--wait")...)
	command(t, fixture, 30*time.Second, "docker", append(sourceCompose, "exec", "-T", "app",
		"sh", "-ec", "printf original >/data/source-only")...)
	originalID := cloneDockerOutput(t, fixture, append(sourceCompose, "ps", "-q", "app")...)
	if originalID == "" {
		t.Fatal("disposable source container is not running")
	}
	for _, tc := range []struct {
		name, assertion string
		status          runner.Status
		exit            int
	}{
		{name: "clone-passed", assertion: "clone-only", status: runner.Passed},
		{name: "clone-failed", assertion: "intentionally-missing", status: runner.Failed, exit: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := projects(t, root)
			helpers := cloneDockerOutput(t, fixture, "container", "ls", "-aq", "--filter", "label=io.rehearse.clone")
			t.Cleanup(func() { cleanupProjects(t, root, fixture, before) })
			dir := t.TempDir()
			composeFile, err := os.ReadFile(filepath.Join(fixture, "compose.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "compose.yaml"), composeFile, 0o600); err != nil {
				t.Fatal(err)
			}
			manifestFile := filepath.Join(dir, "rehearsal.yaml")
			content := strings.Replace(string(base), "stdoutEquals: clone-only", "stdoutEquals: "+tc.assertion, 1)
			if err := os.WriteFile(manifestFile, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			out := reportDir(t, root, tc.name)
			result := commandResult(t, root, 3*time.Minute, filepath.Join(root, "bin", "rehearse"), "run",
				"-f", manifestFile, "--clone-from", source, "--out", out, "--format", "json,junit,html,markdown")
			if result.ExitCode != tc.exit {
				t.Fatalf("exit = %d, want %d; stdout = %s; stderr = %s", result.ExitCode, tc.exit, result.Stdout, result.Stderr)
			}
			checkCloneReport(t, out, tc.status)
			if got := cloneDockerOutput(t, fixture, append(sourceCompose, "ps", "-q", "app")...); got != originalID {
				t.Errorf("source container changed from %q to %q", originalID, got)
			}
			if got := cloneDockerOutput(t, fixture, append(sourceCompose, "exec", "-T", "app", "cat", "/data/source-only")...); got != "original" {
				t.Errorf("source file = %q, want original", got)
			}
			if got := difference(projects(t, root), before); len(got) != 0 {
				t.Errorf("clone projects remain: %v", got)
			}
			if got := cloneDockerOutput(t, fixture, "container", "ls", "-aq", "--filter", "label=io.rehearse.clone"); got != helpers {
				t.Errorf("copy helper set changed from %q to %q", helpers, got)
			}
		})
	}
}

func cloneDockerOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	result := commandResult(t, dir, 30*time.Second, "docker", args...)
	if result.ExitCode != 0 {
		t.Fatalf("docker %v exited %d: %s", args, result.ExitCode, result.Stderr)
	}
	return strings.TrimSpace(string(result.Stdout))
}

func checkCloneReport(t *testing.T, out string, want runner.Status) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(out, "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	result, err := report.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Paths) != 1 || result.Paths[0].Status != want {
		t.Fatalf("want one clone path with status %s, got %+v", want, result.Paths)
	}
	path := result.Paths[0]
	phases := make(map[string]runner.PhaseResult)
	for _, phase := range path.Phases {
		phases[phase.Name] = phase
	}
	oldID := verifyServiceImages(t, phases["install"], "1.36", "app")
	newID := verifyServiceImages(t, phases["upgrade"], "1.37", "app")
	if oldID == newID || phases["teardown"].Status != runner.Passed {
		t.Errorf("clone did not change images and tear down cleanly: %+v", path)
	}
	if want == runner.Failed {
		if path.FailurePhase != "assertions" || path.BundleDir == "" {
			t.Fatalf("expected an assertion failure and diagnostics, got %+v", path)
		}
		if _, err := os.Stat(filepath.Join(path.BundleDir, "logs.txt")); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{"report.html", "junit.xml", "supported-paths.md"} {
		if info, err := os.Stat(filepath.Join(out, file)); err != nil || info.Size() == 0 {
			t.Errorf("missing or empty clone report %s: %v", file, err)
		}
	}
}
