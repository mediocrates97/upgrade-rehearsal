// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type sqlAction struct {
	spec manifest.SQL
	argv []string
}

func newSQLAction(spec manifest.SQL) (sqlAction, error) {
	if spec.Service == "" {
		return sqlAction{}, fmt.Errorf("sql.service: provide a database service")
	}
	if (spec.Query == "") == (spec.File == "") {
		return sqlAction{}, fmt.Errorf("sql: provide exactly one of query or file")
	}
	if err := spec.ValidateEnvironment(); err != nil {
		return sqlAction{}, fmt.Errorf("sql.env: %w", err)
	}
	var argv []string
	switch spec.EffectiveEngine() {
	case "postgres":
		argv = []string{"psql", "-X", "-A", "-t", "-w", "-v", "ON_ERROR_STOP=1"}
		if spec.User != "" {
			argv = append(argv, "-U", spec.User)
		}
		if spec.Database != "" {
			argv = append(argv, "-d", spec.Database)
		}
		argv = append(argv, "-f", "-")
	case "mysql", "mariadb":
		argv = []string{spec.EffectiveEngine(), "--no-defaults"}
		if spec.EffectiveEngine() == "mysql" {
			argv = append(argv, "--no-login-paths")
		}
		argv = append(argv, "--batch", "--raw", "--skip-column-names")
		if spec.User != "" {
			argv = append(argv, "--user="+spec.User)
		}
		if spec.Database != "" {
			argv = append(argv, "--database="+spec.Database)
		}
	default:
		return sqlAction{}, fmt.Errorf("sql.engine: choose postgres, mysql, or mariadb")
	}
	return sqlAction{spec: spec, argv: argv}, nil
}

func (a sqlAction) run(ctx context.Context, env Env) Outcome {
	if env.Target == nil {
		return Outcome{Status: Error, Message: "sql target is unavailable"}
	}
	var input io.Reader = strings.NewReader(a.spec.Query + "\n")
	if a.spec.File != "" {
		path := a.spec.File
		if !filepath.IsAbs(path) {
			path = filepath.Join(env.ManifestDir, path)
		}
		file, err := os.Open(path) //nolint:gosec // The manifest-selected file is validated and resolved against its directory.
		if err != nil {
			return Outcome{Status: Error, Message: "read sql.file: " + a.hidePassword(err.Error())}
		}
		defer func() { _ = file.Close() }()
		input = file
	}
	argv := a.argv
	if len(a.spec.Env) > 0 {
		argv = append([]string{"sh", "-c", sqlEnvironmentLauncher, "rehearse-sql"}, argv...)
		input = sqlEnvironmentInput(a.spec.Env, input)
	}
	result, err := env.Target.Exec(ctx, a.spec.Service, argv, input)
	excerpt := string(result.Stdout)
	if excerpt == "" {
		excerpt = string(result.Stderr)
	}
	excerpt = a.hidePassword(excerpt)
	var failure *target.Failure
	if errors.As(err, &failure) && failure.Kind == target.ApplicationFailure && result.ExitCode != 0 {
		err = nil
	}
	if err := commandOutputError(err, result); err != nil {
		return Outcome{Status: Error, Message: "sql could not run: " + a.hidePassword(err.Error()), Excerpt: excerpt}
	}
	if result.ExitCode != 0 {
		return Outcome{Status: Failed, Message: fmt.Sprintf("%s: expected exit code 0, got %d: %s", a.argv[0], result.ExitCode, boundedExcerpt(a.hidePassword(string(result.Stderr)))), Excerpt: excerpt}
	}
	if a.spec.Query != "" && strings.TrimSpace(string(result.Stdout)) != strings.TrimSpace(a.spec.Expect) {
		return Outcome{Status: Failed, Message: fmt.Sprintf("expect: expected %q, got %q", boundedExcerpt(a.hidePassword(a.spec.Expect)), boundedExcerpt(a.hidePassword(string(result.Stdout)))), Excerpt: excerpt}
	}
	return Outcome{Status: Passed, Excerpt: excerpt}
}

func (a sqlAction) hidePassword(text string) string {
	for _, key := range []string{"PGPASSWORD", "MYSQL_PWD"} {
		if password := a.spec.Env[key]; password != "" {
			text = strings.ReplaceAll(text, password, "[REDACTED]")
		}
	}
	return text
}

// The script is fixed. The stream holds an environment count and each name,
// value line count, and literal value. The client inherits stdin for SQL.
const sqlEnvironmentLauncher = `
set +x
IFS= read -r rehearse_sql_count || exit 125
while [ "$rehearse_sql_count" -gt 0 ]; do
  IFS= read -r rehearse_sql_name || exit 125
  IFS= read -r rehearse_sql_lines || exit 125
  IFS= read -r rehearse_sql_value || exit 125
  while [ "$rehearse_sql_lines" -gt 1 ]; do
    IFS= read -r rehearse_sql_line || exit 125
    rehearse_sql_value="$rehearse_sql_value
$rehearse_sql_line"
    rehearse_sql_lines=$((rehearse_sql_lines - 1))
  done
  export "$rehearse_sql_name=$rehearse_sql_value" || exit 125
  rehearse_sql_count=$((rehearse_sql_count - 1))
done
exec "$@"
`

func sqlEnvironmentInput(env map[string]string, sql io.Reader) io.Reader {
	var frame strings.Builder
	_, _ = fmt.Fprintln(&frame, len(env))
	for _, name := range slices.Sorted(maps.Keys(env)) {
		value := env[name]
		_, _ = fmt.Fprintf(&frame, "%s\n%d\n%s\n", name, strings.Count(value, "\n")+1, value)
	}
	return io.MultiReader(strings.NewReader(frame.String()), sql)
}
