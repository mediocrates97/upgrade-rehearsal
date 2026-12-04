// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"bytes"
	"encoding/xml"
	"os"
	"testing"

	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
)

func TestJUnitGoldenAndStates(t *testing.T) {
	result := fixedResult()
	result.Paths = append(result.Paths, Path{ID: "path-error", From: "0", To: "2", Status: runner.Error, FailurePhase: "upgrade", FailureHop: 1, Message: "image unavailable"}, Path{ID: "path-skipped", From: "0.5", To: "2", Status: runner.Skipped})
	got, err := JUnit(result)
	if err != nil {
		t.Fatal(err)
	}
	const golden = "testdata/junit.golden.xml"
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(golden, got, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("JUnit output differs from %s\ngot:\n%s\nwant:\n%s", golden, got, want)
	}
	var suites junitSuites
	if err := xml.Unmarshal(got, &suites); err != nil {
		t.Fatal(err)
	}
	if len(suites.Suites) != 1 || suites.Suites[0].Failures != 1 || suites.Suites[0].Errors != 1 || suites.Suites[0].Skipped != 1 || len(suites.Suites[0].Cases) != 4 {
		t.Errorf("incorrect JUnit counts: %+v", suites)
	}
}
