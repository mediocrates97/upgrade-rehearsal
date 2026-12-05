// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package helm

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

// Images reads the runtime image identities from pods in the path namespace.
func (h *Helm) Images(ctx context.Context) ([]target.Image, error) {
	if !h.created {
		return nil, nil
	}
	result, err := h.kubectl(ctx, nil, "get", "pods", "-o", "json")
	if err != nil {
		return nil, err
	}
	type imageStatus struct {
		Name  string `json:"name"`
		Image string `json:"image"`
		ID    string `json:"imageID"`
	}
	type imageSpec struct {
		Name  string `json:"name"`
		Image string `json:"image"`
	}
	var pods struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Spec struct {
				Containers []imageSpec `json:"containers"`
				Init       []imageSpec `json:"initContainers"`
				Ephemeral  []imageSpec `json:"ephemeralContainers"`
			} `json:"spec"`
			Status struct {
				Containers []imageStatus `json:"containerStatuses"`
				Init       []imageStatus `json:"initContainerStatuses"`
				Ephemeral  []imageStatus `json:"ephemeralContainerStatuses"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(result.Stdout, &pods); err != nil {
		return nil, fmt.Errorf("decode pod image status: %w", err)
	}
	var images []target.Image
	for _, pod := range pods.Items {
		refs := make(map[string]string)
		for _, spec := range slices.Concat(pod.Spec.Containers, pod.Spec.Init, pod.Spec.Ephemeral) {
			refs[spec.Name] = spec.Image
		}
		for _, list := range [][]imageStatus{pod.Status.Containers, pod.Status.Init, pod.Status.Ephemeral} {
			for _, status := range list {
				if status.ID == "" {
					continue
				}
				ref := refs[status.Name]
				if ref == "" {
					ref = status.Image
				}
				image := target.ImageFromReference(pod.Metadata.Name, status.Name, ref, status.ID)
				if _, digest, ok := strings.Cut(status.ID, "@"); ok {
					image.Digest = digest
				}
				images = append(images, image)
			}
		}
	}
	return images, nil
}
