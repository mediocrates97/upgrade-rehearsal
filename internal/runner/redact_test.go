// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/step"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

func TestRedactor(t *testing.T) {
	m := &manifest.Manifest{
		Redact:   []string{"CUSTOM_VALUE"},
		Target:   manifest.Target{Compose: &manifest.ComposeTarget{Env: map[string]string{"DB_PASSWORD": "compose-secret"}}},
		Versions: []manifest.Version{{Name: "2", Env: map[string]string{"DB_PASSWORD": "version-secret"}}},
		Seed:     []manifest.Step{{Name: "seed", Exec: &manifest.Exec{Env: map[string]string{"API_TOKEN": "abc123"}}}},
		Assertions: []manifest.Step{{Name: "database", SQL: &manifest.SQL{
			Engine: "mariadb", Env: map[string]string{"MYSQL_PWD": "synthetic-db-password"}, //nolint:gosec // Synthetic redaction fixture, never used for authentication.
		}}},
	}
	r := NewRedactor(m, []string{"CUSTOM_VALUE=hello\nworld", "DB_PASSWORD=p4ss", "NORMAL=visible"})
	tests := []struct {
		name, input, want string
	}{
		{"inside a line", "prefix-p4ss-suffix", "prefix-[REDACTED]-suffix"},
		{"multi-line", "before hello\nworld after", "before [REDACTED] after"},
		{"manifest env", "token abc123 here", "token [REDACTED] here"},
		{"compose env", "compose-secret and version-secret", "[REDACTED] and [REDACTED]"},
		{"sql password", "log synthetic-db-password", "log [REDACTED]"},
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

func TestFailedAssertionRedactsQuotedSecret(t *testing.T) {
	const secret = "synthetic\n\"credential\""
	t.Setenv("REVIEW_VALUE", secret)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "returned "+secret)
	}))
	t.Cleanup(server.Close)
	m := &manifest.Manifest{Redact: []string{"REVIEW_VALUE"}, Assertions: []manifest.Step{{
		Name: "response", HTTP: &manifest.HTTP{URL: server.URL, BodyContains: "different response"},
	}}}
	result := Run(t.Context(), plan.Path{ID: "review-secret", From: "1", To: "1"}, Config{
		Manifest: m, Factory: func(plan.Path) (target.Target, error) { return &fakeTarget{}, nil }, OutDir: t.TempDir(),
	})
	if result.Status != Failed || result.FailurePhase != "assertions" || result.CollectionError != "" {
		t.Fatalf("assertion result = %+v", result)
	}
	assertClean := func(name, text string) {
		t.Helper()
		quoted := strconv.Quote(secret)
		if strings.Contains(text, secret) || strings.Contains(text, quoted[1:len(quoted)-1]) || !strings.Contains(text, "[REDACTED]") {
			t.Errorf("%s did not redact the synthetic value: %q", name, text)
		}
	}
	assertClean("result message", result.Message)
	for _, name := range []string{"step-03-00.txt", "timeline.tsv"} {
		data, err := os.ReadFile(filepath.Join(result.BundleDir, name)) //nolint:gosec // The test reads its own bundle.
		if err != nil {
			t.Fatal(err)
		}
		assertClean(name, string(data))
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
