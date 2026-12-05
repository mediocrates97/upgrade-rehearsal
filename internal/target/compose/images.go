// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package compose

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

const imageInspectFormat = `{"service":{{json (index .Config.Labels "com.docker.compose.service")}},"container":{{json .Name}},"reference":{{json .Config.Image}},"id":{{json .Image}},"manifest":{{json (index . "ImageManifestDescriptor")}},"state":{{json .State.Status}}}`

// Images reads image identities from the project's actual containers.
func (c *Compose) Images(ctx context.Context) ([]target.Image, error) {
	listed, err := c.run(ctx, nil, "ps", "--all", "--quiet")
	if err != nil {
		return nil, err
	}
	ids := strings.Fields(string(listed.Stdout))
	if len(ids) == 0 {
		return nil, nil
	}
	args := append([]string{"container", "inspect", "--format", imageInspectFormat, "--"}, ids...)
	inspected, err := c.runner.Run(ctx, execx.Cmd{Program: "docker", Args: args, Dir: c.config.ManifestDir, Env: c.environment(c.lastVersion)})
	if err != nil {
		return nil, fmt.Errorf("inspect compose containers: %w", err)
	}
	if inspected.ExitCode != 0 {
		return nil, fmt.Errorf("docker container inspect exited %d", inspected.ExitCode)
	}
	var images []target.Image
	var problems []error
	digests := make(map[string][]string)
	for line := range strings.SplitSeq(strings.TrimSpace(string(inspected.Stdout)), "\n") {
		var entry struct {
			Service   string `json:"service"`
			Container string `json:"container"`
			Reference string `json:"reference"`
			ID        string `json:"id"`
			State     string `json:"state"`
			Manifest  struct {
				Digest string `json:"digest"`
			} `json:"manifest"`
		}
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return images, fmt.Errorf("decode docker container image: %w", err)
		}
		if entry.State == "created" || entry.ID == "" || entry.Service == "" {
			continue
		}
		image := target.ImageFromReference(entry.Service, strings.TrimPrefix(entry.Container, "/"), entry.Reference, entry.ID)
		if entry.Manifest.Digest != "" {
			image.Digest = entry.Manifest.Digest
		}
		if image.Digest == "" {
			refs, seen := digests[entry.ID]
			if !seen {
				refs, err = c.repositoryDigests(ctx, entry.ID)
				digests[entry.ID] = refs
				if err != nil {
					problems = append(problems, err)
				}
			}
			image.Digest = matchingDigest(image.Name, refs)
		}
		images = append(images, image)
	}
	return images, errors.Join(problems...)
}

func (c *Compose) repositoryDigests(ctx context.Context, imageID string) ([]string, error) {
	args := []string{"image", "inspect", "--format", `{{json .RepoDigests}}`, "--", imageID}
	got, err := c.runner.Run(ctx, execx.Cmd{Program: "docker", Args: args, Dir: c.config.ManifestDir, Env: c.environment(c.lastVersion)})
	if err != nil {
		return nil, fmt.Errorf("inspect image digests: %w", err)
	}
	if got.ExitCode != 0 {
		return nil, fmt.Errorf("docker image inspect exited %d", got.ExitCode)
	}
	var refs []string
	if err := json.Unmarshal(got.Stdout, &refs); err != nil {
		return nil, fmt.Errorf("decode image digests: %w", err)
	}
	return refs, nil
}

func matchingDigest(repository string, refs []string) string {
	canonical := func(name string) string {
		name = strings.TrimPrefix(strings.TrimPrefix(name, "index.docker.io/"), "docker.io/")
		return strings.TrimPrefix(name, "library/")
	}
	var digest string
	for _, ref := range refs {
		name, value, ok := strings.Cut(ref, "@")
		if !ok || canonical(name) != canonical(repository) {
			continue
		}
		if digest != "" && digest != value {
			return "" // The runtime did not identify which manifest was used.
		}
		digest = value
	}
	return digest
}
