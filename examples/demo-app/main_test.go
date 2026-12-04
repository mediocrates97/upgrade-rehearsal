// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"strings"
	"testing"
)

func TestMigrationPlansExposeSkippedReleaseBug(t *testing.T) {
	for _, test := range []struct {
		version      string
		wantBackfill bool
		wantNotNull  bool
	}{
		{"1.0.0", false, false},
		{"1.1.0", false, false},
		{"1.2.0", true, false},
		{"2.0.0", false, true},
	} {
		t.Run(test.version, func(t *testing.T) {
			statements, err := migrationStatements(test.version)
			if err != nil {
				t.Fatal(err)
			}
			joined := strings.Join(statements, "\n")
			if got := strings.Contains(joined, "UPDATE customers SET email_normalized"); got != test.wantBackfill {
				t.Errorf("backfill present = %v, want %v", got, test.wantBackfill)
			}
			if got := strings.Contains(joined, "ALTER COLUMN email_normalized SET NOT NULL"); got != test.wantNotNull {
				t.Errorf("NOT NULL present = %v, want %v", got, test.wantNotNull)
			}
			if test.wantNotNull && !strings.Contains(joined, "ADD COLUMN IF NOT EXISTS email_normalized") {
				t.Error("2.0.0 must prepare the column before enforcing NOT NULL")
			}
		})
	}
	if _, err := migrationStatements("3.0.0"); err == nil {
		t.Error("unknown version was accepted")
	}
}
