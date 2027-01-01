// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package compose controls one isolated Docker Compose upgrade path.
package compose

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

// Config identifies the default Compose settings and their version overrides.
type Config struct {
	ManifestDir    string
	File           string
	VersionEnv     string
	Env            map[string]string
	Versions       map[string]VersionConfig
	VariantFiles   []string
	VariantEnv     map[string]string
	PathID         string
	InstallTimeout time.Duration
	UpgradeTimeout time.Duration
	Clone          *CloneConfig
}

// VersionConfig replaces the Compose file and merges environment for one version.
type VersionConfig struct {
	File string
	Env  map[string]string
}

// Compose runs Docker Compose commands for one isolated upgrade path.
type Compose struct {
	runner      execx.Runner
	config      Config
	project     string
	lastVersion string
	stoppedAt   time.Time
	started     []string
	clone       *cloneState
}

// New creates a target with a unique project name derived from the path ID.
func New(runner execx.Runner, config Config) (*Compose, error) {
	var random [6]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, fmt.Errorf("create compose project name: %w", err)
	}
	project := "rehearse-" + slug(config.PathID) + "-" + hex.EncodeToString(random[:])
	return newWithProject(runner, config, project)
}

func newWithProject(runner execx.Runner, config Config, project string) (*Compose, error) {
	if runner == nil || config.ManifestDir == "" || config.File == "" || config.VersionEnv == "" || config.PathID == "" {
		return nil, fmt.Errorf("compose config: provide a runner, manifest directory, file, versionEnv, and path ID")
	}
	dir, err := filepath.Abs(config.ManifestDir)
	if err != nil {
		return nil, fmt.Errorf("resolve manifest directory: %w", err)
	}
	config.ManifestDir = dir
	if !filepath.IsAbs(config.File) {
		config.File = filepath.Join(dir, config.File)
	}
	if config.InstallTimeout <= 0 {
		config.InstallTimeout = 5 * time.Minute
	}
	if config.UpgradeTimeout <= 0 {
		config.UpgradeTimeout = 10 * time.Minute
	}
	return &Compose{runner: runner, config: config, project: project}, nil
}

func slug(value string) string {
	var out strings.Builder
	for _, char := range strings.ToLower(value) {
		if out.Len() >= 24 {
			break
		}
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') {
			out.WriteRune(char)
		} else if out.Len() > 0 && !strings.HasSuffix(out.String(), "-") {
			out.WriteByte('-')
		}
	}
	name := strings.Trim(out.String(), "-")
	if name == "" {
		return "path"
	}
	return name
}

// ProjectName returns the unique Compose project for cleanup and diagnostics.
func (c *Compose) ProjectName() string { return c.project }

// Install pulls the version's image, then starts and waits for services.
func (c *Compose) Install(ctx context.Context, version string) error {
	c.stoppedAt = time.Time{}
	if c.config.Clone != nil {
		ctx, cancel := context.WithTimeout(ctx, c.config.InstallTimeout)
		defer cancel()
		if err := c.prepareClone(ctx, version); err != nil {
			return &target.Failure{Kind: target.EnvironmentFailure, Operation: "prepare clone", Err: err}
		}
		return c.deploy(ctx, version, c.config.InstallTimeout, "install")
	}
	return c.deploy(ctx, version, c.config.InstallTimeout, "install")
}

// DowntimeStarted returns when the previous Compose deployment stopped for
// the latest upgrade, or zero if the stop has not completed.
func (c *Compose) DowntimeStarted() time.Time { return c.stoppedAt }

// Upgrade pulls the new image, then recreates changed services with volumes intact.
func (c *Compose) Upgrade(ctx context.Context, version string) error {
	c.stoppedAt = time.Time{}
	return c.deploy(ctx, version, c.config.UpgradeTimeout, "upgrade")
}

func (c *Compose) deploy(ctx context.Context, version string, timeout time.Duration, operation string) error {
	if c.config.Clone != nil && (c.clone == nil || c.clone.files[version] == "") {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: operation, Err: fmt.Errorf("clone version %q has no frozen configuration", version)}
	}
	previous := c.lastVersion
	c.lastVersion = version
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if _, err := c.run(ctx, "pull", "--policy", "missing"); err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: operation + " image pull", Err: fmt.Errorf("version %q: %w", version, err)}
	}
	if previous != "" {
		if _, err := c.runVersion(ctx, previous, "stop"); err != nil {
			return &target.Failure{Kind: target.EnvironmentFailure, Operation: operation + " stop", Err: err}
		}
		c.stoppedAt = time.Now()
	}
	if previous != "" && (c.file(previous) != c.file(version) || !maps.Equal(c.config.Versions[previous].Env, c.config.Versions[version].Env)) {
		if err := c.removeRetiredServices(ctx, previous, version); err != nil {
			return &target.Failure{Kind: target.EnvironmentFailure, Operation: operation + " remove retired services", Err: err}
		}
	}
	// Up can create resources even when it returns an error or is canceled.
	if !slices.Contains(c.started, version) {
		c.started = append(c.started, version)
	}
	result, err := c.run(ctx, "up", "-d", "--wait", "--remove-orphans")
	if err != nil {
		kind := target.ApplicationFailure
		if isEnvironmentError(err, result) {
			kind = target.EnvironmentFailure
		}
		return &target.Failure{Kind: kind, Operation: operation, Err: err}
	}
	return nil
}

func (c *Compose) removeRetiredServices(ctx context.Context, previous, next string) error {
	oldServices, err := c.runVersion(ctx, previous, "config", "--services")
	if err != nil {
		return err
	}
	newServices, err := c.runVersion(ctx, next, "config", "--services")
	if err != nil {
		return err
	}
	retained := strings.Fields(string(newServices.Stdout))
	var retired []string
	for _, service := range strings.Fields(string(oldServices.Stdout)) {
		if !slices.Contains(retained, service) {
			retired = append(retired, service)
		}
	}
	if len(retired) == 0 {
		return nil
	}
	args := append([]string{"rm", "--stop", "--force", "--volumes", "--"}, retired...)
	_, err = c.runVersion(ctx, previous, args...)
	return err
}

// Logs writes captured Compose logs to w.
func (c *Compose) Logs(ctx context.Context, w io.Writer) error {
	result, err := c.run(ctx, "logs", "--no-color", "--timestamps")
	if err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "logs", Err: err}
	}
	if _, err := w.Write(result.Stdout); err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "write logs", Err: err}
	}
	if _, err := w.Write(result.Stderr); err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "write logs", Err: err}
	}
	return nil
}

// Snapshot captures Compose service status for a failure bundle.
func (c *Compose) Snapshot(ctx context.Context) ([]byte, error) {
	result, err := c.run(ctx, "ps", "--all")
	if err != nil {
		return nil, fmt.Errorf("capture compose status: %w", err)
	}
	return result.Stdout, nil
}

// Teardown removes the project's containers, networks, and volumes. Repeated
// calls are safe, including after a failed Install.
func (c *Compose) Teardown(ctx context.Context) error {
	var problems []error
	for _, version := range slices.Backward(c.started) {
		if _, err := c.runVersion(ctx, version, "down", "--volumes", "--remove-orphans"); err != nil {
			problems = append(problems, fmt.Errorf("version %q: %w", version, err))
		}
	}
	if c.clone != nil {
		problems = append(problems, c.clone.storage.Cleanup(ctx))
		if errors.Join(problems...) == nil {
			c.started = nil
			problems = append(problems, c.clone.removeFiles())
		}
	}
	if err := errors.Join(problems...); err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "teardown", Err: err}
	}
	return nil
}

func (c *Compose) run(ctx context.Context, action ...string) (execx.Result, error) {
	return c.runVersion(ctx, c.lastVersion, action...)
}

func (c *Compose) runVersion(ctx context.Context, version string, action ...string) (execx.Result, error) {
	args := []string{"compose", "-p", c.project, "-f", c.file(version)}
	if c.clone == nil || c.clone.files[version] == "" {
		for _, file := range c.config.VariantFiles {
			args = append(args, "-f", file)
		}
	}
	args = append(args, "--project-directory", c.config.ManifestDir)
	args = append(args, action...)
	command := execx.Cmd{Program: "docker", Args: args, Dir: c.config.ManifestDir, Env: c.environment(version)}
	result, err := c.runner.Run(ctx, command)
	if err != nil {
		return result, fmt.Errorf("docker compose %s: %w", action[0], err)
	}
	if result.ExitCode != 0 {
		message := strings.TrimSpace(string(result.Stderr))
		if len(message) > 512 {
			message = message[:512]
		}
		return result, fmt.Errorf("docker compose %s exited %d: %s", action[0], result.ExitCode, message)
	}
	return result, nil
}

func (c *Compose) file(version string) string {
	if c.clone != nil && c.clone.files[version] != "" {
		return c.clone.files[version]
	}
	file := c.config.Versions[version].File
	if file == "" {
		return c.config.File
	}
	if filepath.IsAbs(file) {
		return file
	}
	return filepath.Join(c.config.ManifestDir, file)
}

func (c *Compose) environment(version string) []string {
	values := make(map[string]string, len(c.config.Env)+len(c.config.Versions[version].Env)+len(c.config.VariantEnv)+1)
	maps.Copy(values, c.config.Env)
	maps.Copy(values, c.config.Versions[version].Env)
	maps.Copy(values, c.config.VariantEnv)
	if version != "" {
		values[c.config.VersionEnv] = version
	}
	var env []string
	for _, name := range slices.Sorted(maps.Keys(values)) {
		env = append(env, name+"="+values[name])
	}
	return env
}

func isEnvironmentError(err error, result execx.Result) bool {
	if result.ExitCode <= 0 {
		return true
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "docker daemon") || strings.Contains(message, "error during connect") || strings.Contains(message, "permission denied while trying to connect")
}

var _ target.Target = (*Compose)(nil)
