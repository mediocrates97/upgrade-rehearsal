// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/step"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type bundleTarget struct {
	fakeTarget
	logsErr error
	psErr   error
	psCalls int
}

func (f *bundleTarget) Logs(_ context.Context, w io.Writer) error {
	_, _ = io.WriteString(w, "application log\n")
	return f.logsErr
}

func (f *bundleTarget) Snapshot(context.Context) ([]byte, error) {
	f.psCalls++
	return []byte("db running\n"), f.psErr
}

func TestFailureBundleBeforeTeardown(t *testing.T) {
	out := t.TempDir()
	instance := &bundleTarget{fakeTarget: fakeTarget{fail: "install"}}
	result := Run(context.Background(), plan.Path{ID: "path-0-1", From: "1", To: "2", Hops: []string{"2"}}, Config{
		Manifest: &manifest.Manifest{APIVersion: "rehearsal/v1alpha1"},
		Factory:  func(plan.Path) (target.Target, error) { return instance, nil },
		OutDir:   out,
	})
	if result.Status != Failed || result.BundleDir != filepath.Join(out, "path-0-1") || instance.teardown != 1 || instance.psCalls != 1 || result.CollectionError != "" {
		t.Fatalf("result = %+v, target = %+v", result, instance)
	}
	for _, name := range []string{"logs.txt", "compose-ps.txt", "resolved-manifest.yaml", "timeline.tsv"} {
		if _, err := os.Stat(filepath.Join(result.BundleDir, name)); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
	timeline, err := os.ReadFile(filepath.Join(result.BundleDir, "timeline.tsv"))
	if err != nil || !strings.Contains(string(timeline), "teardown\t\t0\tpassed") {
		t.Errorf("timeline = %s, err = %v", timeline, err)
	}
}

func TestCollectionErrorPreservesOriginalFailure(t *testing.T) {
	instance := &bundleTarget{fakeTarget: fakeTarget{fail: "install"}, logsErr: errors.New("log daemon down")}
	result := Run(context.Background(), plan.Path{ID: "p", From: "1", To: "2", Hops: []string{"2"}}, Config{Manifest: &manifest.Manifest{}, Factory: func(plan.Path) (target.Target, error) { return instance, nil }, OutDir: t.TempDir(), HealthGate: func(context.Context, manifest.Health, step.Env) ([]step.Outcome, error) { return nil, nil }})
	if result.Status != Failed || result.FailurePhase != "install" || !strings.Contains(result.CollectionError, "log daemon down") || instance.teardown != 1 {
		t.Errorf("result = %+v, teardown = %d", result, instance.teardown)
	}
}

func TestTeardownFailureAlsoGetsBundle(t *testing.T) {
	instance := &bundleTarget{fakeTarget: fakeTarget{fail: "teardown"}}
	result := Run(context.Background(), plan.Path{ID: "p", From: "1", To: "2", Hops: []string{"2"}}, Config{Manifest: &manifest.Manifest{}, Factory: func(plan.Path) (target.Target, error) { return instance, nil }, OutDir: t.TempDir()})
	if result.Status != Error || result.FailurePhase != "teardown" || result.BundleDir == "" {
		t.Errorf("result = %+v", result)
	}
}

func TestBundleIncludesStepOutput(t *testing.T) {
	dir, err := CollectFailure(context.Background(), t.TempDir(), PathResult{ID: "p", Phases: []PhaseResult{{Name: "assertions", Status: Failed, Steps: []step.Outcome{{Name: "row count", Status: step.Failed, Message: "expected 3", Excerpt: "2"}}}}}, &manifest.Manifest{}, &bundleTarget{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "step-00-00.txt")) //nolint:gosec // The test reads a file in its own temporary directory.
	if err != nil || !strings.Contains(string(data), "expected 3\n2") {
		t.Errorf("step output = %q, %v", data, err)
	}
}
