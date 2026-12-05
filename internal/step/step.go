// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package step runs manifest checks and returns bounded, classified outcomes.
package step

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

// Status distinguishes a passing check, a wrong answer, and an execution error.
type Status string

const (
	// Passed means the check ran and met its expectations.
	Passed Status = "passed"
	// Failed means the check ran but its result did not meet expectations.
	Failed Status = "failed"
	// Error means the check could not run or its environment failed.
	Error Status = "error"
)

// MaxExcerptBytes bounds output retained in an outcome.
const MaxExcerptBytes = 512

// Outcome describes one step, with a bounded excerpt of its output.
type Outcome struct {
	Name     string        `json:"name"`
	Status   Status        `json:"status"`
	Duration time.Duration `json:"duration"`
	Message  string        `json:"message"`
	Excerpt  string        `json:"excerpt"`
	Attempts int           `json:"attempts,omitempty"`
}

// Clock supplies time and cancellable waits for steps and the health gate.
type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, delay time.Duration) error
}

// RealClock uses wall time for production execution.
type RealClock struct{}

// Now returns the current wall time.
func (RealClock) Now() time.Time { return time.Now() }

// Sleep waits for a delay or returns promptly when the context is canceled.
func (RealClock) Sleep(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// Env contains the dependencies supplied to a running step.
type Env struct {
	Target      target.Target
	Host        execx.Runner
	HTTPClient  *http.Client
	ManifestDir string
	Clock       Clock
}

func (e Env) clock() Clock {
	if e.Clock != nil {
		return e.Clock
	}
	return RealClock{}
}

// Step runs one named check, returning an outcome rather than an error.
type Step interface {
	Run(ctx context.Context, env Env) Outcome
}

type action interface {
	run(ctx context.Context, env Env) Outcome
}

type namedStep struct {
	name   string
	action action
	retry  *manifest.Retry
}

// New turns a manifest step into a runnable check.
func New(spec manifest.Step) (Step, error) {
	if strings.TrimSpace(spec.Name) == "" {
		return nil, fmt.Errorf("step.name: provide a step name")
	}
	count := 0
	if spec.Exec != nil {
		count++
	}
	if spec.HTTP != nil {
		count++
	}
	if spec.SQL != nil {
		count++
	}
	if count != 1 {
		return nil, fmt.Errorf("step %q: provide exactly one of exec, http, or sql", spec.Name)
	}
	step := &namedStep{name: spec.Name}
	if spec.Retry != nil {
		if spec.Retry.Timeout <= 0 || spec.Retry.Interval <= 0 {
			return nil, fmt.Errorf("step.retry: provide a positive timeout and interval")
		}
		retry := *spec.Retry
		step.retry = &retry
	}
	switch {
	case spec.Exec != nil:
		var err error
		step.action, err = newExecAction(*spec.Exec)
		if err != nil {
			return nil, err
		}
	case spec.HTTP != nil:
		var err error
		step.action, err = newHTTPAction(*spec.HTTP)
		if err != nil {
			return nil, err
		}
	case spec.SQL != nil:
		var err error
		step.action, err = newSQLAction(*spec.SQL)
		if err != nil {
			return nil, err
		}
	}
	return step, nil
}

func (s *namedStep) Run(ctx context.Context, env Env) Outcome {
	clock := env.clock()
	started := clock.Now()
	var result Outcome
	if err := ctx.Err(); err != nil {
		result = Outcome{Status: Error, Message: err.Error()}
	} else if s.retry != nil {
		result = s.runWithRetry(ctx, env, clock, started)
	} else {
		result = s.action.run(ctx, env)
		result.Attempts = 1
	}
	result.Name = s.name
	result.Duration = clock.Now().Sub(started)
	result.Excerpt = boundedExcerpt(result.Excerpt)
	if result.Status == "" {
		result.Status = Error
		result.Message = "step returned no status"
	}
	return result
}

// RunAll runs steps in order and stops after the first non-passing outcome.
func RunAll(ctx context.Context, steps []Step, env Env) []Outcome {
	outcomes := make([]Outcome, 0, len(steps))
	for _, step := range steps {
		outcome := step.Run(ctx, env)
		outcomes = append(outcomes, outcome)
		if outcome.Status != Passed {
			break
		}
	}
	return outcomes
}

func boundedExcerpt(output string) string {
	output = strings.TrimSpace(output)
	if len(output) <= MaxExcerptBytes {
		return output
	}
	return strings.ToValidUTF8(output[:MaxExcerptBytes-3], "") + "..."
}
