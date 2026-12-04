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
	"regexp"
	"sort"
	"strings"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type execAction struct {
	spec    manifest.Exec
	matches *regexp.Regexp
}

func newExecAction(spec manifest.Exec) (execAction, error) {
	if len(spec.Command) == 0 || spec.Command[0] == "" {
		return execAction{}, fmt.Errorf("exec.command: provide a program and argument list")
	}
	action := execAction{spec: spec}
	if spec.StdoutMatches != "" {
		var err error
		action.matches, err = regexp.Compile(spec.StdoutMatches)
		if err != nil {
			return execAction{}, fmt.Errorf("exec.stdoutMatches: %w", err)
		}
	}
	return action, nil
}

func (a execAction) run(ctx context.Context, env Env) Outcome {
	stdin, closeInput, err := a.input(env.ManifestDir)
	if err != nil {
		return Outcome{Status: Error, Message: "read stdinFile: " + err.Error()}
	}
	if closeInput != nil {
		defer closeInput()
	}
	var stdout, stderr []byte
	var exitCode int
	if a.spec.Service != "" {
		if env.Target == nil {
			return Outcome{Status: Error, Message: "exec target is unavailable"}
		}
		command := append([]string(nil), a.spec.Command...)
		if len(a.spec.Env) > 0 {
			command = append(append([]string{"env"}, envPairs(a.spec.Env)...), command...)
		}
		result, runErr := env.Target.Exec(ctx, a.spec.Service, command, stdin)
		stdout, stderr, exitCode, err = result.Stdout, result.Stderr, result.ExitCode, runErr
		var failure *target.Failure
		if errors.As(err, &failure) && failure.Kind == target.ApplicationFailure && exitCode != 0 {
			err = nil // A completed command's exit code is checked below.
		}
	} else {
		if env.Host == nil {
			return Outcome{Status: Error, Message: "host command runner is unavailable"}
		}
		command := execx.Cmd{
			Program: a.spec.Command[0], Args: a.spec.Command[1:],
			Dir: env.ManifestDir, Env: envPairs(a.spec.Env), Stdin: stdin,
		}
		result, runErr := env.Host.Run(ctx, command)
		stdout, stderr, exitCode, err = result.Stdout, result.Stderr, result.ExitCode, runErr
	}
	excerpt := string(stdout)
	if excerpt == "" {
		excerpt = string(stderr)
	}
	if err != nil {
		return Outcome{Status: Error, Message: "exec could not run: " + err.Error(), Excerpt: excerpt}
	}
	if exitCode != a.spec.ExitCode {
		return Outcome{Status: Failed, Message: fmt.Sprintf("exitCode: expected %d, got %d", a.spec.ExitCode, exitCode), Excerpt: excerpt}
	}
	output := string(stdout)
	if a.spec.StdoutContains != "" && !strings.Contains(output, a.spec.StdoutContains) {
		return Outcome{Status: Failed, Message: fmt.Sprintf("stdoutContains: expected %q in %q", boundedExcerpt(a.spec.StdoutContains), boundedExcerpt(output)), Excerpt: excerpt}
	}
	if a.spec.StdoutEquals != "" && strings.TrimSpace(output) != strings.TrimSpace(a.spec.StdoutEquals) {
		return Outcome{Status: Failed, Message: fmt.Sprintf("stdoutEquals: expected %q, got %q", boundedExcerpt(strings.TrimSpace(a.spec.StdoutEquals)), boundedExcerpt(strings.TrimSpace(output))), Excerpt: excerpt}
	}
	if a.matches != nil && !a.matches.Match(stdout) {
		return Outcome{Status: Failed, Message: fmt.Sprintf("stdoutMatches: expected %q to match %q", boundedExcerpt(a.spec.StdoutMatches), boundedExcerpt(output)), Excerpt: excerpt}
	}
	return Outcome{Status: Passed, Excerpt: excerpt}
}

func (a execAction) input(dir string) (io.Reader, func(), error) {
	if a.spec.StdinFile == "" {
		return nil, nil, nil
	}
	path := a.spec.StdinFile
	if !filepath.IsAbs(path) {
		path = filepath.Join(dir, path)
	}
	file, err := os.Open(path) //nolint:gosec // The caller-selected stdinFile is validated and resolved from the manifest.
	if err != nil {
		return nil, nil, err
	}
	return file, func() { _ = file.Close() }, nil
}

func envPairs(values map[string]string) []string {
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	sort.Strings(names)
	pairs := make([]string, 0, len(names))
	for _, name := range names {
		pairs = append(pairs, name+"="+values[name])
	}
	return pairs
}
