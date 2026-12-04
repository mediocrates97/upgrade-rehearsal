// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

type validationExit int

func (e validationExit) Error() string { return "manifest validation failed" }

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
			return validationExit(code)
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
