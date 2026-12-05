// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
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
			if manifest.Paths.To != manifest.Versions[len(manifest.Versions)-1] {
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
