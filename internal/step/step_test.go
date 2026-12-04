// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

type testStep struct {
	outcome Outcome
	calls   *int
}

func (s testStep) Run(context.Context, Env) Outcome {
	*s.calls++
	return s.outcome
}

func TestRunAllStopsAtFirstNonPass(t *testing.T) {
	for _, status := range []Status{Failed, Error} {
		t.Run(string(status), func(t *testing.T) {
			calls := 0
			steps := []Step{
				testStep{outcome: Outcome{Name: "first", Status: Passed}, calls: &calls},
				testStep{outcome: Outcome{Name: "second", Status: status}, calls: &calls},
				testStep{outcome: Outcome{Name: "never", Status: Passed}, calls: &calls},
			}
			got := RunAll(context.Background(), steps, Env{})
			want := []Outcome{{Name: "first", Status: Passed}, {Name: "second", Status: status}}
			if diff := cmp.Diff(want, got); diff != "" || calls != 2 {
				t.Errorf("RunAll mismatch (-want +got):\n%s; calls=%d", diff, calls)
			}
		})
	}
}

func TestNewRequiresOneNamedAction(t *testing.T) {
	tests := []struct {
		name    string
		spec    manifest.Step
		wantErr bool
	}{
		{name: "exec", spec: manifest.Step{Name: "command", Exec: &manifest.Exec{Command: []string{"true"}}}},
		{name: "http", spec: manifest.Step{Name: "request", HTTP: &manifest.HTTP{}}},
		{name: "sql", spec: manifest.Step{Name: "query", SQL: &manifest.SQL{Service: "db", Query: "select 1"}}},
		{name: "missing name", spec: manifest.Step{Exec: &manifest.Exec{}}, wantErr: true},
		{name: "missing action", spec: manifest.Step{Name: "empty"}, wantErr: true},
		{name: "two actions", spec: manifest.Step{Name: "mixed", HTTP: &manifest.HTTP{}, SQL: &manifest.SQL{}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			step, err := New(tt.spec)
			if tt.wantErr {
				if err == nil {
					t.Error("New() succeeded for invalid step")
				}
				return
			}
			if err != nil || step == nil {
				t.Fatalf("New() = %v, %v", step, err)
			}
			if got := step.Run(context.Background(), Env{}).Name; got != tt.spec.Name {
				t.Errorf("outcome name = %q, want %q", got, tt.spec.Name)
			}
		})
	}
}

type testClock struct{ now time.Time }

func (c *testClock) Now() time.Time { return c.now }
func (c *testClock) Sleep(_ context.Context, delay time.Duration) error {
	c.now = c.now.Add(delay)
	return nil
}

type actionFunc func(context.Context, Env) Outcome

func (f actionFunc) run(ctx context.Context, env Env) Outcome { return f(ctx, env) }

func TestOutcomeDurationAndBoundedExcerpt(t *testing.T) {
	clock := &testClock{now: time.Unix(0, 0)}
	step := &namedStep{name: "large output", action: actionFunc(func(ctx context.Context, env Env) Outcome {
		_ = env.Clock.Sleep(ctx, 5*time.Millisecond)
		return Outcome{Status: Passed, Excerpt: strings.Repeat("a", MaxExcerptBytes+100)}
	})}
	got := step.Run(context.Background(), Env{Clock: clock})
	if got.Duration != 5*time.Millisecond || len(got.Excerpt) > MaxExcerptBytes || !strings.HasSuffix(got.Excerpt, "...") {
		t.Errorf("outcome was not timed and bounded: %+v", got)
	}
}
