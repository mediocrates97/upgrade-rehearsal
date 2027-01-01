// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package compose

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
)

func TestDiscoverCloneVolumes(t *testing.T) {
	fake := &execx.Fake{Responses: []execx.Response{
		{Result: execx.Result{Stdout: []byte("abc\ndef\nghi\n")}},
		{Result: execx.Result{Stdout: []byte(
			`{"id":"abc","project":"live","service":"db","running":true,"mounts":[{"Type":"volume","Name":"live_data"},{"Type":"tmpfs"}]}
{"id":"def","project":"live","service":"app","running":false,"mounts":[{"Type":"volume","Name":"live_data"},{"Type":"volume","Name":"live_media"}]}
{"id":"ghi","project":"live","service":"task","running":true,"oneOff":"True","mounts":[{"Type":"bind"}]}`)}},
		{Result: execx.Result{Stdout: []byte(`[
{"Name":"live_media","Driver":"local","Scope":"local","Labels":{"com.docker.compose.project":"live","com.docker.compose.volume":"media"}},
{"Name":"live_data","Driver":"local","Scope":"local","Labels":{"com.docker.compose.project":"live","com.docker.compose.volume":"data"}}
]`)}},
	}}
	got, err := DiscoverCloneVolumes(t.Context(), fake, "live")
	if err != nil {
		t.Fatal(err)
	}
	want := []CloneVolume{{Key: "data", Name: "live_data", Container: "def"}, {Key: "media", Name: "live_media", Container: "def"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("volumes (-want +got):\n%s", diff)
	}
	wantCommands := []execx.Cmd{
		{Program: "docker", Args: []string{"container", "ls", "--all", "--quiet", "--no-trunc", "--filter", "label=com.docker.compose.project=live"}},
		{Program: "docker", Args: []string{"container", "inspect", "--format", cloneContainerFormat, "--", "abc", "def", "ghi"}},
		{Program: "docker", Args: []string{"volume", "inspect", "--", "live_data", "live_media"}},
	}
	if diff := cmp.Diff(wantCommands, fake.Calls); diff != "" {
		t.Errorf("calls (-want +got):\n%s", diff)
	}
}

func TestDiscoverCloneVolumesRefusesUnsupportedSources(t *testing.T) {
	const container = `{"id":"abc","project":"live","service":"db","running":true,"mounts":[{"Type":"volume","Name":"live_data"}]}`
	const volume = `[{"Name":"live_data","Driver":"local","Scope":"local","Labels":{"com.docker.compose.project":"live","com.docker.compose.volume":"data"}}]`
	for _, tc := range []struct {
		name, project, containers, volumes, want string
	}{
		{"invalid name", "--all", "", "", "invalid Compose project name"},
		{"bind mount", "live", strings.Replace(container, `"volume"`, `"bind"`, 1), "", "unsupported bind mount"},
		{"stopped project", "live", strings.Replace(container, "true", "false", 1), "", "no running Compose services"},
		{"incorrect container project", "live", strings.Replace(container, `"live"`, `"other"`, 1), "", "unexpected Compose labels"},
		{
			"anonymous or external volume", "live", strings.ReplaceAll(container, "live_data", "unowned_data"),
			`[{"Name":"unowned_data","Driver":"local","Scope":"local"}]`, "expected a named volume owned by",
		},
		{"bind-backed driver", "live", container, strings.Replace(volume, `"Scope":"local"`,
			`"Scope":"local","Options":{"type":"none","o":"bind"}`, 1), "without driver options"},
		{"incomplete volume inspection", "live", container, "[]", "incomplete volume inspection"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := &execx.Fake{Responses: []execx.Response{
				{Result: execx.Result{Stdout: []byte("abc\n")}},
				{Result: execx.Result{Stdout: []byte(tc.containers)}},
				{Result: execx.Result{Stdout: []byte(tc.volumes)}},
			}}
			got, err := DiscoverCloneVolumes(t.Context(), fake, tc.project)
			if got != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("volumes = %v, error = %v; want %q", got, err, tc.want)
			}
			if tc.project == "--all" && len(fake.Calls) != 0 {
				t.Errorf("invalid project ran Docker: %+v", fake.Calls)
			}
		})
	}
}

func TestDiscoverCloneVolumesPreservesReadError(t *testing.T) {
	cause := errors.New("docker unavailable")
	fake := &execx.Fake{Responses: []execx.Response{{Err: cause}}}
	if _, err := DiscoverCloneVolumes(t.Context(), fake, "live"); !errors.Is(err, cause) {
		t.Errorf("error = %v, want wrapped %v", err, cause)
	}
}
