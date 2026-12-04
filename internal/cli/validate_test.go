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
)

func TestValidateFileGoldens(t *testing.T) {
	t.Chdir("../manifest")
	fixtures, err := filepath.Glob("testdata/invalid/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range fixtures {
		t.Run(filepath.Base(path), func(t *testing.T) {
			var stderr bytes.Buffer
			if code := validateFile(context.Background(), path, &stderr); code != 2 {
				t.Errorf("exit code = %d, want 2", code)
			}
			got := stderr.String()
			fixtureDir, err := filepath.Abs(filepath.Dir(path))
			if err != nil {
				t.Fatal(err)
			}
			got = strings.ReplaceAll(got, fixtureDir+string(filepath.Separator), "")
			golden := strings.TrimSuffix(path, ".yaml") + ".errors"
			want, err := os.ReadFile(golden) //nolint:gosec // Golden files are selected from the test fixture directory.
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("stderr mismatch\ngot:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

func TestValidateCommand(t *testing.T) {
	t.Run("explicit file", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"validate", "-f", "../manifest/testdata/valid/architecture.yaml"}, &stdout, &stderr)
		if code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
			t.Errorf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
	})
	t.Run("default file", func(t *testing.T) {
		dir := t.TempDir()
		manifestData, err := os.ReadFile("../manifest/testdata/valid/minimal.yaml")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "rehearsal.yaml"), manifestData, 0o600); err != nil { //nolint:gosec // t.TempDir and a fixed name keep this test write inside its private directory.
			t.Fatal(err)
		}
		composeData, err := os.ReadFile("../manifest/testdata/valid/compose.yaml")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "compose.yaml"), composeData, 0o600); err != nil { //nolint:gosec // t.TempDir and a fixed name keep this test write inside its private directory.
			t.Fatal(err)
		}
		t.Chdir(dir)
		var stdout, stderr bytes.Buffer
		code := Run(context.Background(), []string{"validate"}, &stdout, &stderr)
		if code != 0 || stdout.Len() != 0 || stderr.Len() != 0 {
			t.Errorf("code=%d stdout=%q stderr=%q", code, stdout.String(), stderr.String())
		}
	})
}
