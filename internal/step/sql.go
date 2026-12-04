// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type sqlAction struct{ spec manifest.SQL }

func newSQLAction(spec manifest.SQL) (sqlAction, error) {
	if spec.Service == "" {
		return sqlAction{}, fmt.Errorf("sql.service: provide a database service")
	}
	if (spec.Query == "") == (spec.File == "") {
		return sqlAction{}, fmt.Errorf("sql: provide exactly one of query or file")
	}
	return sqlAction{spec: spec}, nil
}

func (a sqlAction) run(ctx context.Context, env Env) Outcome {
	if env.Target == nil {
		return Outcome{Status: Error, Message: "sql target is unavailable"}
	}
	argv := []string{"psql", "-X", "-A", "-t", "-v", "ON_ERROR_STOP=1"}
	if a.spec.User != "" {
		argv = append(argv, "-U", a.spec.User)
	}
	if a.spec.Database != "" {
		argv = append(argv, "-d", a.spec.Database)
	}
	var input io.Reader
	if a.spec.File == "" {
		argv = append(argv, "-c", a.spec.Query)
	} else {
		path := a.spec.File
		if !filepath.IsAbs(path) {
			path = filepath.Join(env.ManifestDir, path)
		}
		file, err := os.Open(path) //nolint:gosec // The manifest-selected file is validated and resolved against its directory.
		if err != nil {
			return Outcome{Status: Error, Message: "read sql.file: " + err.Error()}
		}
		defer func() { _ = file.Close() }()
		input = file
		argv = append(argv, "-f", "-")
	}
	if len(a.spec.Env) > 0 {
		argv = append(append([]string{"env"}, envPairs(a.spec.Env)...), argv...)
	}
	result, err := env.Target.Exec(ctx, a.spec.Service, argv, input)
	excerpt := string(result.Stdout)
	if excerpt == "" {
		excerpt = string(result.Stderr)
	}
	var failure *target.Failure
	if errors.As(err, &failure) && failure.Kind == target.ApplicationFailure && result.ExitCode != 0 {
		err = nil
	}
	if err != nil {
		return Outcome{Status: Error, Message: "sql could not run: " + err.Error(), Excerpt: excerpt}
	}
	if result.ExitCode != 0 {
		return Outcome{Status: Failed, Message: fmt.Sprintf("psql: expected exit code 0, got %d: %s", result.ExitCode, boundedExcerpt(string(result.Stderr))), Excerpt: excerpt}
	}
	if a.spec.Query != "" && strings.TrimSpace(string(result.Stdout)) != strings.TrimSpace(a.spec.Expect) {
		return Outcome{Status: Failed, Message: fmt.Sprintf("expect: expected %q, got %q", boundedExcerpt(strings.TrimSpace(a.spec.Expect)), boundedExcerpt(strings.TrimSpace(string(result.Stdout)))), Excerpt: excerpt}
	}
	return Outcome{Status: Passed, Excerpt: excerpt}
}
