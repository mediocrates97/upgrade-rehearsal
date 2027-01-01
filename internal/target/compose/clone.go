// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package compose

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// CloneConfig identifies the source project and the versions on the clone path.
type CloneConfig struct {
	Source   string
	Versions []string
}

type cloneState struct {
	dir     string
	files   map[string]string
	storage *CloneStorage
}

func (c *Compose) prepareClone(ctx context.Context, from string) error {
	config := c.config.Clone
	if c.clone != nil || config.Source == c.project || len(config.Versions) == 0 || config.Versions[0] != from {
		return fmt.Errorf("clone needs a distinct source and one path starting at %q", from)
	}
	for _, version := range config.Versions {
		for _, setting := range c.environment(version) {
			key, _, _ := strings.Cut(setting, "=")
			if strings.HasPrefix(key, "DOCKER_") || strings.HasPrefix(key, "COMPOSE_") ||
				slices.Contains([]string{"PATH", "HOME", "XDG_CONFIG_HOME", "LD_PRELOAD", "LD_LIBRARY_PATH"}, key) ||
				strings.HasPrefix(key, "DYLD_") {
				return fmt.Errorf("clone Compose environment cannot override %q", key)
			}
		}
	}
	volumes, err := DiscoverCloneVolumes(ctx, c.runner, config.Source)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "rehearse-compose-clone-")
	if err != nil {
		return fmt.Errorf("create private clone configuration directory: %w", err)
	}
	state := &cloneState{dir: dir, storage: NewCloneStorage(c.runner, c.project)}
	c.clone = state
	files := make(map[string]string, len(config.Versions))
	for i, version := range config.Versions {
		result, err := c.runVersion(ctx, version, "config", "--format", "json")
		if err != nil {
			return err
		}
		if result.StdoutTruncated {
			return fmt.Errorf("clone Compose configuration output exceeded the capture limit")
		}
		data, err := freezeCloneModel(result.Stdout, c.project, volumes)
		if err != nil {
			return fmt.Errorf("clone Compose version %q: %w", version, err)
		}
		file := filepath.Join(dir, fmt.Sprintf("%d.json", i))
		if err := os.WriteFile(file, data, 0o600); err != nil {
			return fmt.Errorf("write private clone configuration: %w", err)
		}
		files[version] = file
	}
	state.files = files
	return state.storage.Copy(ctx, volumes)
}

func (s *cloneState) removeFiles() error {
	if err := os.RemoveAll(s.dir); err != nil {
		return fmt.Errorf("remove private clone configuration: %w", err)
	}
	return nil
}

type cloneModel struct {
	Name     string                    `json:"name"`
	Services map[string]map[string]any `json:"services"`
	Networks map[string]cloneNetwork   `json:"networks"`
	Volumes  map[string]struct {
		Name string `json:"name"`
	} `json:"volumes"`
}

type cloneNetwork struct {
	Name       string            `json:"name"`
	Driver     string            `json:"driver,omitempty"`
	Internal   bool              `json:"internal"`
	DriverOpts map[string]string `json:"driver_opts,omitempty"`
}

func freezeCloneModel(raw []byte, project string, volumes []CloneVolume) ([]byte, error) {
	var model cloneModel
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&model); err != nil {
		return nil, fmt.Errorf("decode isolated Compose configuration: %w", err)
	}
	if model.Name != project || len(model.Services) == 0 || len(model.Networks) == 0 {
		return nil, fmt.Errorf("expected services and private networks in project %q", project)
	}
	for key, volume := range model.Volumes {
		if !validDockerVolumeName(key) || volume.Name != project+"_"+key {
			return nil, fmt.Errorf("volume %q must use its project-scoped name", key)
		}
	}
	for key, network := range model.Networks {
		if !validDockerVolumeName(key) || network.Name != project+"_"+key ||
			(network.Driver != "" && network.Driver != "bridge") || len(network.DriverOpts) != 0 {
			return nil, fmt.Errorf("network %q must use a project-scoped bridge without driver options", key)
		}
		network.Driver = "bridge"
		network.Internal = true
		network.DriverOpts = map[string]string{"com.docker.network.bridge.gateway_mode_ipv4": "isolated"}
		model.Networks[key] = network
	}
	mounted := make(map[string]bool)
	for name, service := range model.Services {
		if err := checkCloneService(service, mounted); err != nil {
			return nil, fmt.Errorf("service %q: %w", name, err)
		}
		escapeCloneValue(service)
	}
	for _, volume := range volumes {
		if _, ok := model.Volumes[volume.Key]; !ok || !mounted[volume.Key] {
			return nil, fmt.Errorf("source volume %q must be mounted in every clone version", volume.Key)
		}
	}
	return json.Marshal(model)
}

func checkCloneService(service map[string]any, mounted map[string]bool) error {
	allowed := strings.Fields("image command entrypoint environment depends_on healthcheck networks volumes " +
		"restart stop_grace_period stop_signal user working_dir init hostname platform pull_policy expose read_only tmpfs")
	for key := range service {
		if !slices.Contains(allowed, key) {
			return fmt.Errorf("option %q is unsupported in clone mode", key)
		}
	}
	if image, _ := service["image"].(string); image == "" {
		return fmt.Errorf("an explicit image is required in clone mode")
	}
	mounts, _ := service["volumes"].([]any)
	for _, raw := range mounts {
		mount, _ := raw.(map[string]any)
		source, _ := mount["source"].(string)
		if mount["type"] != "volume" || source == "" {
			return fmt.Errorf("clone mode requires named volume mounts")
		}
		mounted[source] = true
	}
	return nil
}

// Compose interpolates the frozen model a second time when it reads the file.
// Escape literal dollars in values so no setting can change after validation.
func escapeCloneValue(value any) any {
	switch value := value.(type) {
	case string:
		return strings.ReplaceAll(value, "$", "$$")
	case map[string]any:
		for key, child := range value {
			value[key] = escapeCloneValue(child)
		}
	case []any:
		for i, child := range value {
			value[i] = escapeCloneValue(child)
		}
	}
	return value
}
