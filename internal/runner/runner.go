// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package runner executes upgrade paths and records each phase.
package runner

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/step"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

// Status is the result of a path or phase.
type Status string

const (
	// Passed means the phase or path completed successfully.
	Passed Status = "passed"
	// Failed means the application or an assertion did not meet expectations.
	Failed Status = "failed"
	// Error means the environment prevented evaluation.
	Error Status = "error"
	// Skipped means the phase or path did not run.
	Skipped Status = "skipped"
)

// PhaseResult records one stage of a path.
type PhaseResult struct {
	Name       string         `json:"name"`
	Version    string         `json:"version,omitempty"`
	Hop        int            `json:"hop,omitempty"`
	Status     Status         `json:"status"`
	Duration   time.Duration  `json:"duration"`
	Message    string         `json:"message,omitempty"`
	Steps      []step.Outcome `json:"steps,omitempty"`
	Images     []target.Image `json:"images,omitempty"`
	ImageError string         `json:"imageError,omitempty"`
}

// PathResult records every phase, including skipped phases after a failure.
type PathResult struct {
	ID              string        `json:"id"`
	From            string        `json:"from"`
	To              string        `json:"to"`
	Status          Status        `json:"status"`
	Phases          []PhaseResult `json:"phases"`
	FailurePhase    string        `json:"failurePhase,omitempty"`
	FailureHop      int           `json:"failureHop,omitempty"`
	FailureStep     string        `json:"failureStep,omitempty"`
	Message         string        `json:"message,omitempty"`
	BundleDir       string        `json:"bundleDir,omitempty"`
	CollectionError string        `json:"collectionError,omitempty"`
}

// Factory creates one isolated target for a path.
type Factory func(plan.Path) (target.Target, error)

// Config supplies dependencies and timeouts for one path.
type Config struct {
	Manifest      *manifest.Manifest
	Factory       Factory
	Env           step.Env
	OnPhase       func(PhaseResult)
	StepFactory   func(manifest.Step) (step.Step, error)
	HealthGate    func(context.Context, manifest.Health, step.Env) ([]step.Outcome, error)
	OutDir        string
	Redactor      *Redactor
	KeepOnFailure bool
}

// Run executes one path and always attempts teardown after target creation.
func Run(ctx context.Context, path plan.Path, config Config) PathResult {
	result := PathResult{ID: path.ID, From: path.From, To: path.To, Status: Passed}
	if config.Manifest == nil || config.Factory == nil {
		result.Status, result.Message = Error, "runner needs a manifest and target factory"
		return result
	}
	redactor := config.Redactor
	if redactor == nil {
		redactor = NewRedactor(config.Manifest, os.Environ())
	}
	limit := duration(config.Manifest.Timeouts.Path, 30*time.Minute)
	pathCtx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	phases := phasePlan(path)
	instance, err := config.Factory(path)
	if err != nil {
		phases[0].Status, phases[0].Message = Error, "create target: "+err.Error()
		redactor.RedactPhase(&phases[0])
		result.Status, result.Message, result.FailurePhase = Error, phases[0].Message, phases[0].Name
		result.Phases = phases
		if config.OutDir != "" {
			collect(&result, config.OutDir, config.Manifest, nil, redactor)
		}
		redactor.RedactResult(&result)
		return result
	}
	env := config.Env
	env.Target = instance
	stepFactory := config.StepFactory
	if stepFactory == nil {
		stepFactory = step.New
	}
	healthGate := config.HealthGate
	if healthGate == nil {
		healthGate = step.RunHealth
	}
	failed := false
	for i := range phases[:len(phases)-1] {
		phase := &phases[i]
		if failed {
			break
		}
		started := time.Now()
		switch phase.Name {
		case "install", "upgrade":
			stageLimit := duration(config.Manifest.Timeouts.Install, 5*time.Minute)
			if phase.Name == "upgrade" {
				stageLimit = duration(config.Manifest.Timeouts.Upgrade, 10*time.Minute)
			}
			stageCtx, stageCancel := context.WithTimeout(pathCtx, stageLimit)
			if phase.Name == "install" {
				err = instance.Install(stageCtx, phase.Version)
			} else {
				err = instance.Upgrade(stageCtx, phase.Version)
			}
			phase.Status, phase.Message = classify(err, stageCtx.Err())
			stageCancel()
			collectImages(pathCtx, instance, phase)
		case "health":
			health := config.Manifest.Health
			health.Checks = variantSteps(health.Checks, path.Variant)
			phase.Steps, err = healthGate(pathCtx, health, env)
			phase.Status, phase.Message = classifySteps(phase.Steps, err)
		case "seed", "beforeUpgrade", "afterUpgrade", "assertions":
			phase.Steps, err = runSteps(pathCtx, phase.Name, config.Manifest, path.Variant, stepFactory, env)
			phase.Status, phase.Message = classifySteps(phase.Steps, err)
		}
		if pathCtx.Err() != nil {
			phase.Status, phase.Message = Error, pathCtx.Err().Error()
		}
		phase.Duration = time.Since(started)
		redactor.RedactPhase(phase)
		if phase.Status != Passed {
			failed = true
			result.Status, result.Message = phase.Status, phase.Message
			result.FailurePhase, result.FailureHop = phase.Name, phase.Hop
			if len(phase.Steps) > 0 {
				result.FailureStep = phase.Steps[len(phase.Steps)-1].Name
			}
		}
		if config.OnPhase != nil {
			config.OnPhase(*phase)
		}
	}
	if failed && config.OutDir != "" {
		result.Phases = phases
		collect(&result, config.OutDir, config.Manifest, instance, redactor)
	}
	teardown := &phases[len(phases)-1]
	if failed && config.KeepOnFailure && ctx.Err() == nil && pathCtx.Err() == nil {
		teardown.Message = "kept failed target as requested"
		if config.OnPhase != nil {
			config.OnPhase(*teardown)
		}
		result.Phases = phases
		if result.BundleDir != "" {
			if err := WriteTimeline(result.BundleDir, result.Phases, redactor); err != nil {
				result.CollectionError = redactor.Clean(err.Error())
			}
		}
		redactor.RedactResult(&result)
		return result
	}
	started := time.Now()
	cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 30*time.Second)
	err = instance.Teardown(cleanupCtx)
	teardown.Status, teardown.Message = classify(err, cleanupCtx.Err())
	teardown.Duration = time.Since(started)
	redactor.RedactPhase(teardown)
	cleanupCancel()
	if teardown.Status != Passed && result.Status == Passed {
		result.Status, result.Message, result.FailurePhase = teardown.Status, teardown.Message, teardown.Name
	}
	if config.OnPhase != nil {
		config.OnPhase(*teardown)
	}
	result.Phases = phases
	if result.Status != Passed && result.BundleDir == "" && config.OutDir != "" {
		collect(&result, config.OutDir, config.Manifest, instance, redactor)
	}
	if result.BundleDir != "" {
		if err := WriteTimeline(result.BundleDir, result.Phases, redactor); err != nil {
			if result.CollectionError != "" {
				result.CollectionError += "; "
			}
			result.CollectionError += err.Error()
		}
	}
	redactor.RedactResult(&result)
	return result
}

func collectImages(ctx context.Context, instance target.Target, phase *PhaseResult) {
	inspector, ok := instance.(target.ImageInspector)
	if !ok || ctx.Err() != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	images, err := inspector.Images(ctx)
	slices.SortFunc(images, func(a, b target.Image) int {
		return cmp.Or(cmp.Compare(a.Service, b.Service), cmp.Compare(a.Container, b.Container))
	})
	phase.Images = images
	if err != nil {
		phase.ImageError = err.Error()
	}
}

func collect(result *PathResult, outDir string, m *manifest.Manifest, instance target.Target, redactor *Redactor) {
	collectionCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var err error
	result.BundleDir, err = CollectFailure(collectionCtx, outDir, *result, m, instance, redactor)
	if err != nil {
		result.CollectionError = err.Error()
	}
}

func duration(value *manifest.Duration, fallback time.Duration) time.Duration {
	if value == nil {
		return fallback
	}
	return time.Duration(*value)
}

func phasePlan(path plan.Path) []PhaseResult {
	phases := []PhaseResult{{Name: "install", Version: path.From, Status: Skipped}, {Name: "health", Version: path.From, Status: Skipped}, {Name: "seed", Version: path.From, Status: Skipped}}
	for i, hop := range path.Hops {
		phases = append(phases, PhaseResult{Name: "beforeUpgrade", Version: hop, Hop: i + 1, Status: Skipped}, PhaseResult{Name: "upgrade", Version: hop, Hop: i + 1, Status: Skipped}, PhaseResult{Name: "health", Version: hop, Hop: i + 1, Status: Skipped}, PhaseResult{Name: "afterUpgrade", Version: hop, Hop: i + 1, Status: Skipped})
	}
	return append(phases, PhaseResult{Name: "assertions", Version: path.To, Status: Skipped}, PhaseResult{Name: "teardown", Status: Skipped})
}

func classify(err, contextErr error) (Status, string) {
	if contextErr != nil {
		var failure *target.Failure
		if errors.Is(contextErr, context.DeadlineExceeded) && errors.As(err, &failure) && failure.Kind == target.ApplicationFailure {
			return Failed, err.Error()
		}
		return Error, contextErr.Error()
	}
	if err == nil {
		return Passed, ""
	}
	var failure *target.Failure
	if errors.As(err, &failure) && failure.Kind == target.ApplicationFailure {
		return Failed, err.Error()
	}
	return Error, err.Error()
}

func classifySteps(outcomes []step.Outcome, err error) (Status, string) {
	if err != nil {
		if len(outcomes) > 0 && outcomes[len(outcomes)-1].Status == step.Failed {
			return Failed, err.Error()
		}
		return Error, err.Error()
	}
	if len(outcomes) == 0 {
		return Passed, ""
	}
	last := outcomes[len(outcomes)-1]
	return Status(last.Status), last.Message
}

func runSteps(ctx context.Context, phase string, m *manifest.Manifest, variant string, factory func(manifest.Step) (step.Step, error), env step.Env) ([]step.Outcome, error) {
	var specs []manifest.Step
	switch phase {
	case "seed":
		specs = m.Seed
	case "beforeUpgrade":
		specs = m.Hooks.BeforeUpgrade
	case "afterUpgrade":
		specs = m.Hooks.AfterUpgrade
	case "assertions":
		specs = m.Assertions
	}
	specs = variantSteps(specs, variant)
	steps := make([]step.Step, 0, len(specs))
	for i, spec := range specs {
		item, err := factory(spec)
		if err != nil {
			return nil, fmt.Errorf("%s[%d]: %w", phase, i, err)
		}
		steps = append(steps, item)
	}
	return step.RunAll(ctx, steps, env), nil
}

func variantSteps(specs []manifest.Step, variant string) []manifest.Step {
	var selected []manifest.Step
	for _, spec := range specs {
		if len(spec.OnlyVariants) == 0 || slices.Contains(spec.OnlyVariants, variant) {
			selected = append(selected, spec)
		}
	}
	return selected
}
