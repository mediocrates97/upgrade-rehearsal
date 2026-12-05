// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

//go:build integration

package compose

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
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
	if _, err := instance.run(ctx, nil, "kill", "app"); err != nil {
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
