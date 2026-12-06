// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestPlanFileGoldens(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			path := "../manifest/testdata/valid/architecture.yaml"
			if code := planFile(context.Background(), path, format, &stdout, &stderr); code != 0 {
				t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
			}
			golden := filepath.Join("testdata", "plan-"+format+".golden")
			if os.Getenv("UPDATE_GOLDEN") == "1" {
				if err := os.WriteFile(golden, stdout.Bytes(), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden) //nolint:gosec // The path is a fixed test fixture selected by format.
			if err != nil {
				t.Fatal(err)
			}
			if stdout.String() != string(want) || stderr.Len() != 0 {
				t.Errorf("stdout = %q, want %q; stderr = %q", stdout.String(), want, stderr.String())
			}
		})
	}
}

func TestPlanInvalidManifestUsesValidationOutput(t *testing.T) {
	path := "../manifest/testdata/invalid/semantic.yaml"
	var planOut, validateOut, stdout bytes.Buffer
	if code := planFile(context.Background(), path, "text", &stdout, &planOut); code != 2 {
		t.Errorf("plan exit code = %d, want 2", code)
	}
	if code := validateFile(context.Background(), path, &validateOut); code != 2 {
		t.Errorf("validate exit code = %d, want 2", code)
	}
	if planOut.String() != validateOut.String() || stdout.Len() != 0 {
		t.Errorf("plan diagnostics differ from validate: %q vs %q", planOut.String(), validateOut.String())
	}
}

func TestPlanCommandFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"plan", "-f", "../manifest/testdata/valid/architecture.yaml", "-o", "json"}, &stdout, &stderr)
	if code != 0 || !bytes.Contains(stdout.Bytes(), []byte(`"id": "path-0-3"`)) || stderr.Len() != 0 {
		t.Errorf("code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	code = Run(context.Background(), []string{"plan", "-o", "xml"}, &stdout, &stderr)
	if code != 2 || !bytes.Contains(stderr.Bytes(), []byte("choose text or json")) {
		t.Errorf("invalid format: code = %d, stderr = %q", code, stderr.String())
	}
}

func TestPlanDefaultFile(t *testing.T) {
	dir := t.TempDir()
	for _, fixture := range []string{"minimal.yaml", "compose.yaml"} {
		data, err := os.ReadFile(filepath.Join("../manifest/testdata/valid", fixture)) //nolint:gosec // The fixture names are fixed in this test.
		if err != nil {
			t.Fatal(err)
		}
		name := fixture
		if fixture == "minimal.yaml" {
			name = "rehearsal.yaml"
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil { //nolint:gosec // The destination stays inside this test's private directory.
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"plan"}, &stdout, &stderr); code != 0 || !bytes.Contains(stdout.Bytes(), []byte("path-0-1")) {
		t.Errorf("code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

func TestPlanVariantFilter(t *testing.T) {
	file := "../manifest/testdata/valid/variants.yaml"
	var stdout, stderr bytes.Buffer
	code := Run(t.Context(), []string{"plan", "-f", file, "--variant", "postgres", "-o", "json"}, &stdout, &stderr)
	if code != 0 || !bytes.Contains(stdout.Bytes(), []byte(`"variant": "postgres"`)) || bytes.Contains(stdout.Bytes(), []byte(`"variant": "sqlite"`)) {
		t.Errorf("code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	code = Run(t.Context(), []string{"plan", "-f", file, "--variant", "absent"}, &stdout, &stderr)
	if code != 2 || !bytes.Contains(stderr.Bytes(), []byte("unknown variant")) {
		t.Errorf("unknown variant code = %d, stderr = %q", code, stderr.String())
	}
}
