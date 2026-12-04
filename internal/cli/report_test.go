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

func TestRunWritesSelectedFormats(t *testing.T) {
	file := runFixture(t, "")
	for _, tt := range []struct {
		name, formats string
		wantFiles     []string
	}{
		{"default", "", []string{"result.json", "report.html"}},
		{"all", "json,junit,html,markdown", []string{"result.json", "junit.xml", "report.html", "supported-paths.md"}},
		{"junit only still keeps JSON", "junit", []string{"result.json", "junit.xml"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			var stdout, stderr bytes.Buffer
			code := runFile(context.Background(), file, runOptions{out: out, formats: tt.formats}, &stdout, &stderr, func(*manifest.Manifest, plan.Path, string) (target.Target, error) { return &runFakeTarget{}, nil })
			if code != 0 {
				t.Fatalf("run exit = %d, stderr = %q", code, stderr.String())
			}
			for _, name := range tt.wantFiles {
				data, err := os.ReadFile(filepath.Join(out, name)) //nolint:gosec // The test reads reports from its own temporary output directory.
				if err != nil || len(data) == 0 {
					t.Errorf("%s missing or empty: %v", name, err)
				}
			}
		})
	}
}

func TestReportCommandRendersSavedResultWithoutDocker(t *testing.T) {
	file := runFixture(t, "")
	out := filepath.Join(t.TempDir(), "run")
	var stdout, stderr bytes.Buffer
	if code := runFile(context.Background(), file, runOptions{out: out, formats: "json"}, &stdout, &stderr, func(*manifest.Manifest, plan.Path, string) (target.Target, error) { return &runFakeTarget{}, nil }); code != 0 {
		t.Fatalf("prepare result: code %d, stderr %q", code, stderr.String())
	}
	from := filepath.Join(out, "result.json")
	for _, tt := range []struct {
		format, contains string
	}{
		{"html", "Upgrade path matrix"},
		{"junit", "<testcase"},
		{"markdown", "| From version |"},
	} {
		t.Run(tt.format, func(t *testing.T) {
			stdout.Reset()
			stderr.Reset()
			code := Run(context.Background(), []string{"report", "--from", from, "--format", tt.format}, &stdout, &stderr)
			if code != 0 || !strings.Contains(stdout.String(), tt.contains) {
				t.Errorf("report code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
			}
		})
	}
	output := filepath.Join(t.TempDir(), "report.md")
	stdout.Reset()
	stderr.Reset()
	if code := Run(context.Background(), []string{"report", "--from", from, "--format", "markdown", "-o", output}, &stdout, &stderr); code != 0 {
		t.Fatalf("report -o code = %d, stderr = %q", code, stderr.String())
	}
	if data, err := os.ReadFile(output); err != nil || !strings.Contains(string(data), "From version") { //nolint:gosec // The test reads its own selected report file.
		t.Errorf("report output = %q, %v", data, err)
	}
}

func TestReportRejectsUnknownVersion(t *testing.T) {
	file := filepath.Join(t.TempDir(), "result.json")
	if err := os.WriteFile(file, []byte(`{"reportVersion":99}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := reportFile(context.Background(), file, "html", "", &stdout, &stderr)
	if code != 2 || !strings.Contains(stderr.String(), "reportVersion 99 is not supported") {
		t.Errorf("code = %d, stderr = %q", code, stderr.String())
	}
}

func TestRunRejectsUnknownFormatBeforeTarget(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runFile(context.Background(), "does-not-matter.yaml", runOptions{formats: "pdf"}, &stdout, &stderr, func(*manifest.Manifest, plan.Path, string) (target.Target, error) {
		t.Fatal("target was called")
		return nil, nil
	})
	if code != 2 || !strings.Contains(stderr.String(), "choose json, junit, html or markdown") {
		t.Errorf("code = %d, stderr = %q", code, stderr.String())
	}
}
