// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v4"
)

func TestPublishedSchema(t *testing.T) {
	data, err := os.ReadFile("../../schemas/rehearsal.v1alpha1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var definition any
	if err := json.Unmarshal(data, &definition); err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	const resource = "https://example.test/rehearsal.schema.json"
	if err := compiler.AddResource(resource, definition); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(resource)
	if err != nil {
		t.Fatal(err)
	}
	valid, err := filepath.Glob("testdata/valid/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range valid {
		if filepath.Base(path) == "compose.yaml" {
			continue // This is support data, not a rehearsal manifest.
		}
		t.Run("valid/"+filepath.Base(path), func(t *testing.T) {
			if err := schema.Validate(yamlFixture(t, path)); err != nil {
				t.Errorf("schema rejected valid manifest: %v", err)
			}
		})
	}
	// These fixtures have structural defects that an editor can detect.
	invalid := []string{"bad-duration.yaml", "http-fields.yaml", "no-versions.yaml", "semantic.yaml", "unknown-field.yaml"}
	for _, name := range invalid {
		t.Run("invalid/"+name, func(t *testing.T) {
			if err := schema.Validate(yamlFixture(t, filepath.Join("testdata/invalid", name))); err == nil {
				t.Error("schema accepted structurally invalid manifest")
			}
		})
	}
	// Helm is structurally reserved but rejected by runtime validation.
	if err := schema.Validate(yamlFixture(t, "testdata/invalid/helm-unsupported.yaml")); err != nil {
		t.Errorf("schema rejected reserved Helm shape: %v", err)
	}
}

func yamlFixture(t *testing.T, path string) any {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // Paths come from fixed local test fixtures.
	if err != nil {
		t.Fatal(err)
	}
	var value any
	if err := yaml.Load(data, &value); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var document any
	if err := json.Unmarshal(encoded, &document); err != nil {
		t.Fatal(err)
	}
	return document
}
