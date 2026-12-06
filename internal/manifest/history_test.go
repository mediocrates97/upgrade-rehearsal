// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"strings"
	"testing"
)

func TestHistoryAndSeedAtValidation(t *testing.T) {
	m, err := Load("testdata/valid/minimal.yaml")
	if err != nil {
		t.Fatal(err)
	}
	m.Paths.History = []string{"2", "1"}
	m.Seed = []Step{{Name: "seed", At: "absent", Exec: &Exec{Command: []string{"true"}}}}
	m.Assertions = []Step{{Name: "assert", At: "1", Exec: &Exec{Command: []string{"true"}}}}
	var got []string
	for _, problem := range m.Validate() {
		got = append(got, problem.Path)
	}
	for _, want := range []string{"paths.history[1]", "seed[0].at", "assertions[0].at"} {
		if !strings.Contains(strings.Join(got, ","), want) {
			t.Errorf("missing %s in %v", want, got)
		}
	}
}
