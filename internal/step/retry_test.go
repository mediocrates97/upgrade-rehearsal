// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

func TestStepRetryUsesFixedIntervalsAndRecordsAttempts(t *testing.T) {
	for _, tc := range []struct {
		name       string
		statuses   []int
		wantStatus Status
		wantWaits  []time.Duration
	}{
		{"eventually passes", []int{1, 2, 0}, Passed, []time.Duration{time.Second, time.Second}},
		{"deadline expires", []int{1, 2, 3}, Failed, []time.Duration{time.Second, time.Second, 500 * time.Millisecond}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := &healthClock{now: time.Unix(0, 0)}
			host := &execx.Fake{}
			for _, status := range tc.statuses {
				host.Responses = append(host.Responses, execx.Response{Result: execx.Result{ExitCode: status}})
			}
			check, err := New(manifest.Step{
				Name: "migration ready", Exec: &manifest.Exec{Command: []string{"check-migration"}},
				Retry: &manifest.Retry{Timeout: manifest.Duration(2500 * time.Millisecond), Interval: manifest.Duration(time.Second)},
			})
			if err != nil {
				t.Fatal(err)
			}
			got := check.Run(t.Context(), Env{Clock: clock, Host: host})
			if got.Status != tc.wantStatus || got.Attempts != len(tc.statuses) || len(host.Calls) != got.Attempts {
				t.Fatalf("outcome = %+v, calls = %d", got, len(host.Calls))
			}
			if diff := cmp.Diff(tc.wantWaits, clock.sleeps); diff != "" {
				t.Errorf("waits (-want +got):\n%s", diff)
			}
			if tc.wantStatus == Failed && (!strings.Contains(got.Message, "got 3") || !strings.Contains(got.Message, "retry timeout")) {
				t.Errorf("missing final failure or timeout: %q", got.Message)
			}
		})
	}
}

func TestStepRetryCancellationDuringWait(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	clock := &healthClock{now: time.Unix(0, 0), onSleep: cancel}
	check := &namedStep{
		name: "wait for migration", retry: &manifest.Retry{Timeout: manifest.Duration(time.Minute), Interval: manifest.Duration(time.Second)},
		action: actionFunc(func(context.Context, Env) Outcome { return Outcome{Status: Failed} }),
	}
	if got := check.Run(ctx, Env{Clock: clock}); got.Status != Error || got.Attempts != 1 || got.Message != context.Canceled.Error() {
		t.Fatalf("canceled outcome = %+v", got)
	}
}

func TestHealthOwnsRetrySchedule(t *testing.T) {
	clock := &healthClock{now: time.Unix(0, 0)}
	host := &execx.Fake{Responses: []execx.Response{{Result: execx.Result{ExitCode: 1}}, {Result: execx.Result{ExitCode: 0}}}}
	health := manifest.Health{Checks: []manifest.Step{{
		Name: "ready", Exec: &manifest.Exec{Command: []string{"healthcheck"}},
		Retry: &manifest.Retry{Timeout: manifest.Duration(time.Minute), Interval: manifest.Duration(10 * time.Second)},
	}}}
	outcomes, err := RunHealth(t.Context(), health, Env{Clock: clock, Host: host})
	if err != nil || len(outcomes) != 1 || outcomes[0].Status != Passed || outcomes[0].Attempts != 1 {
		t.Fatalf("health = %+v, err = %v", outcomes, err)
	}
	if diff := cmp.Diff([]time.Duration{initialHealthDelay}, clock.sleeps); diff != "" {
		t.Errorf("health waits (-want +got):\n%s", diff)
	}
}
