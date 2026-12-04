// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestManifestReferenceExamples(t *testing.T) {
	file, err := os.Open("../../docs/manifest.md")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			t.Error(err)
		}
	}()
	scanner := bufio.NewScanner(file)
	var example strings.Builder
	inYAML := false
	count := 0
	for scanner.Scan() {
		line := scanner.Text()
		if line == "```yaml" {
			if inYAML {
				t.Fatal("nested YAML example")
			}
			inYAML = true
			continue
		}
		if line == "```" && inYAML {
			count++
			var m Manifest
			if err := yaml.Load([]byte(example.String()), &m, yaml.WithKnownFields(), yaml.WithUniqueKeys()); err != nil {
				t.Errorf("YAML example %d: %v", count, err)
			} else {
				m.defaults()
				if m.Target.Compose != nil && m.Target.Compose.File == "compose.yaml" {
					m.Target.Compose.File, err = filepath.Abs("testdata/valid/compose.yaml")
					if err != nil {
						t.Fatal(err)
					}
				}
				if problems := m.Validate(); len(problems) != 0 {
					t.Errorf("YAML example %d has validation problems: %v", count, problems)
				}
			}
			example.Reset()
			inYAML = false
			continue
		}
		if inYAML {
			example.WriteString(line)
			example.WriteByte('\n')
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if count == 0 || inYAML {
		t.Fatalf("found %d complete YAML examples; want at least one", count)
	}
}
