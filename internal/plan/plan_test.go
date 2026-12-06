// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

func TestExpand(t *testing.T) {
	versions := []string{"1.0.0", "1.1.0", "1.2.0", "2.0.0"}
	tests := []struct {
		name     string
		to       string
		from     manifest.From
		strategy string
		stops    []string
		want     []Path
		wantErr  string
	}{
		{
			name: "direct all", to: "2.0.0", from: manifest.From{All: true}, strategy: "direct",
			want: []Path{
				{ID: "path-0-3", From: "1.0.0", To: "2.0.0", Hops: []string{"2.0.0"}},
				{ID: "path-1-3", From: "1.1.0", To: "2.0.0", Hops: []string{"2.0.0"}},
				{ID: "path-2-3", From: "1.2.0", To: "2.0.0", Hops: []string{"2.0.0"}},
			},
		},
		{
			name: "required stop", to: "2.0.0", from: manifest.From{All: true}, strategy: "direct", stops: []string{"1.2.0"},
			want: []Path{
				{ID: "path-0-3", From: "1.0.0", To: "2.0.0", Hops: []string{"1.2.0", "2.0.0"}},
				{ID: "path-1-3", From: "1.1.0", To: "2.0.0", Hops: []string{"1.2.0", "2.0.0"}},
				{ID: "path-2-3", From: "1.2.0", To: "2.0.0", Hops: []string{"2.0.0"}},
			},
		},
		{
			name: "stepwise", to: "2.0.0", from: manifest.From{All: true}, strategy: "stepwise",
			want: []Path{
				{ID: "path-0-3", From: "1.0.0", To: "2.0.0", Hops: []string{"1.1.0", "1.2.0", "2.0.0"}},
				{ID: "path-1-3", From: "1.1.0", To: "2.0.0", Hops: []string{"1.2.0", "2.0.0"}},
				{ID: "path-2-3", From: "1.2.0", To: "2.0.0", Hops: []string{"2.0.0"}},
			},
		},
		{
			name: "last two", to: "2.0.0", from: manifest.From{Last: 2}, strategy: "direct",
			want: []Path{
				{ID: "path-1-3", From: "1.1.0", To: "2.0.0", Hops: []string{"2.0.0"}},
				{ID: "path-2-3", From: "1.2.0", To: "2.0.0", Hops: []string{"2.0.0"}},
			},
		},
		{
			name: "explicit sources sorted by version", to: "2.0.0", from: manifest.From{Versions: []string{"1.2.0", "1.0.0"}}, strategy: "direct",
			want: []Path{
				{ID: "path-0-3", From: "1.0.0", To: "2.0.0", Hops: []string{"2.0.0"}},
				{ID: "path-2-3", From: "1.2.0", To: "2.0.0", Hops: []string{"2.0.0"}},
			},
		},
		{
			name: "stops equal source or target", to: "2.0.0", from: manifest.From{Versions: []string{"1.2.0"}}, strategy: "direct", stops: []string{"1.2.0", "2.0.0"},
			want: []Path{{ID: "path-2-3", From: "1.2.0", To: "2.0.0", Hops: []string{"2.0.0"}}},
		},
		{name: "oldest target", to: "1.0.0", from: manifest.From{All: true}, strategy: "direct", wantErr: "oldest version"},
		{name: "last too large", to: "1.2.0", from: manifest.From{Last: 3}, strategy: "direct", wantErr: "paths.from.last"},
		{name: "stop newer than target", to: "1.2.0", from: manifest.From{All: true}, strategy: "direct", stops: []string{"2.0.0"}, wantErr: "newer than paths.to"},
		{name: "duplicate source", to: "2.0.0", from: manifest.From{Versions: []string{"1.0.0", "1.0.0"}}, strategy: "direct", wantErr: "duplicate source"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &manifest.Manifest{Versions: namedVersions(versions), Paths: manifest.Paths{To: tt.to, From: tt.from, Strategy: tt.strategy, RequiredStops: tt.stops}}
			got, err := Expand(m)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Expand() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Expand() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func namedVersions(names []string) []manifest.Version {
	versions := make([]manifest.Version, len(names))
	for i, name := range names {
		versions[i].Name = name
	}
	return versions
}

func TestExpandVariants(t *testing.T) {
	m := &manifest.Manifest{Versions: namedVersions([]string{"1", "2", "3"}), Variants: []manifest.Variant{{Name: "sqlite"}, {Name: "postgres"}}, Paths: manifest.Paths{To: "3", From: manifest.From{All: true}, Strategy: "direct"}}
	paths, err := Expand(m)
	if err != nil {
		t.Fatal(err)
	}
	want := []Path{
		{ID: "path-0-2-sqlite", Variant: "sqlite", From: "1", To: "3", Hops: []string{"3"}},
		{ID: "path-1-2-sqlite", Variant: "sqlite", From: "2", To: "3", Hops: []string{"3"}},
		{ID: "path-0-2-postgres", Variant: "postgres", From: "1", To: "3", Hops: []string{"3"}},
		{ID: "path-1-2-postgres", Variant: "postgres", From: "2", To: "3", Hops: []string{"3"}},
	}
	if diff := cmp.Diff(want, paths); diff != "" {
		t.Errorf("paths (-want +got):\n%s", diff)
	}
}

func TestExpandHistoryBeforeEachSource(t *testing.T) {
	m := &manifest.Manifest{Versions: namedVersions([]string{"1", "1.5", "2", "3"}), Paths: manifest.Paths{To: "3", From: manifest.From{All: true}, Strategy: "direct", History: []string{"1", "1.5"}}}
	paths, err := Expand(m)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 3 || len(paths[0].History) != 0 || !cmp.Equal(paths[1].History, []string{"1"}) || !cmp.Equal(paths[2].History, []string{"1", "1.5"}) {
		t.Errorf("histories = %+v", paths)
	}
}
