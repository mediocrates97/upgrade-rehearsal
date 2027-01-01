// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"fmt"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
)

func validateCloneRun(m *manifest.Manifest, paths []plan.Path, selected map[string]bool, keep bool) error {
	count := 0
	for _, path := range paths {
		if len(selected) != 0 && !selected[path.ID] {
			continue
		}
		if len(path.History) != 0 {
			return fmt.Errorf("clone-from: path %q must start at the deployed version without history hops", path.ID)
		}
		count++
	}
	if count != 1 {
		return fmt.Errorf("clone-from: select exactly one path from the deployed version")
	}
	if len(m.Seed) != 0 || keep {
		return fmt.Errorf("clone-from: omit seed steps and --keep-on-failure")
	}
	for _, steps := range [][]manifest.Step{m.Health.Checks, m.Hooks.BeforeUpgrade, m.Hooks.AfterUpgrade, m.Assertions} {
		for _, step := range steps {
			if step.HTTP != nil || (step.Exec != nil && step.Exec.Service == "") {
				return fmt.Errorf("clone-from: step %q must use an in-service exec or SQL check", step.Name)
			}
		}
	}
	return nil
}
