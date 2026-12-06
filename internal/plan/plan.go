// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package plan expands a validated manifest into ordered upgrade paths.
package plan

import (
	"fmt"
	"sort"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

// Path is one upgrade from a source version through Hops to a target version.
// Hops excludes From and includes To.
type Path struct {
	ID      string   `json:"id"`
	Variant string   `json:"variant,omitempty"`
	From    string   `json:"from"`
	To      string   `json:"to"`
	Hops    []string `json:"hops"`
	History []string `json:"history,omitempty"`
}

// Expand returns paths in source-version order without parsing version labels.
func Expand(m *manifest.Manifest) ([]Path, error) {
	if m == nil {
		return nil, fmt.Errorf("manifest: provide a manifest")
	}
	versions := m.VersionNames()
	positions := make(map[string]int, len(versions))
	for i, version := range versions {
		if version == "" {
			return nil, fmt.Errorf("versions[%d]: provide a non-empty version", i)
		}
		if _, exists := positions[version]; exists {
			return nil, fmt.Errorf("versions[%d]: remove duplicate version %q", i, version)
		}
		positions[version] = i
	}
	to, exists := positions[m.Paths.To]
	if !exists {
		return nil, fmt.Errorf("paths.to: version %q is not in versions", m.Paths.To)
	}
	if to == 0 {
		return nil, fmt.Errorf("paths.to: %q is the oldest version; choose a later target with at least one older source", m.Paths.To)
	}
	if m.Paths.Strategy != "direct" && m.Paths.Strategy != "stepwise" {
		return nil, fmt.Errorf("paths.strategy: choose direct or stepwise")
	}
	sources, err := selectSources(m.Paths.From, positions, to)
	if err != nil {
		return nil, err
	}
	stops := make([]int, 0, len(m.Paths.RequiredStops))
	previous := -1
	for i, version := range m.Paths.RequiredStops {
		position, ok := positions[version]
		if !ok {
			return nil, fmt.Errorf("paths.requiredStops[%d]: version %q is not in versions", i, version)
		}
		if position > to {
			return nil, fmt.Errorf("paths.requiredStops[%d]: version %q is newer than paths.to", i, version)
		}
		if position <= previous {
			return nil, fmt.Errorf("paths.requiredStops[%d]: list stops in version order without duplicates", i)
		}
		previous = position
		stops = append(stops, position)
	}
	paths := make([]Path, 0, len(sources)*max(1, len(m.Variants)))
	variants := []string{""}
	if len(m.Variants) > 0 {
		variants = nil
		for _, variant := range m.Variants {
			variants = append(variants, variant.Name)
		}
	}
	for _, variant := range variants {
		for _, source := range sources {
			path := Path{ID: fmt.Sprintf("path-%d-%d", source, to), Variant: variant, From: versions[source], To: versions[to]}
			for _, version := range m.Paths.History {
				position, ok := positions[version]
				if !ok {
					return nil, fmt.Errorf("paths.history: version %q is not in versions", version)
				}
				if position < source {
					path.History = append(path.History, version)
				}
			}
			if variant != "" {
				path.ID += "-" + variant
			}
			if m.Paths.Strategy == "stepwise" {
				path.Hops = append(path.Hops, versions[source+1:to+1]...)
			} else {
				for _, stop := range stops {
					if stop > source && stop < to {
						path.Hops = append(path.Hops, versions[stop])
					}
				}
				path.Hops = append(path.Hops, versions[to])
			}
			paths = append(paths, path)
		}
	}
	return paths, nil
}

func selectSources(from manifest.From, positions map[string]int, to int) ([]int, error) {
	selectors := 0
	if from.All {
		selectors++
	}
	if from.Last != 0 {
		selectors++
	}
	if len(from.Versions) != 0 {
		selectors++
	}
	if selectors != 1 {
		return nil, fmt.Errorf("paths.from: choose exactly one of all, last, or versions")
	}
	if from.Last < 0 || from.Last > to {
		return nil, fmt.Errorf("paths.from.last: choose a positive count no greater than %d older versions", to)
	}
	if from.All || from.Last > 0 {
		start := 0
		if from.Last > 0 {
			start = to - from.Last
		}
		sources := make([]int, 0, to-start)
		for i := start; i < to; i++ {
			sources = append(sources, i)
		}
		return sources, nil
	}
	sources := make([]int, 0, len(from.Versions))
	seen := make(map[int]bool, len(from.Versions))
	for i, version := range from.Versions {
		position, exists := positions[version]
		if !exists {
			return nil, fmt.Errorf("paths.from.versions[%d]: version %q is not in versions", i, version)
		}
		if position >= to {
			return nil, fmt.Errorf("paths.from.versions[%d]: version %q must precede paths.to", i, version)
		}
		if seen[position] {
			return nil, fmt.Errorf("paths.from.versions[%d]: remove duplicate source %q", i, version)
		}
		seen[position] = true
		sources = append(sources, position)
	}
	sort.Ints(sources)
	return sources, nil
}
