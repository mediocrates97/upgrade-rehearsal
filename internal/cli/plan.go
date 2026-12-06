// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
)

func newPlanCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "plan", Short: "Show upgrade paths", Args: cobra.NoArgs}
	cmd.Flags().StringP("file", "f", "rehearsal.yaml", "manifest file")
	cmd.Flags().StringP("output", "o", "text", "output format: text or json")
	addCandidateFlags(cmd)
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		path, err := cmd.Flags().GetString("file")
		if err != nil {
			return err
		}
		format, err := cmd.Flags().GetString("output")
		if err != nil {
			return err
		}
		if format != "text" && format != "json" {
			return fmt.Errorf("output format %q: choose text or json", format)
		}
		code := planFileCandidate(cmd.Context(), path, format, candidateFlags(cmd), cmd.OutOrStdout(), cmd.ErrOrStderr())
		if code != 0 {
			return commandExit(code)
		}
		return nil
	}
	return cmd
}

func planFile(ctx context.Context, path, format string, stdout, stderr io.Writer) int {
	return planFileCandidate(ctx, path, format, candidateOptions{}, stdout, stderr)
}

func planFileCandidate(ctx context.Context, path, format string, candidate candidateOptions, stdout, stderr io.Writer) int {
	m, code := validatedManifestCandidate(ctx, path, candidate, stderr)
	if code != 0 {
		return code
	}
	paths, err := plan.Expand(m)
	if err != nil {
		if _, writeErr := fmt.Fprintln(stderr, err); writeErr != nil {
			return 3
		}
		return 2
	}
	if format == "json" {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(paths); err != nil {
			return 3
		}
		return 0
	}
	writer := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(writer, "ID\tFROM\tTO\tHOPS"); err != nil {
		return 3
	}
	for _, path := range paths {
		if _, err := fmt.Fprintf(writer, "%s\t%s\t%s\t%s\n", path.ID, path.From, path.To, strings.Join(path.Hops, " -> ")); err != nil {
			return 3
		}
	}
	if err := writer.Flush(); err != nil {
		return 3
	}
	return 0
}
