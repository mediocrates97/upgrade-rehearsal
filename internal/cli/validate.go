// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

type commandExit int

func (e commandExit) Error() string { return "command failed" }

func newValidateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "validate",
		Short: "Check a rehearsal manifest",
		Args:  cobra.NoArgs,
	}
	cmd.Flags().StringP("file", "f", "rehearsal.yaml", "manifest file")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		path, err := cmd.Flags().GetString("file")
		if err != nil {
			return err
		}
		code := validateFile(cmd.Context(), path, cmd.ErrOrStderr())
		if code != 0 {
			return commandExit(code)
		}
		return nil
	}
	return cmd
}

func validateFile(ctx context.Context, path string, stderr io.Writer) int {
	_, code := validatedManifest(ctx, path, stderr)
	return code
}

func validatedManifest(ctx context.Context, path string, stderr io.Writer) (*manifest.Manifest, int) {
	return validatedManifestCandidate(ctx, path, candidateOptions{}, stderr)
}

type candidateOptions struct {
	version     string
	composeFile string
	env         []string
}

func validatedManifestCandidate(ctx context.Context, path string, candidate candidateOptions, stderr io.Writer) (*manifest.Manifest, int) {
	if err := ctx.Err(); err != nil {
		if _, writeErr := fmt.Fprintf(stderr, "manifest: %s\n", err); writeErr != nil {
			return nil, 3
		}
		return nil, 2
	}
	m, err := manifest.Load(path)
	if err != nil {
		message := strings.ReplaceAll(err.Error(), "\n", "; ")
		if _, writeErr := fmt.Fprintf(stderr, "manifest: %s\n", message); writeErr != nil {
			return nil, 3
		}
		return nil, 2
	}
	if err := appendCandidate(m, path, candidate); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return nil, 2
	}
	problems := m.Validate()
	for _, problem := range problems {
		if _, err := fmt.Fprintln(stderr, problem.Error()); err != nil {
			return nil, 3
		}
	}
	if len(problems) > 0 {
		return nil, 2
	}
	return m, 0
}

func appendCandidate(m *manifest.Manifest, path string, opts candidateOptions) error {
	if opts.version == "" {
		if opts.composeFile != "" || len(opts.env) != 0 {
			return fmt.Errorf("candidate: pass --candidate with candidate overrides")
		}
		return nil
	}
	if strings.TrimSpace(opts.version) != opts.version || opts.version == "" {
		return fmt.Errorf("candidate: provide a non-empty version without surrounding whitespace")
	}
	for _, version := range m.Versions {
		if version.Name == opts.version {
			return fmt.Errorf("candidate: version %q is already listed", opts.version)
		}
	}
	if len(m.Versions) == 0 {
		return fmt.Errorf("candidate: list at least one base version")
	}
	if m.Target.Type != "compose" && (opts.composeFile != "" || len(opts.env) != 0) {
		return fmt.Errorf("candidate: Compose overrides require a Compose target")
	}
	last := m.Versions[len(m.Versions)-1]
	next := manifest.Version{Name: opts.version}
	if last.Compose != nil {
		inherited := *last.Compose
		next.Compose = &inherited
	}
	if len(last.Env) != 0 {
		next.Env = make(map[string]string, len(last.Env))
		for key, value := range last.Env {
			next.Env[key] = value
		}
	}
	if opts.composeFile != "" {
		file := opts.composeFile
		if !filepath.IsAbs(file) {
			file = filepath.Join(filepath.Dir(path), file)
		}
		absolute, err := filepath.Abs(file)
		if err != nil {
			return fmt.Errorf("candidate-compose-file: resolve path: %w", err)
		}
		next.Compose = &manifest.VersionCompose{File: absolute}
	}
	for _, pair := range opts.env {
		key, value, ok := strings.Cut(pair, "=")
		if !ok || key == "" {
			return fmt.Errorf("candidate-env: use KEY=VALUE")
		}
		if next.Env == nil {
			next.Env = make(map[string]string)
		}
		next.Env[key] = value
	}
	m.Versions = append(m.Versions, next)
	m.Paths.To = opts.version
	return nil
}
