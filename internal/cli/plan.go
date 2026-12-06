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
	cmd.Flags().StringArray("variant", nil, "show only this variant; repeat to select more")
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
		variants, _ := cmd.Flags().GetStringArray("variant")
		code := planFileCandidateVariants(cmd.Context(), path, format, candidateFlags(cmd), variants, cmd.OutOrStdout(), cmd.ErrOrStderr())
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
	return planFileCandidateVariants(ctx, path, format, candidate, nil, stdout, stderr)
}

func planFileCandidateVariants(ctx context.Context, path, format string, candidate candidateOptions, variants []string, stdout, stderr io.Writer) int {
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
	paths, err = filterVariants(paths, variants)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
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
	withHistory := len(m.Paths.History) > 0
	if len(m.Variants) > 0 {
		header := "ID\tVARIANT\tFROM\tTO\tHOPS"
		if withHistory {
			header += "\tHISTORY"
		}
		if _, err := fmt.Fprintln(writer, header); err != nil {
			return 3
		}
	} else if _, err := fmt.Fprintln(writer, func() string {
		if withHistory {
			return "ID\tFROM\tTO\tHOPS\tHISTORY"
		}
		return "ID\tFROM\tTO\tHOPS"
	}()); err != nil {
		return 3
	}
	for _, path := range paths {
		line := fmt.Sprintf("%s\t%s\t%s\t%s\n", path.ID, path.From, path.To, strings.Join(path.Hops, " -> "))
		if len(m.Variants) > 0 {
			line = fmt.Sprintf("%s\t%s\t%s\t%s\t%s\n", path.ID, path.Variant, path.From, path.To, strings.Join(path.Hops, " -> "))
		}
		if withHistory {
			line = strings.TrimSuffix(line, "\n") + "\t" + strings.Join(path.History, " -> ") + "\n"
		}
		if _, err := io.WriteString(writer, line); err != nil {
			return 3
		}
	}
	if err := writer.Flush(); err != nil {
		return 3
	}
	return 0
}
