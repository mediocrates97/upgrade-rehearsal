// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"strings"
	"testing"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
)

func TestValidateCloneRun(t *testing.T) {
	paths := []plan.Path{{ID: "first"}, {ID: "second", History: []string{"old"}}}
	for _, tc := range []struct {
		name, selected, want string
		step                 manifest.Step
		keep                 bool
	}{
		{name: "one path", selected: "first"},
		{name: "history", selected: "second", want: "without history hops"},
		{name: "no eligible path", selected: "missing", want: "exactly one path"},
		{name: "keep", selected: "first", keep: true, want: "keep-on-failure"},
		{name: "host step", selected: "first", step: manifest.Step{Exec: &manifest.Exec{}}, want: "in-service"},
		{name: "http step", selected: "first", step: manifest.Step{HTTP: &manifest.HTTP{}}, want: "in-service"},
		{name: "container step", selected: "first", step: manifest.Step{Exec: &manifest.Exec{Service: "app"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &manifest.Manifest{Assertions: []manifest.Step{tc.step}}
			err := validateCloneRun(m, paths, map[string]bool{tc.selected: true}, tc.keep)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Errorf("validation error = %v, want %q", err, tc.want)
			}
		})
	}
}
