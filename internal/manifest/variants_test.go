// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestVariantLoadAndValidation(t *testing.T) {
	m, err := Load("testdata/valid/variants.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Variants[1].Compose.Files[0]; !filepath.IsAbs(got) || filepath.Base(got) != "compose.yaml" {
		t.Errorf("resolved file = %q", got)
	}
	if problems := m.Validate(); len(problems) != 0 {
		t.Errorf("valid variants: %v", problems)
	}
}

func TestVariantValidation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*Manifest)
		want   string
	}{
		{"duplicate", func(m *Manifest) { m.Variants[1].Name = "sqlite" }, "variants[1].name"},
		{"bad name", func(m *Manifest) { m.Variants[0].Name = "Bad Name" }, "variants[0].name"},
		{"missing file", func(m *Manifest) { m.Variants[1].Compose.Files = []string{"absent.yaml"} }, "variants[1].compose.files[0]"},
		{"reserved env", func(m *Manifest) { m.Variants[1].Env["APP_VERSION"] = "bad" }, "variants[1].env.APP_VERSION"},
		{"unknown only", func(m *Manifest) { m.Seed[0].OnlyVariants = []string{"mysql"} }, "seed[0].onlyVariants[0]"},
		{"duplicate only", func(m *Manifest) { m.Seed[0].OnlyVariants = []string{"postgres", "postgres"} }, "seed[0].onlyVariants[1]"},
		{"empty only", func(m *Manifest) { m.Seed[0].OnlyVariants = []string{} }, "seed[0].onlyVariants"},
		{"hook only", func(m *Manifest) {
			m.Hooks.BeforeUpgrade = []Step{{Name: "hook", OnlyVariants: []string{"sqlite"}, Exec: &Exec{Command: []string{"true"}}}}
		}, "hooks.beforeUpgrade[0].onlyVariants"},
		{"helm", func(m *Manifest) { m.Target.Type = "helm"; m.Target.Compose = nil }, "variants[0]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := Load("testdata/valid/variants.yaml")
			if err != nil {
				t.Fatal(err)
			}
			tc.change(m)
			var found bool
			for _, problem := range m.Validate() {
				if strings.HasPrefix(problem.Path, tc.want) {
					found = true
				}
			}
			if !found {
				t.Errorf("expected %s in %v", tc.want, m.Validate())
			}
		})
	}
}
