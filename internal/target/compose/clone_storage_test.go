// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package compose

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
)

func TestCloneStorageCopyAndCleanup(t *testing.T) {
	cause := errors.New("copy canceled")
	fake := &execx.Fake{Responses: []execx.Response{
		{Result: execx.Result{Stdout: []byte("pin\n")}},
		{Result: execx.Result{Stdout: []byte(`[{"Name":"live_data","Type":"volume","RW":false}]`)}},
		{},
		{Result: execx.Result{Stdout: []byte(`[{"Name":"rehearse-x_data","Driver":"local","Scope":"local","Labels":{"io.rehearse.clone":"token"}}]`)}},
		{Err: cause},
		{Result: execx.Result{Stdout: []byte("helper\npin\n")}},
		{},
		{Result: execx.Result{Stdout: []byte("rehearse-x_data\n")}},
		{},
		{},
		{},
	}}
	storage := &CloneStorage{runner: fake, project: "rehearse-x", owner: "token"}
	volumes := []CloneVolume{{Key: "data", Name: "live_data", Container: "original"}}
	if err := storage.Copy(t.Context(), volumes); !errors.Is(err, cause) {
		t.Fatalf("copy error = %v, want %v", err, cause)
	}
	if !slices.Contains(fake.Calls[0].Args, "original:ro") ||
		!slices.Contains(fake.Calls[4].Args, "type=volume,source=live_data,target=/source,readonly,volume-nocopy") ||
		!slices.Contains(fake.Calls[4].Args, "type=volume,source=rehearse-x_data,target=/destination,volume-nocopy") ||
		!slices.Contains(fake.Calls[4].Args, "none") {
		t.Errorf("copy calls = %+v", fake.Calls[:5])
	}
	for range 2 {
		if err := storage.Cleanup(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	var commands [][]string
	for _, call := range fake.Calls[5:] {
		commands = append(commands, call.Args)
	}
	want := [][]string{
		{"container", "ls", "--quiet", "--filter", "label=io.rehearse.clone=token", "--all", "--no-trunc"},
		{"container", "rm", "--force", "--", "helper", "pin"},
		{"volume", "ls", "--quiet", "--filter", "label=io.rehearse.clone=token"},
		{"volume", "rm", "--", "rehearse-x_data"},
		{"container", "ls", "--quiet", "--filter", "label=io.rehearse.clone=token", "--all", "--no-trunc"},
		{"volume", "ls", "--quiet", "--filter", "label=io.rehearse.clone=token"},
	}
	if diff := cmp.Diff(want, commands); diff != "" {
		t.Errorf("cleanup commands (-want +got):\n%s", diff)
	}
}

func TestCloneStorageRefusesExistingDestination(t *testing.T) {
	fake := &execx.Fake{Responses: []execx.Response{
		{Result: execx.Result{Stdout: []byte("pin")}},
		{Result: execx.Result{Stdout: []byte(`[{"Name":"live_data","Type":"volume"}]`)}},
		{},
		{Result: execx.Result{Stdout: []byte(`[{"Name":"rehearse-x_data","Driver":"local","Scope":"local"}]`)}},
	}}
	storage := NewCloneStorage(fake, "rehearse-x")
	err := storage.Copy(t.Context(), []CloneVolume{{Key: "data", Name: "live_data", Container: "original"}})
	if err == nil || !strings.Contains(err.Error(), "is not owned by this rehearsal") || len(fake.Calls) != 4 {
		t.Fatalf("error = %v, calls = %+v", err, fake.Calls)
	}
}
