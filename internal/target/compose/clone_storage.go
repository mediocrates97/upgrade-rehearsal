// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package compose

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
)

const (
	cloneOwnerLabel = "io.rehearse.clone"
	cloneImage      = "busybox:1.36"
)

// CloneStorage manages the copied volumes and temporary containers of one path.
type CloneStorage struct {
	runner    execx.Runner
	project   string
	owner     string
	attempted bool
}

// NewCloneStorage creates an ownership token for a fresh rehearsal project.
func NewCloneStorage(runner execx.Runner, project string) *CloneStorage {
	return &CloneStorage{runner: runner, project: project, owner: rand.Text()}
}

// Copy populates fresh project volumes. The caller must call Cleanup even
// after cancellation or a partial copy.
func (s *CloneStorage) Copy(ctx context.Context, volumes []CloneVolume) error {
	if s.attempted {
		return fmt.Errorf("clone storage already used for project %q", s.project)
	}
	if s.runner == nil || !strings.HasPrefix(s.project, "rehearse-") || !validDockerVolumeName(s.project) {
		return fmt.Errorf("clone storage needs a fresh rehearsal project and a Docker runner")
	}
	sources := make(map[string]bool, len(volumes))
	keys := make(map[string]bool, len(volumes))
	for _, volume := range volumes {
		if !validDockerVolumeName(volume.Name) || !validDockerVolumeName(volume.Key) ||
			!validDockerVolumeName(volume.Container) || keys[volume.Key] {
			return fmt.Errorf("invalid clone source volume %q", volume.Name)
		}
		sources[volume.Name], keys[volume.Key] = true, true
	}
	for _, volume := range volumes {
		if sources[s.project+"_"+volume.Key] {
			return fmt.Errorf("clone volume %q would reuse a source volume", volume.Key)
		}
	}
	s.attempted = true
	for _, volume := range volumes {
		if err := s.copyVolume(ctx, volume); err != nil {
			return fmt.Errorf("copy clone volume %q: %w", volume.Key, err)
		}
	}
	return nil
}

func (s *CloneStorage) copyVolume(ctx context.Context, source CloneVolume) error {
	// The stopped helper takes a reference to the existing source mount.
	// A named --mount alone could recreate a volume removed during discovery.
	raw, err := cloneDocker(ctx, s.runner, "container", "create", "--network", "none", "--read-only",
		"--label", s.label(), "--volumes-from", source.Container+":ro", cloneImage, "true")
	if err != nil {
		return err
	}
	pin := strings.TrimSpace(string(raw))
	if !validDockerVolumeName(pin) {
		return fmt.Errorf("invalid Docker reference holder ID")
	}
	if err := s.checkSourceMount(ctx, pin, source.Name); err != nil {
		return err
	}
	destination := s.project + "_" + source.Key
	if err := s.createVolume(ctx, destination, source.Key); err != nil {
		return err
	}
	_, err = cloneDocker(ctx, s.runner, "container", "run", "--rm", "--network", "none", "--read-only",
		"--label", s.label(), "--security-opt", "no-new-privileges",
		"--cap-drop", "ALL", "--cap-add", "CHOWN", "--cap-add", "DAC_OVERRIDE", "--cap-add", "FOWNER", "--cap-add", "FSETID",
		"--mount", "type=volume,source="+source.Name+",target=/source,readonly,volume-nocopy",
		"--mount", "type=volume,source="+destination+",target=/destination,volume-nocopy",
		cloneImage, "cp", "-a", "/source/.", "/destination/")
	if err != nil {
		return err
	}
	_, err = cloneDocker(ctx, s.runner, "container", "rm", "--", pin)
	return err
}

func (s *CloneStorage) checkSourceMount(ctx context.Context, pin, source string) error {
	raw, err := cloneDocker(ctx, s.runner, "container", "inspect", "--format", "{{json .Mounts}}", "--", pin)
	if err != nil {
		return err
	}
	var mounts []struct {
		Name string
		Type string
		RW   bool
	}
	if err := json.Unmarshal(raw, &mounts); err != nil {
		return fmt.Errorf("decode source reference holder mounts: %w", err)
	}
	for _, mount := range mounts {
		if mount.Name == source && mount.Type == "volume" && !mount.RW {
			return nil
		}
	}
	return fmt.Errorf("source volume %q has no read-only reference", source)
}

func (s *CloneStorage) createVolume(ctx context.Context, name, key string) error {
	if _, err := cloneDocker(ctx, s.runner, "volume", "create", "--driver", "local",
		"--label", s.label(), "--label", "com.docker.compose.project="+s.project,
		"--label", "com.docker.compose.volume="+key, "--", name); err != nil {
		return err
	}
	// Docker volume create succeeds when a volume with that name already exists.
	raw, err := cloneDocker(ctx, s.runner, "volume", "inspect", "--", name)
	if err != nil {
		return err
	}
	var volumes []dockerVolume
	if err := json.Unmarshal(raw, &volumes); err != nil {
		return fmt.Errorf("decode clone destination volume: %w", err)
	}
	if len(volumes) != 1 || volumes[0].Name != name || volumes[0].Driver != "local" ||
		volumes[0].Scope != "local" || len(volumes[0].Options) != 0 ||
		volumes[0].Labels[cloneOwnerLabel] != s.owner {
		return fmt.Errorf("destination volume %q is not owned by this rehearsal", name)
	}
	return nil
}

func (s *CloneStorage) label() string {
	return cloneOwnerLabel + "=" + s.owner
}

// Cleanup removes only resources with this path's ownership token.
func (s *CloneStorage) Cleanup(ctx context.Context) error {
	if !s.attempted {
		return nil
	}
	return errors.Join(
		s.removeOwned(ctx, "container", "--all", "--no-trunc"),
		s.removeOwned(ctx, "volume"),
	)
}

func (s *CloneStorage) removeOwned(ctx context.Context, kind string, listFlags ...string) error {
	args := append([]string{kind, "ls", "--quiet", "--filter", "label=" + s.label()}, listFlags...)
	raw, err := cloneDocker(ctx, s.runner, args...)
	if err != nil {
		return err
	}
	names := strings.Fields(string(raw))
	if len(names) == 0 {
		return nil
	}
	for _, name := range names {
		if !validDockerVolumeName(name) || (kind == "volume" && !strings.HasPrefix(name, s.project+"_")) {
			return fmt.Errorf("unexpected owned %s identifier %q", kind, name)
		}
	}
	remove := []string{kind, "rm"}
	if kind == "container" {
		remove = append(remove, "--force")
	}
	_, err = cloneDocker(ctx, s.runner, append(append(remove, "--"), names...)...)
	return err
}
