// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/report"
	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

func TestPerVersionComposeFiles(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	command(t, root, 2*time.Minute, "make", "build")
	fixture := filepath.Join(root, "test", "e2e", "testdata", "versioned-compose")
	before := projects(t, root)
	t.Cleanup(func() { cleanupProjects(t, root, fixture, before) })
	out := reportDir(t, root, "versioned-compose")
	result := commandResult(t, root, 4*time.Minute, filepath.Join(root, "bin", "rehearse"), "run",
		"-f", filepath.Join(fixture, "rehearsal.yaml"), "--out", out, "--format", "json,html")
	if result.ExitCode != 0 {
		t.Fatalf("exit = %d\nstdout:\n%s\nstderr:\n%s", result.ExitCode, result.Stdout, result.Stderr)
	}
	data, err := os.ReadFile(filepath.Join(out, "result.json"))
	if err != nil {
		t.Fatal(err)
	}
	rehearsal, err := report.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(rehearsal.Paths) != 1 || rehearsal.Paths[0].Status != runner.Passed {
		t.Fatalf("expected one passing path, got %+v", rehearsal.Paths)
	}
	phases := make(map[string]runner.PhaseResult)
	for _, phase := range rehearsal.Paths[0].Phases {
		phases[phase.Name] = phase
	}
	oldID := verifyServiceImages(t, phases["install"], "1.36", "app")
	newID := verifyServiceImages(t, phases["upgrade"], "1.37", "app", "sidecar")
	if oldID == newID {
		t.Error("the app image ID did not change on upgrade")
	}
	if leaked := difference(projects(t, root), before); len(leaked) != 0 {
		t.Errorf("Docker projects remain after the two-file path: %v", leaked)
	}
}

func verifyServiceImages(t *testing.T, phase runner.PhaseResult, tag string, services ...string) string {
	t.Helper()
	if phase.Status != runner.Passed || phase.ImageError != "" || len(phase.Images) != len(services) {
		t.Fatalf("unexpected image evidence: %+v", phase)
	}
	byService := make(map[string]target.Image)
	for _, image := range phase.Images {
		byService[image.Service] = image
	}
	for _, name := range services {
		image := byService[name]
		if image.Name != "busybox" || image.Tag != tag || !strings.HasPrefix(image.ImageID, "sha256:") || !strings.HasPrefix(image.Digest, "sha256:") {
			t.Errorf("%s image for %s: %+v", phase.Name, name, image)
		}
	}
	return byService["app"].ImageID
}
