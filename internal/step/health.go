// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"fmt"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

const (
	initialHealthDelay = 100 * time.Millisecond
	maxHealthDelay     = 2 * time.Second
	defaultHealthLimit = 2 * time.Minute
)

// RunHealth retries ordered manifest checks until they all pass or the gate
// times out. It returns the outcomes from the final attempt for diagnostics.
func RunHealth(ctx context.Context, health manifest.Health, env Env) ([]Outcome, error) {
	steps := make([]Step, 0, len(health.Checks))
	for index, check := range health.Checks {
		// The health gate owns the deadline and backoff for its checks.
		check.Retry = nil
		step, err := New(check)
		if err != nil {
			return nil, fmt.Errorf("health.checks[%d]: %w", index, err)
		}
		steps = append(steps, step)
	}
	limit := defaultHealthLimit
	if health.Timeout != nil {
		limit = time.Duration(*health.Timeout)
	}
	return runHealth(ctx, steps, limit, env)
}

func runHealth(ctx context.Context, checks []Step, limit time.Duration, env Env) ([]Outcome, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("health.timeout: use a positive duration")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(checks) == 0 {
		return nil, nil
	}
	clock := env.clock()
	deadline := clock.Now().Add(limit)
	delay := initialHealthDelay
	var outcomes []Outcome
	for {
		if err := ctx.Err(); err != nil {
			return outcomes, err
		}
		remaining := deadline.Sub(clock.Now())
		if remaining <= 0 {
			last := outcomes[len(outcomes)-1]
			return outcomes, fmt.Errorf("health check %q timed out after %s: %s", last.Name, limit, boundedExcerpt(last.Message))
		}
		attemptCtx, cancel := context.WithTimeout(ctx, remaining)
		outcomes = RunAll(attemptCtx, checks, env)
		attemptErr := attemptCtx.Err()
		cancel()
		last := outcomes[len(outcomes)-1]
		if attemptErr == context.DeadlineExceeded {
			return outcomes, fmt.Errorf("health check %q timed out after %s: %s", last.Name, limit, boundedExcerpt(last.Message))
		}
		if last.Status == Passed {
			return outcomes, nil
		}
		if err := ctx.Err(); err != nil {
			return outcomes, err
		}
		remaining = deadline.Sub(clock.Now())
		if remaining <= 0 {
			return outcomes, fmt.Errorf("health check %q timed out after %s: %s", last.Name, limit, boundedExcerpt(last.Message))
		}
		wait := min(delay, remaining)
		if err := clock.Sleep(ctx, wait); err != nil {
			return outcomes, err
		}
		delay = min(delay*2, maxHealthDelay)
	}
}
