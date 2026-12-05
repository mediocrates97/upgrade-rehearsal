// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

func sqlStep(t *testing.T, spec manifest.SQL) Step {
	t.Helper()
	step, err := New(manifest.Step{Name: "sql check", SQL: &spec})
	if err != nil {
		t.Fatal(err)
	}
	return step
}

func TestSQLQueryArgumentsAndExpectation(t *testing.T) {
	for _, tc := range []struct {
		name, passwordKey string
		argv              []string
	}{
		{"", "PGPASSWORD", []string{"psql", "-X", "-A", "-t", "-w", "-v", "ON_ERROR_STOP=1", "-U", "app", "-d", "appdb", "-f", "-"}},
		{"mysql", "MYSQL_PWD", []string{"mysql", "--no-defaults", "--no-login-paths", "--batch", "--raw", "--skip-column-names", "--user=app", "--database=appdb"}},
		{"mariadb", "MYSQL_PWD", []string{"mariadb", "--no-defaults", "--batch", "--raw", "--skip-column-names", "--user=app", "--database=appdb"}},
	} {
		t.Run(tc.argv[0], func(t *testing.T) {
			const password = "synthetic\ncredential $'"
			const query = "select count(*) from items"
			fake := &fakeTarget{result: target.ExecResult{Stdout: []byte(" 3\n")}}
			step := sqlStep(t, manifest.SQL{Engine: tc.name, Service: "db", User: "app", Database: "appdb", Query: query, Expect: "3", Env: map[string]string{tc.passwordKey: password}})
			got := step.Run(t.Context(), Env{Target: fake})
			want := append([]string{"sh", "-c", sqlEnvironmentLauncher, "rehearse-sql"}, tc.argv...)
			if got.Status != Passed || fake.service != "db" || !cmp.Equal(fake.argv, want) || fake.input != "1\n"+tc.passwordKey+"\n2\n"+password+"\n"+query+"\n" {
				t.Errorf("outcome = %+v, service = %q, argv diff = %s", got, fake.service, cmp.Diff(want, fake.argv))
			}
			fake.result.Stdout = []byte(password)
			got = step.Run(t.Context(), Env{Target: fake})
			if got.Status != Failed || !strings.Contains(got.Message, `got "[REDACTED]"`) || got.Excerpt != "[REDACTED]" {
				t.Errorf("wrong row count = %+v", got)
			}
		})
	}
}

func TestSQLFileStreamsToStdin(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "seed.sql"), []byte("select 1;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fake := &fakeTarget{}
	step := sqlStep(t, manifest.SQL{Service: "db", User: "app", Database: "appdb", File: "seed.sql"})
	got := step.Run(context.Background(), Env{Target: fake, ManifestDir: dir})
	want := []string{"psql", "-X", "-A", "-t", "-w", "-v", "ON_ERROR_STOP=1", "-U", "app", "-d", "appdb", "-f", "-"}
	if got.Status != Passed || fake.input != "select 1;\n" || !cmp.Equal(fake.argv, want) {
		t.Errorf("outcome = %+v, input = %q, argv diff = %s", got, fake.input, cmp.Diff(want, fake.argv))
	}
}

func TestSQLFailureClassification(t *testing.T) {
	step := sqlStep(t, manifest.SQL{Service: "db", Query: "bad", Expect: ""})
	fake := &fakeTarget{result: target.ExecResult{ExitCode: 3, Stderr: []byte("syntax error")}, err: &target.Failure{Kind: target.ApplicationFailure, Err: errors.New("exit 3")}}
	if got := step.Run(context.Background(), Env{Target: fake}); got.Status != Failed || !strings.Contains(got.Message, "syntax error") {
		t.Errorf("application failure = %+v", got)
	}
	fake.err = &target.Failure{Kind: target.EnvironmentFailure, Err: errors.New("daemon unavailable")}
	if got := step.Run(context.Background(), Env{Target: fake}); got.Status != Error {
		t.Errorf("environment failure = %+v", got)
	}
}

func TestSQLRejectsCutOutput(t *testing.T) {
	for _, tc := range []struct {
		name   string
		result target.ExecResult
	}{
		{name: "matching prefix", result: target.ExecResult{Stdout: []byte("3\n"), StdoutTruncated: true}},
		{name: "mismatching prefix", result: target.ExecResult{Stdout: []byte("2"), StdoutTruncated: true}},
		{name: "cut diagnostic", result: target.ExecResult{ExitCode: 3, Stderr: []byte("query error"), StderrTruncated: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			step := sqlStep(t, manifest.SQL{Service: "db", Query: "select count(*) from items", Expect: "3"})
			got := step.Run(t.Context(), Env{Target: &fakeTarget{result: tc.result}})
			if got.Status != Error || !strings.Contains(got.Message, "output was cut") {
				t.Errorf("outcome = %s, %q", got.Status, got.Message)
			}
		})
	}
}
