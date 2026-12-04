// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package cli wires commands to their input and output streams.
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/mediocrates97/upgrade-rehearsal/internal/buildinfo"
	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
)

// Run executes the CLI with explicit streams and returns a process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	return run(ctx, args, stdout, stderr, buildinfo.Current())
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, info buildinfo.Info) int {
	root := &cobra.Command{
		Use:           "rehearse",
		Short:         "Rehearse self-hosted software upgrades",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version and build information",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "version: %s\ncommit: %s\nbuild date: %s\ngo version: %s\n",
				info.Version, info.Commit, info.Date, info.GoVersion)
			return err
		},
	})
	root.AddCommand(newValidateCommand())
	root.AddCommand(newPlanCommand())
	root.AddCommand(newRunCommand())
	root.AddCommand(newReportCommand())
	root.AddCommand(newDoctorCommand(execx.Real{}))
	if err := root.ExecuteContext(ctx); err != nil {
		var result commandExit
		if errors.As(err, &result) {
			return int(result)
		}
		if _, writeErr := fmt.Fprintln(stderr, "error:", err); writeErr != nil {
			return 3
		}
		return 2
	}
	return 0
}
