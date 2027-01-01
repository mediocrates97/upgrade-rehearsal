// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package compose

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
)

const cloneContainerFormat = `{"id":{{json .Id}},"project":{{json (index .Config.Labels "com.docker.compose.project")}},"service":{{json (index .Config.Labels "com.docker.compose.service")}},"oneOff":{{json (index .Config.Labels "com.docker.compose.oneoff")}},"running":{{json .State.Running}},"mounts":{{json .Mounts}}}`

// CloneVolume identifies a source volume and its logical Compose key.
type CloneVolume struct {
	Key       string
	Name      string
	Container string
}

type sourceContainer struct {
	ID      string
	Project string
	Service string
	OneOff  string
	Running bool
	Mounts  []struct {
		Type        string
		Name        string
		Destination string
	}
}

type dockerVolume struct {
	Name    string
	Driver  string
	Scope   string
	Labels  map[string]string
	Options map[string]string
}

// DiscoverCloneVolumes reads the named local volumes of a running Compose
// project. It issues no Docker commands that change project state.
func DiscoverCloneVolumes(ctx context.Context, runner execx.Runner, project string) ([]CloneVolume, error) {
	if runner == nil {
		return nil, fmt.Errorf("clone source: provide a Docker runner")
	}
	if valid, _ := regexp.MatchString(`^[a-z0-9][a-z0-9_-]*$`, project); !valid {
		return nil, fmt.Errorf("clone source: invalid Compose project name %q", project)
	}
	list, err := cloneDocker(ctx, runner, "container", "ls", "--all", "--quiet", "--no-trunc",
		"--filter", "label=com.docker.compose.project="+project)
	if err != nil {
		return nil, err
	}
	ids := strings.Fields(string(list))
	if len(ids) == 0 {
		return nil, fmt.Errorf("clone source %q: no Compose containers found", project)
	}
	args := append([]string{"container", "inspect", "--format", cloneContainerFormat, "--"}, ids...)
	raw, err := cloneDocker(ctx, runner, args...)
	if err != nil {
		return nil, err
	}
	holders := make(map[string]string)
	seen := make(map[string]bool)
	running := false
	for line := range strings.SplitSeq(strings.TrimSpace(string(raw)), "\n") {
		var container sourceContainer
		if err := json.Unmarshal([]byte(line), &container); err != nil {
			return nil, fmt.Errorf("decode clone source container: %w", err)
		}
		if container.Project != project || container.Service == "" || !slices.Contains(ids, container.ID) || seen[container.ID] {
			return nil, fmt.Errorf("clone source %q: container has unexpected Compose labels", project)
		}
		seen[container.ID] = true
		if strings.EqualFold(container.OneOff, "true") {
			continue
		}
		running = running || container.Running
		for _, mount := range container.Mounts {
			switch mount.Type {
			case "tmpfs":
				continue // Ephemeral storage has no volume to copy.
			case "volume":
				if validDockerVolumeName(mount.Name) {
					holders[mount.Name] = container.ID
					continue
				}
			}
			return nil, fmt.Errorf("clone source service %q: unsupported %s mount at %q", container.Service, mount.Type, mount.Destination)
		}
	}
	if len(seen) != len(ids) {
		return nil, fmt.Errorf("clone source %q: incomplete container inspection", project)
	}
	if !running {
		return nil, fmt.Errorf("clone source %q: no running Compose services found", project)
	}
	if len(holders) == 0 {
		return nil, fmt.Errorf("clone source %q: no named volumes found", project)
	}
	return inspectCloneVolumes(ctx, runner, project, holders)
}

func inspectCloneVolumes(ctx context.Context, runner execx.Runner, project string, holders map[string]string) ([]CloneVolume, error) {
	names := slices.Sorted(maps.Keys(holders))
	raw, err := cloneDocker(ctx, runner, append([]string{"volume", "inspect", "--"}, names...)...)
	if err != nil {
		return nil, err
	}
	var volumes []dockerVolume
	if err := json.Unmarshal(raw, &volumes); err != nil {
		return nil, fmt.Errorf("decode clone source volumes: %w", err)
	}
	if len(volumes) != len(names) {
		return nil, fmt.Errorf("clone source %q: incomplete volume inspection", project)
	}
	seenNames := make(map[string]bool, len(names))
	seenKeys := make(map[string]bool, len(names))
	result := make([]CloneVolume, 0, len(names))
	for _, volume := range volumes {
		key := volume.Labels["com.docker.compose.volume"]
		if holders[volume.Name] == "" || seenNames[volume.Name] ||
			volume.Labels["com.docker.compose.project"] != project || !validDockerVolumeName(key) {
			return nil, fmt.Errorf("clone volume %q: expected a named volume owned by Compose project %q", volume.Name, project)
		}
		if volume.Driver != "local" || volume.Scope != "local" || len(volume.Options) != 0 {
			return nil, fmt.Errorf("clone volume %q: expected a local volume without driver options", volume.Name)
		}
		if seenKeys[key] {
			return nil, fmt.Errorf("clone source %q: multiple volumes use Compose key %q", project, key)
		}
		seenNames[volume.Name], seenKeys[key] = true, true
		result = append(result, CloneVolume{Key: key, Name: volume.Name, Container: holders[volume.Name]})
	}
	slices.SortFunc(result, func(a, b CloneVolume) int { return strings.Compare(a.Key, b.Key) })
	return result, nil
}

func validDockerVolumeName(name string) bool {
	valid, _ := regexp.MatchString(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`, name)
	return valid
}

func cloneDocker(ctx context.Context, runner execx.Runner, args ...string) ([]byte, error) {
	operation := "docker " + strings.Join(args[:2], " ")
	result, err := runner.Run(ctx, execx.Cmd{Program: "docker", Args: args})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	if result.ExitCode != 0 {
		return nil, fmt.Errorf("%s exited %d", operation, result.ExitCode)
	}
	if result.StdoutTruncated {
		return nil, fmt.Errorf("%s: output exceeded the capture limit", operation)
	}
	return result.Stdout, nil
}
