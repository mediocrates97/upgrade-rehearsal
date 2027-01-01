// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

//go:build integration

package compose

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/step"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target/targettest"
)

func integrationConfig(t *testing.T, file string) Config {
	t.Helper()
	dir, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	return Config{ManifestDir: dir, File: file, VersionEnv: "APP_VERSION", PathID: t.Name(), InstallTimeout: 2 * time.Minute, UpgradeTimeout: 2 * time.Minute}
}

func requireDocker(t *testing.T, runner execx.Runner) {
	t.Helper()
	result, err := runner.Run(t.Context(), execx.Cmd{Program: "docker", Args: []string{"info", "--format", "{{.ServerVersion}}"}})
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("Docker daemon unavailable: result = %+v, err = %v", result, err)
	}
}

func TestCopyRunningComposeVolumes(t *testing.T) {
	runner := execx.Real{}
	requireDocker(t, runner)
	source, err := New(runner, integrationConfig(t, "compose.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	clone, err := New(runner, integrationConfig(t, "compose.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	storage := NewCloneStorage(runner, clone.ProjectName())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		for _, err := range []error{clone.Teardown(ctx), storage.Cleanup(ctx), source.Teardown(ctx)} {
			if err != nil {
				t.Error(err)
			}
		}
	})
	ctx := t.Context()
	if err := source.Install(ctx, "1"); err != nil {
		t.Fatal(err)
	}
	initial, err := source.Exec(ctx, "app", []string{"cat", "/data/versions"}, nil)
	if err != nil || initial.ExitCode != 0 || string(initial.Stdout) != "1\n" {
		t.Fatalf("initial source files = %q, exit = %d, error = %v", initial.Stdout, initial.ExitCode, err)
	}
	volumes, err := DiscoverCloneVolumes(ctx, runner, source.ProjectName())
	if err != nil {
		t.Fatal(err)
	}
	if err := storage.Copy(ctx, volumes); err != nil {
		t.Fatal(err)
	}
	if err := clone.Install(ctx, "2"); err != nil {
		t.Fatal(err)
	}
	copied, err := clone.Exec(ctx, "app", []string{"cat", "/data/versions"}, nil)
	if err != nil || copied.ExitCode != 0 || string(copied.Stdout) != "1\n2\n" {
		t.Fatalf("clone files = %q, exit = %d, error = %v", copied.Stdout, copied.ExitCode, err)
	}
	if err := clone.Teardown(ctx); err != nil {
		t.Fatal(err)
	}
	if err := storage.Cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	assertNoResources(t, runner, clone.ProjectName())
	original, err := source.Exec(ctx, "app", []string{"cat", "/data/versions"}, nil)
	if err != nil || original.ExitCode != 0 || string(original.Stdout) != "1\n" {
		t.Fatalf("source files = %q, exit = %d, error = %v", original.Stdout, original.ExitCode, err)
	}
}

func TestVolumeSurvivesUpgrade(t *testing.T) {
	runner := execx.Real{}
	requireDocker(t, runner)
	instance, err := New(runner, integrationConfig(t, "compose.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := instance.Teardown(ctx); err != nil {
			t.Errorf("cleanup teardown: %v", err)
		}
	})
	if err := instance.Install(t.Context(), "1"); err != nil {
		t.Fatal(err)
	}
	if err := instance.Upgrade(t.Context(), "2"); err != nil {
		t.Fatal(err)
	}
	var contents string
	deadline := time.Now().Add(10 * time.Second)
	for {
		result, err := instance.Exec(t.Context(), "app", []string{"cat", "/data/versions"}, nil)
		if err != nil {
			t.Fatal(err)
		}
		contents = string(result.Stdout)
		if contents == "1\n2\n" || time.Now().After(deadline) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if contents != "1\n2\n" {
		t.Errorf("volume contains %q, want versions 1 then 2", contents)
	}
	if err := instance.Teardown(t.Context()); err != nil {
		t.Fatal(err)
	}
	assertNoResources(t, runner, instance.ProjectName())
}

func TestTeardownAfterFailedInstall(t *testing.T) {
	runner := execx.Real{}
	requireDocker(t, runner)
	var instance *Compose
	targettest.CheckFailedInstallTeardown(t, func() target.Target {
		var err error
		instance, err = New(runner, integrationConfig(t, "compose-fail.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return instance
	}, "1")
	assertNoResources(t, runner, instance.ProjectName())
}

func TestUpgradeSwitchesComposeFilesWithoutLosingData(t *testing.T) {
	runner := execx.Real{}
	requireDocker(t, runner)
	config := integrationConfig(t, "release-v1.yaml")
	config.Env = map[string]string{"OLD_MESSAGE": "original"}
	config.Versions = map[string]VersionConfig{
		"2": {File: "release-v2.yaml", Env: map[string]string{"NEW_MESSAGE": "renamed"}},
	}
	instance, err := New(runner, config)
	if err != nil {
		t.Fatal(err)
	}
	var volume string
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := instance.Teardown(ctx); err != nil {
			t.Errorf("cleanup teardown: %v", err)
		}
		if volume != "" {
			// Clean up the exact disposable resource if this test finds a leak.
			_, _ = runner.Run(ctx, execx.Cmd{Program: "docker", Args: []string{"volume", "rm", volume}})
		}
	})
	ctx := t.Context()
	if err := instance.Install(ctx, "1"); err != nil {
		t.Fatal(err)
	}
	legacyContainer, err := instance.run(ctx, "ps", "-q", "legacy")
	if err != nil || len(legacyContainer.Stdout) == 0 {
		t.Fatalf("identify legacy container: %q, %v", legacyContainer.Stdout, err)
	}
	mount, err := runner.Run(ctx, execx.Cmd{Program: "docker", Args: []string{
		"inspect", "--format", `{{range .Mounts}}{{if eq .Destination "/scratch"}}{{.Name}}{{end}}{{end}}`,
		strings.TrimSpace(string(legacyContainer.Stdout)),
	}})
	volume = strings.TrimSpace(string(mount.Stdout))
	if err != nil || mount.ExitCode != 0 || volume == "" {
		t.Fatalf("identify legacy anonymous volume: %q, %v", mount.Stderr, err)
	}
	before, err := instance.Exec(ctx, "app", []string{"sh", "-c", `printf '%s:%s\n' "$OLD_VERSION" "$MESSAGE" | tee /data/seed`}, nil)
	if err != nil || string(before.Stdout) != "1:original\n" {
		t.Fatalf("seed = %q, %v", before.Stdout, err)
	}
	if err := instance.Upgrade(ctx, "2"); err != nil {
		t.Fatal(err)
	}
	after, err := instance.Exec(ctx, "app", []string{"sh", "-c", `cat /data/seed; printf '%s:%s\n' "$NEW_VERSION" "$MESSAGE"`}, nil)
	if err != nil || string(after.Stdout) != "1:original\n2:renamed\n" {
		t.Fatalf("after upgrade = %q, %v", after.Stdout, err)
	}
	if _, err := instance.Exec(ctx, "sidecar", []string{"true"}, nil); err != nil {
		t.Fatalf("new sidecar did not start: %v", err)
	}
	images, err := instance.Images(ctx)
	if err != nil || len(images) != 2 {
		t.Fatalf("runtime images = %+v, %v", images, err)
	}
	for _, image := range images {
		if image.Name != "busybox" || image.Tag != "1.36" || !strings.HasPrefix(image.ImageID, "sha256:") {
			t.Errorf("unexpected runtime image: %+v", image)
		}
	}
	legacy, err := runner.Run(ctx, execx.Cmd{Program: "docker", Args: []string{
		"ps", "-aq", "--filter", "label=com.docker.compose.project=" + instance.ProjectName(),
		"--filter", "label=com.docker.compose.service=legacy",
	}})
	if err != nil || legacy.ExitCode != 0 || len(legacy.Stdout) != 0 {
		t.Fatalf("legacy service remains: %q, %v", legacy.Stdout, err)
	}
	scratch, err := runner.Run(ctx, execx.Cmd{Program: "docker", Args: []string{"volume", "ls", "-q", "--filter", "name=^" + volume + "$"}})
	if err != nil || scratch.ExitCode != 0 || len(scratch.Stdout) != 0 {
		t.Fatalf("legacy anonymous volume remains: %q, %v", scratch.Stdout, err)
	}
	if err := instance.Teardown(ctx); err != nil {
		t.Fatal(err)
	}
	assertNoResources(t, runner, instance.ProjectName())
}

func TestReviewServiceExitsDuringSeed(t *testing.T) {
	runner := execx.Real{}
	requireDocker(t, runner)
	instance, err := New(runner, integrationConfig(t, "compose.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := instance.Teardown(ctx); err != nil {
			t.Errorf("cleanup teardown: %v", err)
		}
	})
	if err := instance.Install(t.Context(), "1"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	seedDone := make(chan error, 1)
	go func() {
		_, err := instance.Exec(ctx, "app", []string{"sh", "-c", "touch /tmp/seed-started; exec sleep 60"}, nil)
		seedDone <- err
	}()
	for {
		if _, err := instance.Exec(ctx, "app", []string{"test", "-f", "/tmp/seed-started"}, nil); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("seed command never started")
		case <-time.After(100 * time.Millisecond):
		}
	}
	if _, err := instance.run(ctx, "kill", "app"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-seedDone:
		if err == nil || ctx.Err() != nil {
			t.Fatalf("seed should fail on container exit before deadline, got %v", err)
		}
	case <-ctx.Done():
		t.Fatal("container exited but seed command did not return")
	}
	if err := instance.Teardown(ctx); err != nil {
		t.Fatal(err)
	}
	assertNoResources(t, runner, instance.ProjectName())
}

func assertNoResources(t *testing.T, runner execx.Runner, project string) {
	t.Helper()
	checks := []struct {
		kind string
		args []string
	}{
		{kind: "containers", args: []string{"ps", "-a", "--filter", "label=com.docker.compose.project=" + project, "--format", "{{.ID}}"}},
		{kind: "networks", args: []string{"network", "ls", "--filter", "label=com.docker.compose.project=" + project, "--format", "{{.ID}}"}},
		{kind: "volumes", args: []string{"volume", "ls", "--filter", "label=com.docker.compose.project=" + project, "--format", "{{.Name}}"}},
	}
	for _, check := range checks {
		result, err := runner.Run(t.Context(), execx.Cmd{Program: "docker", Args: check.args})
		if err != nil || result.ExitCode != 0 {
			t.Errorf("inspect %s for %s: %v (exit %d)", check.kind, project, err, result.ExitCode)
			continue
		}
		if strings.TrimSpace(string(result.Stdout)) != "" {
			t.Errorf("%s remain for %s: %s", check.kind, project, result.Stdout)
		}
	}
}

func TestComposeExecDistinguishesDockerFailuresFromCommandExit(t *testing.T) {
	runner := execx.Real{}
	requireDocker(t, runner)
	config := integrationConfig(t, "compose.yaml")
	instance, err := New(runner, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := instance.Teardown(ctx); err != nil {
			t.Errorf("cleanup teardown: %v", err)
		}
	})
	if err := instance.Install(t.Context(), "1"); err != nil {
		t.Fatal(err)
	}

	invalidFile := filepath.Join(t.TempDir(), "invalid.yaml")
	if err := os.WriteFile(invalidFile, []byte("services: ["), 0o600); err != nil {
		t.Fatal(err)
	}
	badConfig := config
	badConfig.File = invalidFile
	noDaemon := config
	noDaemon.Env = map[string]string{
		"DOCKER_CONTEXT": "",
		"DOCKER_HOST":    "unix://" + filepath.Join("/tmp", instance.ProjectName()+".sock"),
	}
	for _, tc := range []struct {
		name     string
		service  string
		command  []string
		config   *Config
		want     step.Status
		exitCode int
	}{
		{name: "real command exit", service: "app", command: []string{"sh", "-c", `printf '%s\n' 'service "app" is not running' >&2; exit 1`}, want: step.Passed},
		{name: "real exit 127", service: "app", command: []string{"sh", "-c", "exit 127"}, want: step.Passed, exitCode: 127},
		{name: "missing program", service: "app", command: []string{"/missing-program"}, want: step.Error, exitCode: 127},
		{name: "missing service", service: "missing", command: []string{"true"}, want: step.Error},
		{name: "invalid compose config", service: "app", command: []string{"true"}, config: &badConfig, want: step.Error},
		{name: "unavailable daemon", service: "app", command: []string{"true"}, config: &noDaemon, want: step.Error},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active := instance
			if tc.config != nil {
				var err error
				active, err = newWithProject(runner, *tc.config, instance.ProjectName())
				if err != nil {
					t.Fatal(err)
				}
				active.lastVersion = "1"
			}
			expected := tc.exitCode
			if expected == 0 {
				expected = 1
			}
			check, err := step.New(manifest.Step{Name: tc.name, Exec: &manifest.Exec{
				Service: tc.service, Command: tc.command, ExitCode: expected,
			}})
			if err != nil {
				t.Fatal(err)
			}
			got := check.Run(t.Context(), step.Env{Target: active})
			if got.Status != tc.want {
				t.Fatalf("status %s, want %s (outcome: %+v)", got.Status, tc.want, got)
			}
		})
	}

	t.Run("stdin and truncated stdout", func(t *testing.T) {
		input := strings.Repeat("x", execx.MaxOutputBytes+1)
		got, err := instance.Exec(t.Context(), "app", []string{"sh", "-c", "cat; printf diagnostic >&2; exit 7"}, strings.NewReader(input))
		var failure *target.Failure
		if !errors.As(err, &failure) || failure.Kind != target.ApplicationFailure ||
			got.ExitCode != 7 || !got.StdoutTruncated || got.StderrTruncated ||
			string(got.Stdout) != input[:execx.MaxOutputBytes] || string(got.Stderr) != "diagnostic" {
			t.Fatalf("stdout len = %d, cut = %t, stderr = %q (cut %t), exit = %d, error = %v",
				len(got.Stdout), got.StdoutTruncated, got.Stderr, got.StderrTruncated, got.ExitCode, err)
		}
	})
}
