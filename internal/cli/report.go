// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/mediocrates97/upgrade-rehearsal/internal/report"
)

func newReportCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "report", Short: "Render a saved rehearsal result", Args: cobra.NoArgs}
	cmd.Flags().String("from", "result.json", "saved result.json")
	cmd.Flags().String("format", "html", "output format: html, junit or markdown")
	cmd.Flags().StringP("output", "o", "", "write to a file instead of standard output")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		from, _ := cmd.Flags().GetString("from")
		format, _ := cmd.Flags().GetString("format")
		output, _ := cmd.Flags().GetString("output")
		code := reportFile(cmd.Context(), from, format, output, cmd.OutOrStdout(), cmd.ErrOrStderr())
		if code != 0 {
			return commandExit(code)
		}
		return nil
	}
	return cmd
}

func reportFile(ctx context.Context, from, format, output string, stdout, stderr io.Writer) int {
	if format != "html" && format != "junit" && format != "markdown" {
		_, _ = fmt.Fprintf(stderr, "format %q: choose html, junit or markdown\n", format)
		return 2
	}
	if err := ctx.Err(); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 3
	}
	data, err := os.ReadFile(from) //nolint:gosec // The caller explicitly selects a saved result file.
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "read result: %v\n", err)
		return 3
	}
	result, err := report.Decode(data)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	rendered, err := renderReport(format, result)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	if output == "" {
		if _, err := stdout.Write(rendered); err != nil {
			return 3
		}
		return 0
	}
	if err := os.WriteFile(output, rendered, 0o600); err != nil { //nolint:gosec // The caller explicitly selects the report output file.
		_, _ = fmt.Fprintf(stderr, "write report: %v\n", err)
		return 3
	}
	return 0
}

func renderReport(format string, result report.Result) ([]byte, error) {
	switch format {
	case "json":
		return report.JSON(result)
	case "junit":
		return report.JUnit(result)
	case "html":
		return report.HTML(result)
	case "markdown":
		return report.Markdown(result)
	default:
		return nil, fmt.Errorf("format %q: choose json, junit, html or markdown", format)
	}
}

func runFormats(value string) ([]string, error) {
	if value == "" {
		value = "json,html"
	}
	seen := map[string]bool{}
	var formats []string
	for _, raw := range strings.Split(value, ",") {
		format := strings.TrimSpace(raw)
		if format != "json" && format != "junit" && format != "html" && format != "markdown" {
			return nil, fmt.Errorf("format %q: choose json, junit, html or markdown", format)
		}
		if seen[format] {
			return nil, fmt.Errorf("format %q: list each format once", format)
		}
		seen[format] = true
		formats = append(formats, format)
	}
	return formats, nil
}

func writeRunFormats(out string, result report.Result, formats []string) error {
	for _, format := range formats {
		if format == "json" {
			continue // result.json is always written as the source of truth.
		}
		data, err := renderReport(format, result)
		if err != nil {
			return fmt.Errorf("render %s report: %w", format, err)
		}
		name := map[string]string{"junit": "junit.xml", "html": "report.html", "markdown": "supported-paths.md"}[format]
		if err := os.WriteFile(filepath.Join(out, name), data, 0o600); err != nil { //nolint:gosec // The output directory is explicitly selected by the caller.
			return fmt.Errorf("write %s report: %w", format, err)
		}
	}
	return nil
}
