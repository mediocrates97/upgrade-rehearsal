// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/step"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type historyTarget struct {
	fakeTarget
	versions    []string
	failVersion string
}

func (h *historyTarget) Install(_ context.Context, version string) error {
	h.versions = append(h.versions, version)
	return nil
}

func (h *historyTarget) Upgrade(_ context.Context, version string) error {
	h.versions = append(h.versions, version)
	if version == h.failVersion {
		return &target.Failure{Kind: target.ApplicationFailure, Err: errors.New("upgrade broke")}
	}
	return nil
}

func TestHistoryRunsStagedSeeds(t *testing.T) {
	path := plan.Path{ID: "p", History: []string{"1", "1.5"}, From: "2", To: "3", Hops: []string{"3"}}
	m := &manifest.Manifest{Seed: []manifest.Step{{Name: "initial"}, {Name: "at one five", At: "1.5"}, {Name: "at two", At: "2"}, {Name: "at three", At: "3"}}}
	h := &historyTarget{}
	var seeds []string
	result := Run(t.Context(), path, Config{Manifest: m, Factory: func(plan.Path) (target.Target, error) { return h, nil }, HealthGate: func(context.Context, manifest.Health, step.Env) ([]step.Outcome, error) { return nil, nil }, StepFactory: func(spec manifest.Step) (step.Step, error) {
		seeds = append(seeds, spec.Name)
		return fakeStep{name: spec.Name, status: step.Passed}, nil
	}})
	if result.Status != Passed {
		t.Fatalf("result = %+v", result)
	}
	if diff := cmp.Diff([]string{"1", "1.5", "2", "3"}, h.versions); diff != "" {
		t.Errorf("versions (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"initial", "at one five", "at two", "at three"}, seeds); diff != "" {
		t.Errorf("seeds (-want +got):\n%s", diff)
	}
	if !result.Phases[0].History || result.Phases[len(result.Phases)-2].History {
		t.Errorf("history phase markers incorrect: %+v", result.Phases)
	}
}

func TestHistoryFailureIsError(t *testing.T) {
	path := plan.Path{ID: "p", History: []string{"1"}, From: "2", To: "3", Hops: []string{"3"}}
	h := &historyTarget{failVersion: "2"}
	result := Run(t.Context(), path, Config{Manifest: &manifest.Manifest{}, Factory: func(plan.Path) (target.Target, error) { return h, nil }, HealthGate: func(context.Context, manifest.Health, step.Env) ([]step.Outcome, error) { return nil, nil }})
	if result.Status != Error || result.FailurePhase != "upgrade" || result.FailureHop != 1 {
		t.Errorf("result = %+v", result)
	}
}
