// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

type healthClock struct {
	now     time.Time
	sleeps  []time.Duration
	onSleep func()
}

func (c *healthClock) Now() time.Time { return c.now }
func (c *healthClock) Sleep(ctx context.Context, delay time.Duration) error {
	c.sleeps = append(c.sleeps, delay)
	if c.onSleep != nil {
		c.onSleep()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.now = c.now.Add(delay)
	return nil
}

func TestHealthRetriesInOrderUntilAllPass(t *testing.T) {
	clock := &healthClock{now: time.Unix(0, 0)}
	var calls []string
	firstAttempts := 0
	first := &namedStep{name: "database", action: actionFunc(func(context.Context, Env) Outcome {
		firstAttempts++
		calls = append(calls, "database")
		if firstAttempts < 3 {
			return Outcome{Status: Failed, Message: "not ready"}
		}
		return Outcome{Status: Passed}
	})}
	second := &namedStep{name: "api", action: actionFunc(func(context.Context, Env) Outcome {
		calls = append(calls, "api")
		return Outcome{Status: Passed}
	})}
	got, err := runHealth(context.Background(), []Step{first, second}, time.Second, Env{Clock: clock})
	if err != nil || len(got) != 2 || got[1].Status != Passed {
		t.Fatalf("health = %+v, %v", got, err)
	}
	if !reflect.DeepEqual(calls, []string{"database", "database", "database", "api"}) || !reflect.DeepEqual(clock.sleeps, []time.Duration{100 * time.Millisecond, 200 * time.Millisecond}) {
		t.Errorf("calls = %v, sleeps = %v", calls, clock.sleeps)
	}
}

func TestHealthTimeoutNamesLastFailure(t *testing.T) {
	clock := &healthClock{now: time.Unix(0, 0)}
	attempts := 0
	check := &namedStep{name: "api ready", action: actionFunc(func(context.Context, Env) Outcome {
		attempts++
		return Outcome{Status: Failed, Message: "status: expected 200, got 503"}
	})}
	got, err := runHealth(context.Background(), []Step{check}, 750*time.Millisecond, Env{Clock: clock})
	if len(got) != 1 || err == nil || !strings.Contains(err.Error(), `"api ready"`) || !strings.Contains(err.Error(), "expected 200, got 503") {
		t.Errorf("health = %+v, %v", got, err)
	}
	if !reflect.DeepEqual(clock.sleeps, []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond, 50 * time.Millisecond}) {
		t.Errorf("sleeps = %v", clock.sleeps)
	}
	if attempts != 4 {
		t.Errorf("attempts = %d, want 4 before the deadline", attempts)
	}
}

func TestHealthCancellationDuringBackoff(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	clock := &healthClock{onSleep: cancel}
	check := &namedStep{name: "api", action: actionFunc(func(context.Context, Env) Outcome {
		return Outcome{Status: Failed, Message: "not ready"}
	})}
	_, err := runHealth(ctx, []Step{check}, time.Minute, Env{Clock: clock})
	if !errors.Is(err, context.Canceled) || len(clock.sleeps) != 1 {
		t.Errorf("cancellation = %v, sleeps = %v", err, clock.sleeps)
	}
}

func TestRunHealthManifestChecks(t *testing.T) {
	limit := manifest.Duration(time.Second)
	health := manifest.Health{Timeout: &limit, Checks: []manifest.Step{{Name: "db", SQL: &manifest.SQL{Service: "db", Query: "select 1", Expect: "1"}}}}
	clock := &healthClock{now: time.Unix(0, 0)}
	_, err := RunHealth(context.Background(), health, Env{Clock: clock})
	if err == nil || !strings.Contains(err.Error(), `"db"`) {
		t.Errorf("health error = %v", err)
	}
}
