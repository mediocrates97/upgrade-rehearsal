// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package report models a run and renders its portable report formats.
package report

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
)

// Version is the current result.json format version.
const Version = 1

// Scenario identifies the application and path selection under test.
type Scenario struct {
	Application string   `json:"application"`
	TargetType  string   `json:"targetType"`
	Strategy    string   `json:"strategy"`
	Versions    []string `json:"versions"`
	Variants    []string `json:"variants,omitempty"`
}

// Path is one planned upgrade and its recorded outcome.
type Path struct {
	ID              string               `json:"id"`
	Variant         string               `json:"variant,omitempty"`
	From            string               `json:"from"`
	To              string               `json:"to"`
	Stops           []string             `json:"stops"`
	History         []string             `json:"history,omitempty"`
	RequiredStops   []string             `json:"requiredStops"`
	Status          runner.Status        `json:"state"`
	FailurePhase    string               `json:"failedPhase,omitempty"`
	FailureHop      int                  `json:"failedHop,omitempty"`
	FailureStep     string               `json:"failedStep,omitempty"`
	Message         string               `json:"message,omitempty"`
	Phases          []runner.PhaseResult `json:"phases"`
	BundleDir       string               `json:"bundle,omitempty"`
	CollectionError string               `json:"collectionError,omitempty"`
}

// Result is the stable, versioned source for all report formats.
type Result struct {
	ReportVersion  int       `json:"reportVersion"`
	ToolVersion    string    `json:"toolVersion"`
	StartedAt      time.Time `json:"startedAt"`
	EndedAt        time.Time `json:"endedAt"`
	ManifestSHA256 string    `json:"manifestSHA256"`
	Scenario       Scenario  `json:"scenario"`
	Paths          []Path    `json:"paths"`
}

// New builds a result in planned path order. The redactor also covers
// scenario fields which do not pass through the runner's phase events.
func New(m *manifest.Manifest, planned []plan.Path, outcomes []runner.PathResult, toolVersion, manifestHash string, started, ended time.Time, redactor *runner.Redactor) Result {
	clean := redactor.Clean
	result := Result{ReportVersion: Version, ToolVersion: clean(toolVersion), StartedAt: started.UTC(), EndedAt: ended.UTC(), ManifestSHA256: manifestHash, Scenario: Scenario{Application: clean(m.Metadata.Name), TargetType: clean(m.Target.Type), Strategy: clean(m.Paths.Strategy), Versions: make([]string, 0, len(m.Versions))}, Paths: make([]Path, 0, len(outcomes))}
	for _, version := range m.Versions {
		result.Scenario.Versions = append(result.Scenario.Versions, clean(version.Name))
	}
	for _, variant := range m.Variants {
		result.Scenario.Variants = append(result.Scenario.Variants, clean(variant.Name))
	}
	positions := make(map[string]int, len(planned))
	paths := make(map[string]plan.Path, len(planned))
	for i, path := range planned {
		positions[path.ID] = i
		paths[path.ID] = path
	}
	for _, outcome := range outcomes {
		plannedPath := paths[outcome.ID]
		stops := make([]string, 0, len(plannedPath.Hops))
		for _, hop := range plannedPath.Hops {
			if hop != plannedPath.To {
				stops = append(stops, clean(hop))
			}
		}
		requiredStops := make([]string, 0, len(m.Paths.RequiredStops))
		for _, stop := range m.Paths.RequiredStops {
			if stop != plannedPath.To && slices.Contains(plannedPath.Hops, stop) {
				requiredStops = append(requiredStops, clean(stop))
			}
		}
		history := make([]string, 0, len(plannedPath.History))
		for _, version := range plannedPath.History {
			history = append(history, clean(version))
		}
		result.Paths = append(result.Paths, Path{ID: outcome.ID, Variant: clean(plannedPath.Variant), From: clean(outcome.From), To: clean(outcome.To), Stops: stops, History: history, RequiredStops: requiredStops, Status: outcome.Status, FailurePhase: outcome.FailurePhase, FailureHop: outcome.FailureHop, FailureStep: clean(outcome.FailureStep), Message: clean(outcome.Message), Phases: append([]runner.PhaseResult{}, outcome.Phases...), BundleDir: outcome.BundleDir, CollectionError: clean(outcome.CollectionError)})
	}
	sort.SliceStable(result.Paths, func(i, j int) bool { return positions[result.Paths[i].ID] < positions[result.Paths[j].ID] })
	return result
}

// JSON renders the canonical, indented result.json bytes.
func JSON(result Result) ([]byte, error) {
	if result.ReportVersion != Version {
		return nil, fmt.Errorf("reportVersion %d: expected %d", result.ReportVersion, Version)
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return append(data, '\n'), nil
}

// Decode reads a saved result and rejects unsupported report versions.
func Decode(data []byte) (Result, error) {
	var header struct {
		ReportVersion int `json:"reportVersion"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return Result{}, fmt.Errorf("decode result.json: %w", err)
	}
	if header.ReportVersion != Version {
		return Result{}, fmt.Errorf("reportVersion %d is not supported; expected %d", header.ReportVersion, Version)
	}
	var result Result
	if err := json.Unmarshal(data, &result); err != nil {
		return Result{}, fmt.Errorf("decode result.json: %w", err)
	}
	return result, nil
}
