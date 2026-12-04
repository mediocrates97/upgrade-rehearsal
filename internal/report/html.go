// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"sort"
	"strings"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
)

//go:embed report.html
var htmlSource string

type matrixCell struct {
	Path *Path
}

type matrixRow struct {
	From  string
	Cells []matrixCell
}

type htmlView struct {
	Result
	Date    string
	Summary string
	Columns []string
	Rows    []matrixRow
}

// HTML renders a self-contained, escaped matrix and path timeline.
func HTML(result Result) ([]byte, error) {
	if result.ReportVersion != Version {
		return nil, fmt.Errorf("reportVersion %d: expected %d", result.ReportVersion, Version)
	}
	view := htmlView{Result: result, Date: result.EndedAt.UTC().Format("2 January 2006, 15:04 UTC"), Summary: htmlSummary(result.Paths)}
	view.Columns, view.Rows = buildMatrix(result)
	tmpl, err := template.New("report").Funcs(template.FuncMap{"join": func(items []string) string { return strings.Join(items, " → ") }, "duration": func(d time.Duration) string { return d.Round(time.Millisecond).String() }}).Parse(htmlSource)
	if err != nil {
		return nil, fmt.Errorf("parse embedded HTML report: %w", err)
	}
	var output bytes.Buffer
	if err := tmpl.Execute(&output, view); err != nil {
		return nil, fmt.Errorf("render HTML report: %w", err)
	}
	return output.Bytes(), nil
}

func htmlSummary(paths []Path) string {
	counts := map[runner.Status]int{}
	for _, path := range paths {
		counts[path.Status]++
	}
	return fmt.Sprintf("%d paths: %d passed, %d failed, %d errors, %d skipped", len(paths), counts[runner.Passed], counts[runner.Failed], counts[runner.Error], counts[runner.Skipped])
}

func buildMatrix(result Result) ([]string, []matrixRow) {
	fromSet, toSet := map[string]bool{}, map[string]bool{}
	paths := make(map[string]*Path, len(result.Paths))
	for i := range result.Paths {
		path := &result.Paths[i]
		fromSet[path.From], toSet[path.To] = true, true
		paths[path.From+"\x00"+path.To] = path
	}
	order := make(map[string]int, len(result.Scenario.Versions))
	for i, version := range result.Scenario.Versions {
		order[version] = i
	}
	var from, to []string
	for version := range fromSet {
		from = append(from, version)
	}
	for version := range toSet {
		to = append(to, version)
	}
	sort.Slice(from, func(i, j int) bool { return order[from[i]] < order[from[j]] })
	sort.Slice(to, func(i, j int) bool { return order[to[i]] < order[to[j]] })
	rows := make([]matrixRow, 0, len(from))
	for _, source := range from {
		row := matrixRow{From: source}
		for _, destination := range to {
			row.Cells = append(row.Cells, matrixCell{Path: paths[source+"\x00"+destination]})
		}
		rows = append(rows, row)
	}
	return to, rows
}
