// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestMarkdownGolden(t *testing.T) {
	got, err := Markdown(fixedResult())
	if err != nil {
		t.Fatal(err)
	}
	const golden = "testdata/markdown.golden.md"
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
		t.Errorf("Markdown differs from %s\ngot:\n%s\nwant:\n%s", golden, got, want)
	}
}

func TestMarkdownEscapesTableCells(t *testing.T) {
	result := fixedResult()
	result.Paths[0].From = `1|<script>`
	result.Paths[0].RequiredStops = []string{"a\nb"}
	got, err := Markdown(result)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), `1\|&lt;script&gt;`) || !strings.Contains(string(got), "a<br>b") {
		t.Errorf("Markdown did not escape table cells: %s", got)
	}
}
