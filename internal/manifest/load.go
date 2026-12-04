// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"
)

// Load reads one manifest, rejects unknown fields, and applies defaults.
func Load(path string) (*Manifest, error) {
	data, err := os.ReadFile(path) //nolint:gosec // Loading the caller-selected manifest file is the purpose of this API.
	if err != nil {
		return nil, fmt.Errorf("read manifest %s: %w", path, err)
	}
	var manifest Manifest
	if err := yaml.Load(data, &manifest, yaml.WithKnownFields(), yaml.WithUniqueKeys()); err != nil {
		return nil, fmt.Errorf("decode manifest %s: %w", path, err)
	}
	manifest.defaults()
	if err := manifest.resolveFiles(path); err != nil {
		return nil, err
	}
	return &manifest, nil
}

func (m *Manifest) defaults() {
	if m.Paths.To == "" && len(m.Versions) > 0 {
		m.Paths.To = m.Versions[len(m.Versions)-1]
	}
	if m.Paths.Strategy == "" {
		m.Paths.Strategy = "direct"
	}
	if m.Paths.From.Last == 0 && !m.Paths.From.All && len(m.Paths.From.Versions) == 0 {
		m.Paths.From.All = true
	}
	defaultDuration(&m.Health.Timeout, 2*time.Minute)
	defaultDuration(&m.Timeouts.Install, 5*time.Minute)
	defaultDuration(&m.Timeouts.Upgrade, 10*time.Minute)
	defaultDuration(&m.Timeouts.Path, 30*time.Minute)
}

func defaultDuration(slot **Duration, value time.Duration) {
	if *slot == nil {
		parsed := Duration(value)
		*slot = &parsed
	}
}

func (m *Manifest) resolveFiles(path string) error {
	dir, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("resolve manifest directory %s: %w", path, err)
	}
	if m.Target.Compose != nil {
		m.Target.Compose.File = resolveFile(dir, m.Target.Compose.File)
	}
	if m.Target.Helm != nil && (strings.HasPrefix(m.Target.Helm.Chart, "./") || strings.HasPrefix(m.Target.Helm.Chart, "../") || filepath.IsAbs(m.Target.Helm.Chart)) {
		m.Target.Helm.Chart = resolveFile(dir, m.Target.Helm.Chart)
	}
	for _, steps := range [][]Step{m.Seed, m.Hooks.BeforeUpgrade, m.Hooks.AfterUpgrade, m.Assertions, m.Health.Checks} {
		for i := range steps {
			if steps[i].Exec != nil {
				steps[i].Exec.StdinFile = resolveFile(dir, steps[i].Exec.StdinFile)
			}
			if steps[i].SQL != nil {
				steps[i].SQL.File = resolveFile(dir, steps[i].SQL.File)
			}
		}
	}
	return nil
}

func resolveFile(dir, file string) string {
	if file == "" || filepath.IsAbs(file) {
		return file
	}
	return filepath.Join(dir, file)
}
