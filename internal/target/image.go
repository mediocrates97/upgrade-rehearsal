// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package target

import (
	"context"
	"strings"
)

// Image records the image actually observed for one service container.
type Image struct {
	Service   string `json:"service"`
	Container string `json:"container"`
	Name      string `json:"name"`
	Tag       string `json:"tag,omitempty"`
	Digest    string `json:"digest,omitempty"`
	ImageID   string `json:"imageID"`
}

// ImageInspector is implemented by targets that can identify deployed images.
type ImageInspector interface {
	Images(ctx context.Context) ([]Image, error)
}

// ImageFromReference splits a runtime image reference into a name, tag and digest.
func ImageFromReference(service, container, reference, id string) Image {
	image := Image{Service: service, Container: container, Name: reference, ImageID: id}
	if strings.HasPrefix(reference, "sha256:") {
		return image
	}
	image.Name, image.Digest, _ = strings.Cut(reference, "@")
	if colon := strings.LastIndexByte(image.Name, ':'); colon > strings.LastIndexByte(image.Name, '/') {
		image.Name, image.Tag = image.Name[:colon], image.Name[colon+1:]
	} else if image.Digest == "" && image.Name != "" {
		image.Tag = "latest"
	}
	return image
}
