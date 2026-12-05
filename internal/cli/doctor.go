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
	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

func newDoctorCommand(runner execx.Runner) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check target prerequisites",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			file, _ := cmd.Flags().GetString("file")
			kubeContext, _ := cmd.Flags().GetString("kube-context")
			if file != "" {
				m, err := manifest.Load(file)
				if err != nil {
					return fmt.Errorf("doctor manifest: %w", err)
				}
				if m.Target.Type == "helm" {
					if kubeContext == "" && m.Target.Helm != nil {
						kubeContext = m.Target.Helm.KubeContext
					}
					if code := doctorHelm(cmd.Context(), runner, kubeContext, cmd.OutOrStdout()); code != 0 {
						return commandExit(code)
					}
					return nil
				}
			}
			if code := doctor(cmd.Context(), runner, cmd.OutOrStdout()); code != 0 {
				return commandExit(code)
			}
			return nil
		},
	}
	cmd.Flags().StringP("file", "f", "", "manifest file to select target checks")
	cmd.Flags().String("kube-context", "", "explicit Kubernetes context for Helm checks")
	return cmd
}

func doctorHelm(ctx context.Context, runner execx.Runner, kubeContext string, output io.Writer) int {
	if kubeContext == "" {
		_, _ = fmt.Fprintln(output, "FAIL context: unavailable; name target.helm.kubeContext or pass --kube-context")
		return 3
	}
	checks := []struct {
		name    string
		program string
		args    []string
		advice  string
	}{
		{"helm", "helm", []string{"version", "--short", "--kube-context", kubeContext, "--namespace", "default"}, "install Helm and add it to PATH"},
		{"kubectl", "kubectl", []string{"--context", kubeContext, "--namespace", "default", "version", "--client"}, "install kubectl and add it to PATH"},
		{"context", "kubectl", []string{"--context", kubeContext, "--namespace", "default", "get", "namespace", "default", "-o", "name"}, "check the named context and start its cluster"},
	}
	failed := false
	for _, check := range checks {
		result, err := runner.Run(ctx, execx.Cmd{Program: check.program, Args: check.args})
		if err != nil || result.ExitCode != 0 {
			failed = true
			_, _ = fmt.Fprintf(output, "FAIL %s: unavailable; %s\n", check.name, check.advice)
			continue
		}
		version := strings.TrimSpace(string(result.Stdout))
		if version == "" {
			version = "available"
		}
		version = strings.Join(strings.Fields(version), " ")
		_, _ = fmt.Fprintf(output, "PASS %s: %s\n", check.name, version)
	}
	if failed {
		return 3
	}
	return 0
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
