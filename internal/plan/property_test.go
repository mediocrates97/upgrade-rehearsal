// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

func TestExpandProperties(t *testing.T) {
	random := rand.New(rand.NewPCG(31, 32)) //nolint:gosec // Deterministic test data needs no cryptographic randomness.
	safeID := regexp.MustCompile(`^[a-z0-9-]+$`)
	for trial := range 500 {
		count := 2 + random.IntN(9)
		versions := make([]string, count)
		positions := make(map[string]int, count)
		for i := range versions {
			versions[i] = fmt.Sprintf("release/%d#tag", i)
			positions[versions[i]] = i
		}
		to := 1 + random.IntN(count-1)
		selected := make(map[string]bool)
		from := manifest.From{}
		switch random.IntN(3) {
		case 0:
			from.All = true
			for _, version := range versions[:to] {
				selected[version] = true
			}
		case 1:
			from.Last = 1 + random.IntN(to)
			for _, version := range versions[to-from.Last : to] {
				selected[version] = true
			}
		default:
			for _, version := range versions[:to] {
				if random.IntN(2) == 0 {
					from.Versions = append(from.Versions, version)
					selected[version] = true
				}
			}
			if len(from.Versions) == 0 {
				from.Versions = append(from.Versions, versions[0])
				selected[versions[0]] = true
			}
		}
		var stops []string
		for _, version := range versions[:to+1] {
			if random.IntN(3) == 0 {
				stops = append(stops, version)
			}
		}
		strategy := "direct"
		if random.IntN(2) == 0 {
			strategy = "stepwise"
		}
		m := &manifest.Manifest{Versions: namedVersions(versions), Paths: manifest.Paths{
			To: versions[to], From: from, Strategy: strategy, RequiredStops: stops,
		}}
		paths, err := Expand(m)
		if err != nil {
			t.Fatalf("trial %d: valid input failed: %v", trial, err)
		}
		if len(paths) != len(selected) {
			t.Fatalf("trial %d: got %d paths, want %d", trial, len(paths), len(selected))
		}
		ids := make(map[string]bool, len(paths))
		for _, path := range paths {
			if !selected[path.From] || path.To != versions[to] {
				t.Errorf("trial %d: wrong endpoints: %+v", trial, path)
			}
			if ids[path.ID] || !safeID.MatchString(path.ID) {
				t.Errorf("trial %d: duplicate or unsafe ID %q", trial, path.ID)
			}
			ids[path.ID] = true
			if len(path.Hops) == 0 || path.Hops[len(path.Hops)-1] != path.To {
				t.Errorf("trial %d: hops do not end at target: %+v", trial, path)
			}
			previous := positions[path.From]
			visited := make(map[string]bool, len(path.Hops))
			for _, hop := range path.Hops {
				position, exists := positions[hop]
				if !exists || position <= previous || position > to {
					t.Errorf("trial %d: hops are not strictly increasing: %+v", trial, path)
				}
				previous = position
				visited[hop] = true
			}
			for _, stop := range stops {
				if positions[stop] > positions[path.From] && positions[stop] < to && !visited[stop] {
					t.Errorf("trial %d: missing required stop %q: %+v", trial, stop, path)
				}
			}
			if strategy == "stepwise" {
				want := versions[positions[path.From]+1 : to+1]
				if diff := cmp.Diff(want, path.Hops); diff != "" {
					t.Errorf("trial %d: stepwise hops mismatch (-want +got):\n%s", trial, diff)
				}
			}
		}
		again, err := Expand(m)
		if err != nil || cmp.Diff(paths, again) != "" {
			t.Errorf("trial %d: expansion changed across calls: %v", trial, err)
		}
	}
}
