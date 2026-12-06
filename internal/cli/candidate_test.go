// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

func TestCandidatePlanAndRun(t *testing.T) {
	file := runFixture(t, "")
	var stdout, stderr bytes.Buffer
	code := Run(t.Context(), []string{"plan", "-f", file, "--candidate", "nightly", "-o", "json"}, &stdout, &stderr)
	if code != 0 || !strings.Contains(stdout.String(), `"to": "nightly"`) || !strings.Contains(stdout.String(), `"id": "path-1-2"`) {
		t.Fatalf("plan code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	code = runFile(context.Background(), file, runOptions{out: t.TempDir(), candidate: candidateOptions{version: "nightly"}}, &stdout, &stderr, func(m *manifest.Manifest, path plan.Path, _ string) (target.Target, error) {
		if m.Paths.To != "nightly" || path.To != "nightly" {
			t.Errorf("candidate target: manifest %q, path %q", m.Paths.To, path.To)
		}
		return &runFakeTarget{}, nil
	})
	if code != 0 || !strings.Contains(stdout.String(), "nightly") {
		t.Fatalf("run code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

func TestCandidateInheritsAndOverridesCompose(t *testing.T) {
	file := runFixture(t, "")
	m, err := manifest.Load(file)
	if err != nil {
		t.Fatal(err)
	}
	m.Versions[1].Compose = &manifest.VersionCompose{File: "old.yaml"}
	m.Versions[1].Env = map[string]string{"DB_TYPE": "sqlite", "KEEP": "yes"}
	newFile := filepath.Join(filepath.Dir(file), "new.yaml")
	if err := os.WriteFile(newFile, []byte("services: {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := appendCandidate(m, file, candidateOptions{version: "pr-123", composeFile: "new.yaml", env: []string{"DB_TYPE=postgres"}}); err != nil {
		t.Fatal(err)
	}
	got := m.Versions[2]
	if got.Compose.File != newFile || got.Env["DB_TYPE"] != "postgres" || got.Env["KEEP"] != "yes" || m.Versions[1].Env["DB_TYPE"] != "sqlite" {
		t.Errorf("candidate = %+v, prior = %+v", got, m.Versions[1])
	}
}

func TestCandidateRejectsInvalidInputs(t *testing.T) {
	file := runFixture(t, "")
	for _, tc := range []struct {
		name    string
		opts    candidateOptions
		message string
	}{
		{"duplicate", candidateOptions{version: "2"}, "already listed"},
		{"missing candidate", candidateOptions{env: []string{"X=y"}}, "pass --candidate"},
		{"bad pair", candidateOptions{version: "3", env: []string{"bad"}}, "KEY=VALUE"},
		{"bad key", candidateOptions{version: "3", env: []string{"BAD-KEY=x"}}, "environment variable name"},
		{"missing file", candidateOptions{version: "3", composeFile: "absent.yaml"}, "cannot be read"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			_, code := validatedManifestCandidate(t.Context(), file, tc.opts, &stderr)
			if code != 2 || !strings.Contains(stderr.String(), tc.message) {
				t.Errorf("code = %d, stderr = %q", code, stderr.String())
			}
		})
	}
}
