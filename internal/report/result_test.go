// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
	"github.com/mediocrates97/upgrade-rehearsal/internal/step"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

func fixedResult() Result {
	m := &manifest.Manifest{Metadata: manifest.Metadata{Name: "sample app"}, Target: manifest.Target{Type: "compose"}, Paths: manifest.Paths{Strategy: "direct", RequiredStops: []string{"1.5"}}, Versions: []manifest.Version{{Name: "1"}, {Name: "1.5"}, {Name: "2"}}}
	planned := []plan.Path{{ID: "path-0-2", From: "1", To: "2", Hops: []string{"1.5", "2"}}, {ID: "path-1-2", From: "1.5", To: "2", Hops: []string{"2"}}}
	outcomes := []runner.PathResult{{ID: "path-1-2", From: "1.5", To: "2", Status: runner.Passed}, {ID: "path-0-2", From: "1", To: "2", Status: runner.Failed, FailurePhase: "assertions", FailureHop: 2, FailureStep: "row count", Message: "expected 3, got 2", BundleDir: "out/path-0-2", Phases: []runner.PhaseResult{{Name: "assertions", Version: "2", Hop: 2, Status: runner.Failed, Duration: time.Second, Steps: []step.Outcome{{Name: "row count", Status: step.Failed, Duration: time.Millisecond, Message: "expected 3, got 2", Excerpt: "2"}}}}}}
	instant := time.Date(2026, time.December, 5, 12, 0, 0, 0, time.UTC)
	return New(m, planned, outcomes, "v0.1.0", strings.Repeat("a", 64), instant, instant.Add(time.Minute), nil)
}

func TestJSONIsStableAndOrdered(t *testing.T) {
	result := fixedResult()
	first, err := JSON(result)
	if err != nil {
		t.Fatal(err)
	}
	second, err := JSON(result)
	if err != nil || !bytes.Equal(first, second) {
		t.Errorf("JSON differs across renders: %v", err)
	}
	if result.Paths[0].ID != "path-0-2" || !strings.Contains(string(first), `"stops": [`) || !strings.Contains(string(first), `"state": "failed"`) {
		t.Errorf("unexpected path ordering or fields: %s", first)
	}
	result.ReportVersion = 99
	if _, err := JSON(result); err == nil {
		t.Error("unknown reportVersion was accepted")
	}
}

func TestJSONConformsToPublishedSchema(t *testing.T) {
	schemaBytes, err := os.ReadFile("../../schemas/result.v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var definition any
	if err := json.Unmarshal(schemaBytes, &definition); err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	const resource = "https://example.test/result.schema.json"
	if err := compiler.AddResource(resource, definition); err != nil {
		t.Fatal(err)
	}
	schema, err := compiler.Compile(resource)
	if err != nil {
		t.Fatal(err)
	}
	result := fixedResult()
	result.Scenario.Variants = []string{"postgres"}
	result.Paths[0].Variant = "postgres"
	result.Paths[0].History = []string{"0.5"}
	result.Paths[0].Phases[0].History = true
	downtime := 2 * time.Second
	result.Paths[0].Phases[0].Downtime = &downtime
	result.Paths[0].Phases[0].Steps[0].Attempts = 3
	result.Paths[0].Phases[0].Images = []target.Image{{Service: "db", Container: "db-1", Name: "postgres", Tag: "17", Digest: "sha256:manifest", ImageID: "sha256:id"}}
	data, err := JSON(result)
	if err != nil {
		t.Fatal(err)
	}
	var document any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(document); err != nil {
		t.Errorf("written result violates schema: %v", err)
	}
	if !strings.Contains(string(data), `"attempts": 3`) {
		t.Error("written result is missing the retry attempt count")
	}
	if html, err := HTML(result); err != nil || !strings.Contains(string(html), "postgres:17@sha256:manifest") || !strings.Contains(string(html), "Runtime ID: <code>sha256:id</code>") {
		t.Errorf("HTML missing image evidence, err = %v", err)
	}
}

func TestDecodeRejectsUnknownVersion(t *testing.T) {
	if _, err := Decode([]byte(`{"reportVersion":42}`)); err == nil || !strings.Contains(err.Error(), "reportVersion 42 is not supported") {
		t.Errorf("Decode() error = %v", err)
	}
}
