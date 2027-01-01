// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/mediocrates97/upgrade-rehearsal/internal/buildinfo"
	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/report"
	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
	"github.com/mediocrates97/upgrade-rehearsal/internal/step"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target/compose"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target/helm"
)

type runOptions struct {
	out           string
	paths         []string
	failFast      bool
	keepOnFailure bool
	formats       string
	kubeContext   string
	candidate     candidateOptions
	variants      []string
	cloneSource   string
}

type targetMaker func(*manifest.Manifest, plan.Path, string) (target.Target, error)

type runResult = report.Result

func newRunCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "run", Short: "Run upgrade rehearsal paths", Args: cobra.NoArgs}
	cmd.Flags().StringP("file", "f", "rehearsal.yaml", "manifest file")
	cmd.Flags().String("out", "./rehearsal-out", "result directory")
	cmd.Flags().StringArray("path", nil, "run only this path ID; repeat to select more")
	cmd.Flags().StringArray("variant", nil, "run only this variant; repeat to select more")
	cmd.Flags().Bool("fail-fast", false, "skip remaining paths after a failure")
	cmd.Flags().Bool("keep-on-failure", false, "keep a failed target for inspection")
	cmd.Flags().String("format", "json,html", "comma-separated reports: json,junit,html,markdown")
	cmd.Flags().String("kube-context", "", "explicit Kubernetes context for a Helm target")
	cmd.Flags().String("clone-from", "", "copy named volumes from a running Compose project")
	addCandidateFlags(cmd)
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		file, _ := cmd.Flags().GetString("file")
		out, _ := cmd.Flags().GetString("out")
		paths, _ := cmd.Flags().GetStringArray("path")
		variants, _ := cmd.Flags().GetStringArray("variant")
		failFast, _ := cmd.Flags().GetBool("fail-fast")
		keep, _ := cmd.Flags().GetBool("keep-on-failure")
		formats, _ := cmd.Flags().GetString("format")
		kubeContext, _ := cmd.Flags().GetString("kube-context")
		cloneSource, _ := cmd.Flags().GetString("clone-from")
		if cmd.Flags().Changed("clone-from") && strings.TrimSpace(cloneSource) == "" {
			return fmt.Errorf("clone-from: name a running Docker Compose project")
		}
		maker := func(m *manifest.Manifest, path plan.Path, dir string) (target.Target, error) {
			return selectedTarget(m, path, dir, cloneSource)
		}
		code := runFile(cmd.Context(), file, runOptions{out: out, paths: paths, variants: variants, failFast: failFast, keepOnFailure: keep, formats: formats, kubeContext: kubeContext, candidate: candidateFlags(cmd), cloneSource: cloneSource}, cmd.OutOrStdout(), cmd.ErrOrStderr(), maker)
		if code != 0 {
			return commandExit(code)
		}
		return nil
	}
	return cmd
}

func selectedTarget(m *manifest.Manifest, path plan.Path, dir, cloneSource string) (target.Target, error) {
	if m.Target.Type == "helm" {
		config := m.Target.Helm
		return helm.New(execx.Real{}, helm.Config{ManifestDir: dir, KubeContext: config.KubeContext, Release: config.Release, Chart: config.Chart, Repo: config.Repo, VersionMode: config.VersionMode, ImageTagValue: config.ImageTagValue, Values: config.Values, Set: config.Set, PathID: path.ID, InstallTimeout: runnerTimeout(m.Timeouts.Install), UpgradeTimeout: runnerTimeout(m.Timeouts.Upgrade)})
	}
	var clone *compose.CloneConfig
	if cloneSource != "" {
		clone = &compose.CloneConfig{Source: cloneSource, Versions: append([]string{path.From}, path.Hops...)}
	}
	return composeTarget(m, path, dir, clone)
}

func composeTarget(m *manifest.Manifest, path plan.Path, dir string, clone *compose.CloneConfig) (target.Target, error) {
	if m.Target.Compose == nil {
		return nil, fmt.Errorf("target.compose: provide a Compose target")
	}
	versions := make(map[string]compose.VersionConfig)
	for _, version := range m.Versions {
		if version.Compose == nil && len(version.Env) == 0 {
			continue
		}
		config := compose.VersionConfig{Env: version.Env}
		if version.Compose != nil {
			config.File = version.Compose.File
		}
		versions[version.Name] = config
	}
	config := m.Target.Compose
	var variantFiles []string
	var variantEnv map[string]string
	for _, variant := range m.Variants {
		if variant.Name == path.Variant {
			if variant.Compose != nil {
				variantFiles = variant.Compose.Files
			}
			variantEnv = variant.Env
			break
		}
	}
	return compose.New(execx.Real{}, compose.Config{
		ManifestDir: dir, File: config.File, VersionEnv: config.VersionEnv, Env: config.Env, Versions: versions, VariantFiles: variantFiles, VariantEnv: variantEnv,
		PathID: path.ID, InstallTimeout: runnerTimeout(m.Timeouts.Install), UpgradeTimeout: runnerTimeout(m.Timeouts.Upgrade),
		Clone: clone,
	})
}

func runnerTimeout(value *manifest.Duration) time.Duration {
	if value == nil {
		return 0
	}
	return time.Duration(*value)
}

func runFile(ctx context.Context, file string, opts runOptions, stdout, stderr io.Writer, maker targetMaker) int {
	formats, err := runFormats(opts.formats)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	m, code := validatedManifestCandidate(ctx, file, opts.candidate, stderr)
	if code != 0 {
		return code
	}
	if opts.cloneSource != "" && m.Target.Type != "compose" {
		_, _ = fmt.Fprintln(stderr, "clone-from: requires a Compose target")
		return 2
	}
	if m.Target.Type == "helm" {
		if opts.kubeContext != "" {
			m.Target.Helm.KubeContext = opts.kubeContext
		}
		if m.Target.Helm.KubeContext == "" {
			_, _ = fmt.Fprintln(stderr, "target.helm.kubeContext: name a context in the manifest or pass --kube-context")
			return 2
		}
	}
	paths, err := plan.Expand(m)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	paths, err = filterVariants(paths, opts.variants)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	selected := make(map[string]bool, len(opts.paths))
	available := make(map[string]bool, len(paths))
	for _, path := range paths {
		available[path.ID] = true
	}
	for _, id := range opts.paths {
		if !available[id] {
			_, _ = fmt.Fprintf(stderr, "path: unknown ID %q; use rehearse plan to list paths\n", id)
			return 2
		}
		selected[id] = true
	}
	if opts.cloneSource != "" {
		if err := validateCloneRun(m, paths, selected, opts.keepOnFailure); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 2
		}
	}
	if opts.out == "" {
		_, _ = fmt.Fprintln(stderr, "out: provide a result directory")
		return 2
	}
	if err := os.MkdirAll(opts.out, 0o700); err != nil {
		_, _ = fmt.Fprintf(stderr, "create output directory: %v\n", err)
		return 3
	}
	dir, err := filepath.Abs(filepath.Dir(file))
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "resolve manifest directory: %v\n", err)
		return 3
	}
	manifestBytes, err := os.ReadFile(file) //nolint:gosec // The validated caller-selected manifest is hashed for provenance.
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "hash manifest: %v\n", err)
		return 3
	}
	hash := sha256.Sum256(manifestBytes)
	started := time.Now().UTC()
	pathResults := make([]runner.PathResult, 0, len(paths))
	redactor := runner.NewRedactor(m, os.Environ())
	stop := false
	for _, path := range paths {
		if len(selected) > 0 && !selected[path.ID] {
			continue
		}
		if stop || ctx.Err() != nil {
			pathResults = append(pathResults, runner.PathResult{ID: path.ID, From: redactor.Clean(path.From), To: redactor.Clean(path.To), Status: runner.Skipped})
			continue
		}
		result := runner.Run(ctx, path, runner.Config{Manifest: m, Factory: func(path plan.Path) (target.Target, error) { return maker(m, path, dir) }, Env: step.Env{ManifestDir: dir, Host: execx.Real{}}, OutDir: opts.out, Redactor: redactor, KeepOnFailure: opts.keepOnFailure, OnPhase: func(phase runner.PhaseResult) {
			_, _ = fmt.Fprintf(stderr, "%s %s %s %s\n", path.ID, phase.Name, phase.Version, phase.Status)
		}})
		pathResults = append(pathResults, result)
		if (opts.failFast && result.Status != runner.Passed) || ctx.Err() != nil {
			stop = true
		}
	}
	results := report.New(m, paths, pathResults, buildinfo.Current().Version, hex.EncodeToString(hash[:]), started, time.Now().UTC(), redactor)
	if err := writeRunResult(opts.out, results); err != nil {
		_, _ = fmt.Fprintf(stderr, "write result.json: %v\n", err)
		return 3
	}
	if err := writeRunFormats(opts.out, results, formats); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 3
	}
	if err := printRunSummary(stdout, pathResults); err != nil {
		return 3
	}
	return exitForPaths(pathResults, ctx.Err())
}

func filterVariants(paths []plan.Path, names []string) ([]plan.Path, error) {
	if len(names) == 0 {
		return paths, nil
	}
	available := make(map[string]bool)
	for _, path := range paths {
		available[path.Variant] = true
	}
	selected := make(map[string]bool)
	for _, name := range names {
		if !available[name] || name == "" {
			return nil, fmt.Errorf("variant %q: unknown variant; use rehearse plan to list variants", name)
		}
		selected[name] = true
	}
	filtered := make([]plan.Path, 0, len(paths))
	for _, path := range paths {
		if selected[path.Variant] {
			filtered = append(filtered, path)
		}
	}
	return filtered, nil
}

func writeRunResult(out string, result runResult) error {
	data, err := report.JSON(result)
	if err != nil {
		return fmt.Errorf("encode result: %w", err)
	}
	if err := os.WriteFile(filepath.Join(out, "result.json"), data, 0o600); err != nil { //nolint:gosec // The output directory is explicitly selected by the caller.
		return fmt.Errorf("write result.json: %w", err)
	}
	return nil
}

func printRunSummary(out io.Writer, paths []runner.PathResult) error {
	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(writer, "ID\tFROM\tTO\tSTATUS\tFAILURE"); err != nil {
		return err
	}
	for _, path := range paths {
		failure := strings.TrimSpace(path.FailurePhase + " " + path.FailureStep)
		if _, err := fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n", path.ID, path.From, path.To, path.Status, failure); err != nil {
			return err
		}
	}
	return writer.Flush()
}

func exitForPaths(paths []runner.PathResult, interrupted error) int {
	failed, errors := false, interrupted != nil
	for _, path := range paths {
		failed = failed || path.Status == runner.Failed
		errors = errors || path.Status == runner.Error
	}
	if failed {
		return 1
	}
	if errors {
		return 3
	}
	return 0
}
