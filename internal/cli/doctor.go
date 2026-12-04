// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
)

func newDoctorCommand(runner execx.Runner) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check Docker Compose prerequisites",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if code := doctor(cmd.Context(), runner, cmd.OutOrStdout()); code != 0 {
				return commandExit(code)
			}
			return nil
		},
	}
}

func doctor(ctx context.Context, runner execx.Runner, output io.Writer) int {
	checks := []struct {
		name   string
		args   []string
		advice string
	}{
		{name: "docker", args: []string{"--version"}, advice: "install Docker Desktop or Docker Engine and add docker to PATH"},
		{name: "compose", args: []string{"compose", "version"}, advice: "install the Docker Compose plugin"},
		{name: "daemon", args: []string{"info", "--format", "{{.ServerVersion}}"}, advice: "start Docker Desktop or the Docker daemon and check access"},
	}
	failed := false
	for _, check := range checks {
		result, err := runner.Run(ctx, execx.Cmd{Program: "docker", Args: check.args})
		if err != nil || result.ExitCode != 0 {
			failed = true
			if _, writeErr := fmt.Fprintf(output, "FAIL %s: unavailable; %s\n", check.name, check.advice); writeErr != nil {
				return 3
			}
			continue
		}
		version := strings.TrimSpace(string(result.Stdout))
		if version == "" {
			version = "available"
		}
		if _, err := fmt.Fprintf(output, "PASS %s: %s\n", check.name, version); err != nil {
			return 3
		}
	}
	if failed {
		return 3
	}
	return 0
}
