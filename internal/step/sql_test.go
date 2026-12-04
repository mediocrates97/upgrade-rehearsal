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
	fake := &fakeTarget{result: target.ExecResult{Stdout: []byte(" 3\n")}}
	step := sqlStep(t, manifest.SQL{Service: "db", User: "app", Database: "appdb", Query: "select count(*) from items", Expect: "3", Env: map[string]string{"PGPASSWORD": "secret"}})
	got := step.Run(context.Background(), Env{Target: fake})
	want := []string{"env", "PGPASSWORD=secret", "psql", "-X", "-A", "-t", "-v", "ON_ERROR_STOP=1", "-U", "app", "-d", "appdb", "-c", "select count(*) from items"}
	if got.Status != Passed || fake.service != "db" || !cmp.Equal(fake.argv, want) {
		t.Errorf("outcome = %+v, service = %q, argv diff = %s", got, fake.service, cmp.Diff(want, fake.argv))
	}
	fake.result.Stdout = []byte("2\n")
	got = step.Run(context.Background(), Env{Target: fake})
	if got.Status != Failed || !strings.Contains(got.Message, `expected "3", got "2"`) {
		t.Errorf("wrong row count = %+v", got)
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
	want := []string{"psql", "-X", "-A", "-t", "-v", "ON_ERROR_STOP=1", "-U", "app", "-d", "appdb", "-f", "-"}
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
