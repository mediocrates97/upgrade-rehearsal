// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

func TestVariantSteps(t *testing.T) {
	steps := []manifest.Step{{Name: "common"}, {Name: "sqlite", OnlyVariants: []string{"sqlite"}}, {Name: "postgres", OnlyVariants: []string{"postgres"}}}
	for _, tc := range []struct {
		variant string
		want    []string
	}{
		{"sqlite", []string{"common", "sqlite"}},
		{"postgres", []string{"common", "postgres"}},
	} {
		t.Run(tc.variant, func(t *testing.T) {
			var names []string
			for _, step := range variantSteps(steps, tc.variant) {
				names = append(names, step.Name)
			}
			if diff := cmp.Diff(tc.want, names); diff != "" {
				t.Errorf("steps (-want +got):\n%s", diff)
			}
		})
	}
}
