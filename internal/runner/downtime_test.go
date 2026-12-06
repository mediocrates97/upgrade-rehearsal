// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/step"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type downtimeTarget struct {
	fakeTarget
	stopped time.Time
}

func (d *downtimeTarget) Upgrade(context.Context, string) error {
	d.stopped = time.Now().Add(-2 * time.Second)
	return nil
}
func (d *downtimeTarget) DowntimeStarted() time.Time { return d.stopped }

func TestRunRecordsDowntimeWhenHealthPasses(t *testing.T) {
	d := &downtimeTarget{}
	result := Run(t.Context(), plan.Path{ID: "p", From: "1", To: "2", Hops: []string{"2"}}, Config{Manifest: &manifest.Manifest{}, Factory: func(plan.Path) (target.Target, error) { return d, nil }, HealthGate: func(context.Context, manifest.Health, step.Env) ([]step.Outcome, error) { return nil, nil }})
	if result.Status != Passed {
		t.Fatalf("result = %+v", result)
	}
	var got *time.Duration
	for _, phase := range result.Phases {
		if phase.Name == "health" && phase.Hop == 1 {
			got = phase.Downtime
		}
	}
	if got == nil || *got < 2*time.Second {
		t.Errorf("downtime = %v", got)
	}
}
