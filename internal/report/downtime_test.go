// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"strings"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
)

func TestDowntimeAppearsByHop(t *testing.T) {
	result := fixedResult()
	duration := 1500 * time.Millisecond
	result.Paths[0].Phases = append(result.Paths[0].Phases, runner.PhaseResult{Name: "health", Version: "2", Hop: 2, Status: runner.Passed, Downtime: &duration})
	markdown, err := Markdown(result)
	if err != nil || !strings.Contains(string(markdown), "2: 1.5s") || !strings.Contains(string(markdown), "measured on this data set and machine") {
		t.Errorf("Markdown = %s, err = %v", markdown, err)
	}
	html, err := HTML(result)
	if err != nil || !strings.Contains(string(html), "Downtime: 1.5s") {
		t.Errorf("HTML = %s, err = %v", html, err)
	}
}
