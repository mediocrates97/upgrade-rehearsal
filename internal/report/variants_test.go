// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"strings"
	"testing"
)

func TestVariantReportGrouping(t *testing.T) {
	result := fixedResult()
	result.Scenario.Variants = []string{"sqlite", "postgres"}
	sqlite := result.Paths[0]
	sqlite.ID = "path-0-2-sqlite"
	sqlite.Variant = "sqlite"
	postgres := result.Paths[0]
	postgres.ID = "path-0-2-postgres"
	postgres.Variant = "postgres"
	result.Paths = []Path{sqlite, postgres}
	groups := buildGroups(result)
	if len(groups) != 2 || groups[0].Rows[0].Cells[0].Path.Variant != "sqlite" || groups[1].Rows[0].Cells[0].Path.Variant != "postgres" {
		t.Errorf("groups = %+v", groups)
	}
	html, err := HTML(result)
	if err != nil || !strings.Contains(string(html), "<h3>postgres</h3>") {
		t.Errorf("HTML = %s, err = %v", html, err)
	}
	markdown, err := Markdown(result)
	if err != nil || !strings.Contains(string(markdown), "| Variant |") || !strings.Contains(string(markdown), "| postgres |") {
		t.Errorf("Markdown = %s, err = %v", markdown, err)
	}
	data, err := JSON(result)
	if err != nil || !strings.Contains(string(data), `"variant": "postgres"`) {
		t.Errorf("JSON = %s, err = %v", data, err)
	}
}
