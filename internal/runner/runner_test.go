// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/step"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type fakeTarget struct {
	fail     string
	block    bool
	teardown int
}

type deadlineTarget struct{ fakeTarget }

func (*deadlineTarget) Upgrade(ctx context.Context, _ string) error {
	<-ctx.Done()
	return &target.Failure{Kind: target.ApplicationFailure, Operation: "upgrade", Err: ctx.Err()}
}

func TestOperationDeadlinePreservesTargetFailure(t *testing.T) {
	limit := manifest.Duration(5 * time.Millisecond)
	fake := &deadlineTarget{}
	result := Run(t.Context(), plan.Path{ID: "p", From: "1", To: "2", Hops: []string{"2"}}, Config{
		Manifest:   &manifest.Manifest{Timeouts: manifest.Timeouts{Upgrade: &limit}},
		Factory:    func(plan.Path) (target.Target, error) { return fake, nil },
		HealthGate: func(context.Context, manifest.Health, step.Env) ([]step.Outcome, error) { return nil, nil },
	})
	if result.Status != Failed || result.FailurePhase != "upgrade" || fake.teardown != 1 {
		t.Errorf("result = %+v, teardown = %d", result, fake.teardown)
	}
	if status, _ := classify(&target.Failure{Kind: target.ApplicationFailure, Err: context.Canceled}, context.Canceled); status != Error {
		t.Errorf("interrupted operation status = %s, want error", status)
	}
}

func (f *fakeTarget) Install(ctx context.Context, _ string) error {
	if f.block {
		<-ctx.Done()
		return ctx.Err()
	}
	if f.fail == "install" {
		return &target.Failure{Kind: target.ApplicationFailure, Err: errors.New("install failed")}
	}
	return nil
}

func (f *fakeTarget) Upgrade(_ context.Context, _ string) error {
	if f.fail == "upgrade" {
		return &target.Failure{Kind: target.ApplicationFailure, Err: errors.New("upgrade failed")}
	}
	return nil
}

func (*fakeTarget) Exec(context.Context, string, []string, io.Reader) (target.ExecResult, error) {
	return target.ExecResult{}, nil
}
func (*fakeTarget) Logs(context.Context, io.Writer) error { return nil }
func (f *fakeTarget) Teardown(context.Context) error {
	f.teardown++
	if f.fail == "teardown" {
		return errors.New("cleanup failed")
	}
	return nil
}

type fakeStep struct {
	name   string
	status step.Status
}

func (s fakeStep) Run(context.Context, step.Env) step.Outcome {
	return step.Outcome{Name: s.name, Status: s.status, Message: "check failed"}
}

func TestRunPhaseFailuresAlwaysTeardown(t *testing.T) {
	path := plan.Path{ID: "path-0-1", From: "1", To: "2", Hops: []string{"2"}}
	for _, failedPhase := range []string{"install", "health", "seed", "beforeUpgrade", "upgrade", "afterUpgrade", "assertions", "teardown"} {
		t.Run(failedPhase, func(t *testing.T) {
			fake := &fakeTarget{fail: failedPhase}
			m := &manifest.Manifest{Seed: []manifest.Step{{Name: "seed"}}, Hooks: manifest.Hooks{BeforeUpgrade: []manifest.Step{{Name: "beforeUpgrade"}}, AfterUpgrade: []manifest.Step{{Name: "afterUpgrade"}}}, Assertions: []manifest.Step{{Name: "assertions"}}}
			config := Config{Manifest: m, Factory: func(plan.Path) (target.Target, error) { return fake, nil }, StepFactory: func(spec manifest.Step) (step.Step, error) {
				status := step.Passed
				if spec.Name == failedPhase {
					status = step.Failed
				}
				return fakeStep{name: spec.Name, status: status}, nil
			}, HealthGate: func(context.Context, manifest.Health, step.Env) ([]step.Outcome, error) {
				status := step.Passed
				if failedPhase == "health" {
					status = step.Failed
				}
				return []step.Outcome{{Name: "ready", Status: status, Message: "not ready"}}, nil
			}}
			result := Run(context.Background(), path, config)
			if fake.teardown != 1 || result.FailurePhase != failedPhase || len(result.Phases) != 9 {
				t.Errorf("result = %+v, teardown calls = %d", result, fake.teardown)
			}
			if failedPhase == "teardown" && result.Status != Error || failedPhase != "teardown" && result.Status != Failed {
				t.Errorf("status = %s", result.Status)
			}
			if failedPhase == "seed" && result.FailureStep != "seed" {
				t.Errorf("failure step = %q", result.FailureStep)
			}
			if failedPhase == "upgrade" && result.FailureHop != 1 {
				t.Errorf("failure hop = %d", result.FailureHop)
			}
			if failedPhase == "install" && result.Phases[1].Status != Skipped {
				t.Errorf("health phase after install failure = %s", result.Phases[1].Status)
			}
		})
	}
}

func TestInstallTimeoutStillTeardown(t *testing.T) {
	limit := manifest.Duration(5 * time.Millisecond)
	fake := &fakeTarget{block: true}
	result := Run(context.Background(), plan.Path{ID: "p", From: "1", To: "2", Hops: []string{"2"}}, Config{Manifest: &manifest.Manifest{Timeouts: manifest.Timeouts{Install: &limit}}, Factory: func(plan.Path) (target.Target, error) { return fake, nil }})
	if result.Status != Error || result.FailurePhase != "install" || fake.teardown != 1 {
		t.Errorf("result = %+v, teardown = %d", result, fake.teardown)
	}
}

func TestKeepOnFailureSkipsTeardown(t *testing.T) {
	fake := &fakeTarget{fail: "install"}
	result := Run(context.Background(), plan.Path{ID: "p", From: "1", To: "2", Hops: []string{"2"}}, Config{Manifest: &manifest.Manifest{}, Factory: func(plan.Path) (target.Target, error) { return fake, nil }, KeepOnFailure: true})
	if result.Status != Failed || result.Phases[len(result.Phases)-1].Status != Skipped || fake.teardown != 0 {
		t.Errorf("result = %+v, teardown = %d", result, fake.teardown)
	}
}
