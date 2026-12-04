// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestHTMLGolden(t *testing.T) {
	got, err := HTML(fixedResult())
	if err != nil {
		t.Fatal(err)
	}
	const golden = "testdata/html.golden.html"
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
		t.Errorf("HTML differs from %s", golden)
	}
	for _, phrase := range []string{"A pass covers this scenario only", "Upgrade path matrix", "Path details", "row count", "1.5", "failed"} {
		if !bytes.Contains(got, []byte(phrase)) {
			t.Errorf("HTML missing %q", phrase)
		}
	}
}

func TestHTMLEscapesHostileStrings(t *testing.T) {
	result := fixedResult()
	result.Scenario.Application = `<script>alert("x")</script>`
	result.Paths[0].Message = `<img src=x onerror=alert(1)>`
	result.Paths[0].FailureStep = `step"><script>bad()</script>`
	result.Scenario.Versions[0] = `<b>evil</b>`
	got, err := HTML(result)
	if err != nil {
		t.Fatal(err)
	}
	for _, unsafe := range []string{`<script>alert`, `<img src=x`, `<b>evil</b>`, `<script>bad()`} {
		if strings.Contains(string(got), unsafe) {
			t.Errorf("unsafe HTML survived escaping: %q", unsafe)
		}
	}
	if !strings.Contains(string(got), `&lt;script&gt;`) || !strings.Contains(string(got), `&lt;img`) {
		t.Errorf("escaped text missing from HTML")
	}
}
