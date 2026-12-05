// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v4"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr string
	}{
		{name: "architecture example", file: "valid/architecture.yaml"},
		{name: "minimal defaults", file: "valid/minimal.yaml"},
		{name: "unknown field", file: "invalid/unknown-field.yaml", wantErr: "unknownKey"},
		{name: "bad duration", file: "invalid/bad-duration.yaml", wantErr: "yesterday"},
		{name: "Helm target", file: "valid/helm.yaml"},
		{name: "version overrides", file: "valid/version-overrides.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest, err := Load(filepath.Join("testdata", tt.file))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Load() error = %v, want field %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if manifest.Paths.To != manifest.Versions[len(manifest.Versions)-1].Name {
				t.Errorf("paths.to = %q, want last version", manifest.Paths.To)
			}
			if manifest.Paths.Strategy != "direct" || manifest.Timeouts.Path == nil || time.Duration(*manifest.Timeouts.Path) != 30*time.Minute {
				t.Errorf("defaults not applied: paths=%+v timeouts=%+v", manifest.Paths, manifest.Timeouts)
			}
			if strings.Contains(tt.file, "minimal") && !manifest.Paths.From.All {
				t.Error("omitted paths.from should select all older versions")
			}
			if manifest.Target.Compose != nil && !filepath.IsAbs(manifest.Target.Compose.File) {
				t.Errorf("target.compose.file not resolved: %q", manifest.Target.Compose.File)
			}
			if manifest.Target.Helm != nil {
				if !filepath.IsAbs(manifest.Target.Helm.Chart) || !filepath.IsAbs(manifest.Target.Helm.Values[0]) {
					t.Errorf("Helm paths not resolved: %+v", manifest.Target.Helm)
				}
			}
			if strings.Contains(tt.file, "architecture") && (manifest.Seed[0].SQL == nil || !filepath.IsAbs(manifest.Seed[0].SQL.File)) {
				t.Error("seed SQL file not resolved")
			}
		})
	}
}

func TestLoadVersionOverrides(t *testing.T) {
	m, err := Load("testdata/valid/version-overrides.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Versions) != 2 || m.Versions[0].Name != "1.9.0" || m.Versions[0].Compose != nil || m.Versions[1].Name != "2.0.0" {
		t.Fatalf("versions = %+v", m.Versions)
	}
	want, err := filepath.Abs("testdata/valid/versioned/compose.v2.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if version := m.Versions[1]; version.Compose == nil || version.Compose.File != want || version.Env["DB_IMAGE_TAG"] != "16" || m.Target.Compose.Env["DB_IMAGE_TAG"] != "15" {
		t.Fatalf("version = %+v, target = %+v", version, m.Target.Compose)
	}
}

func TestVersionObjectsRejectUnknownAndDuplicateKeys(t *testing.T) {
	for _, input := range []string{
		`{name: "2", unexpected: value}`,
		`{name: "2", compose: {file: compose.yaml, unexpected: value}}`,
		`{name: "2", env: {DB_IMAGE_TAG: "15", DB_IMAGE_TAG: "16"}}`,
	} {
		var decoded Version
		if err := yaml.Load([]byte(input), &decoded); err == nil {
			t.Errorf("accepted invalid version object %s", input)
		}
	}
}
