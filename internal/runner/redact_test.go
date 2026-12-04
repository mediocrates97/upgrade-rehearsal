// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/step"
)

func TestRedactor(t *testing.T) {
	m := &manifest.Manifest{Redact: []string{"CUSTOM_VALUE"}, Seed: []manifest.Step{{Name: "seed", Exec: &manifest.Exec{Env: map[string]string{"API_TOKEN": "abc123"}}}}}
	r := NewRedactor(m, []string{"CUSTOM_VALUE=hello\nworld", "DB_PASSWORD=p4ss", "NORMAL=visible"})
	tests := []struct {
		name, input, want string
	}{
		{"inside a line", "prefix-p4ss-suffix", "prefix-[REDACTED]-suffix"},
		{"multi-line", "before hello\nworld after", "before [REDACTED] after"},
		{"manifest env", "token abc123 here", "token [REDACTED] here"},
		{"URL credentials", "visit https://user:pass@example.test/path", "visit https://[REDACTED]@example.test/path"},
		{"ordinary value", "visible", "visible"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := r.Clean(tt.input); got != tt.want {
				t.Errorf("Clean() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBundleRedactsResolvedManifestAndOutput(t *testing.T) {
	m := &manifest.Manifest{Redact: []string{"CUSTOM_VALUE"}, Seed: []manifest.Step{{Name: "seed", Exec: &manifest.Exec{Command: []string{"true"}, Env: map[string]string{"CUSTOM_VALUE": "first\nsecond"}}}}}
	r := NewRedactor(m, nil)
	result := PathResult{ID: "p", Phases: []PhaseResult{{Name: "seed", Status: Failed, Steps: []step.Outcome{{Name: "seed", Status: step.Failed, Message: "first\nsecond", Excerpt: "first\nsecond"}}}}}
	dir, err := CollectFailure(context.Background(), t.TempDir(), result, m, nil, r)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"resolved-manifest.yaml", "step-00-00.txt", "timeline.tsv"} {
		data, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // The test reads files from its own temporary bundle.
		if err != nil || strings.Contains(string(data), "first") || strings.Contains(string(data), "second") {
			t.Errorf("%s leaked secret or could not be read: %v, %q", name, err, data)
		}
	}
}
