// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestValidateFixtures(t *testing.T) {
	valid, err := filepath.Glob("testdata/valid/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range valid {
		if filepath.Base(path) == "compose.yaml" {
			continue // The Compose file supports the manifest fixtures.
		}
		t.Run(filepath.Base(path), func(t *testing.T) {
			m, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := m.Validate(); len(got) != 0 {
				t.Fatalf("Validate() = %v, want no problems", got)
			}
		})
	}
	invalid, err := filepath.Glob("testdata/invalid/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(invalid)
	for _, path := range invalid {
		t.Run(filepath.Base(path), func(t *testing.T) {
			m, loadErr := Load(path)
			var lines []string
			if loadErr != nil {
				lines = append(lines, "manifest: "+loadErr.Error())
			} else {
				for _, problem := range m.Validate() {
					lines = append(lines, problem.Error())
				}
			}
			got := strings.Join(lines, "\n") + "\n"
			fixtureDir, err := filepath.Abs(filepath.Dir(path))
			if err != nil {
				t.Fatal(err)
			}
			got = strings.ReplaceAll(got, fixtureDir+string(filepath.Separator), "")
			golden := strings.TrimSuffix(path, ".yaml") + ".errors"
			if os.Getenv("UPDATE_GOLDEN") == "1" {
				if err := os.WriteFile(golden, []byte(got), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden) //nolint:gosec // The test reads a fixture path from its own testdata directory.
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("problems mismatch\ngot:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}
