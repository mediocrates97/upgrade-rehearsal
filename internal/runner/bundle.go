// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v4"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type snapshotter interface {
	Snapshot(context.Context) ([]byte, error)
}

type namedSnapshotter interface {
	SnapshotFileName() string
}

// CollectFailure captures diagnostics while the target still exists. It
// returns the bundle directory even when one diagnostic cannot be captured.
func CollectFailure(ctx context.Context, outDir string, result PathResult, m *manifest.Manifest, instance target.Target, redactor *Redactor) (string, error) {
	if redactor == nil {
		redactor = NewRedactor(m, os.Environ())
	}
	dir := filepath.Join(outDir, result.ID)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create failure bundle: %w", err)
	}
	var problems []error
	if instance != nil {
		var logs bytes.Buffer
		if err := instance.Logs(ctx, &logs); err != nil {
			problems = append(problems, fmt.Errorf("capture logs: %w", err))
		}
		if err := writeBundleFile(dir, "logs.txt", logs.Bytes(), redactor); err != nil {
			problems = append(problems, err)
		}
	}
	if snapshot, ok := instance.(snapshotter); ok {
		status, err := snapshot.Snapshot(ctx)
		if err != nil {
			problems = append(problems, fmt.Errorf("capture target status: %w", err))
		}
		name := "compose-ps.txt"
		if named, ok := instance.(namedSnapshotter); ok {
			name = named.SnapshotFileName()
		}
		if err := writeBundleFile(dir, name, status, redactor); err != nil {
			problems = append(problems, err)
		}
	}
	resolved, err := yaml.Marshal(m)
	if err != nil {
		problems = append(problems, fmt.Errorf("encode resolved manifest: %w", err))
	} else {
		var document any
		if err := yaml.Load(resolved, &document); err != nil {
			problems = append(problems, fmt.Errorf("decode resolved manifest for redaction: %w", err))
		} else if cleaned, err := yaml.Marshal(redactDocument(document, redactor)); err != nil {
			problems = append(problems, fmt.Errorf("encode redacted manifest: %w", err))
		} else if err := writeBundleFile(dir, "resolved-manifest.yaml", cleaned, redactor); err != nil {
			problems = append(problems, err)
		}
	}
	if err := WriteTimeline(dir, result.Phases, redactor); err != nil {
		problems = append(problems, err)
	}
	for phaseIndex, phase := range result.Phases {
		for stepIndex, outcome := range phase.Steps {
			name := fmt.Sprintf("step-%02d-%02d.txt", phaseIndex, stepIndex)
			content := outcome.Name + "\n" + string(outcome.Status) + "\n" + outcome.Message + "\n" + outcome.Excerpt + "\n"
			if err := writeBundleFile(dir, name, []byte(content), redactor); err != nil {
				problems = append(problems, err)
			}
		}
	}
	return dir, errors.Join(problems...)
}

func redactDocument(value any, redactor *Redactor) any {
	switch typed := value.(type) {
	case string:
		return redactor.Clean(typed)
	case map[string]any:
		for key, item := range typed {
			typed[key] = redactDocument(item, redactor)
		}
	case []any:
		for i, item := range typed {
			typed[i] = redactDocument(item, redactor)
		}
	}
	return value
}

// WriteTimeline updates the bundle's timeline after teardown has completed.
func WriteTimeline(dir string, phases []PhaseResult, redactor *Redactor) error {
	var lines []string
	for _, phase := range phases {
		lines = append(lines, fmt.Sprintf("%s\t%s\t%d\t%s\t%s\t%s", phase.Name, phase.Version, phase.Hop, phase.Status, phase.Duration, phase.Message))
	}
	return writeBundleFile(dir, "timeline.tsv", []byte(strings.Join(lines, "\n")+"\n"), redactor)
}

func writeBundleFile(dir, name string, data []byte, redactor *Redactor) error {
	data = []byte(redactor.Clean(string(data)))
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		return fmt.Errorf("write bundle %s: %w", name, err)
	}
	return nil
}
