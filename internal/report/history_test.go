// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"strings"
	"testing"

	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
)

func TestHistoryReportSections(t *testing.T) {
	result := fixedResult()
	result.Paths[0].History = []string{"0.5"}
	result.Paths[0].Phases = append([]runner.PhaseResult{{Name: "upgrade", Version: "1", History: true, Status: runner.Passed}}, result.Paths[0].Phases...)
	html, err := HTML(result)
	if err != nil || !strings.Contains(string(html), "History preparation") || !strings.Contains(string(html), "Rehearsed path") {
		t.Errorf("HTML = %s, err = %v", html, err)
	}
	markdown, err := Markdown(result)
	if err != nil || !strings.Contains(string(markdown), "History before from") || !strings.Contains(string(markdown), "0.5") {
		t.Errorf("Markdown = %s, err = %v", markdown, err)
	}
	data, err := JSON(result)
	if err != nil || !strings.Contains(string(data), `"history": true`) {
		t.Errorf("JSON = %s, err = %v", data, err)
	}
}
