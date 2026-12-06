// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package manifest loads and validates rehearsal/v1alpha1 scenarios.
package manifest

import (
	"fmt"
	"time"

	"go.yaml.in/yaml/v4"
)

// Manifest is a rehearsal/v1alpha1 scenario.
type Manifest struct {
	APIVersion string    `yaml:"apiVersion"`
	Kind       string    `yaml:"kind"`
	Metadata   Metadata  `yaml:"metadata"`
	Versions   []Version `yaml:"versions"`
	Variants   []Variant `yaml:"variants"`
	Target     Target    `yaml:"target"`
	Paths      Paths     `yaml:"paths"`
	Health     Health    `yaml:"health"`
	Seed       []Step    `yaml:"seed"`
	Hooks      Hooks     `yaml:"hooks"`
	Assertions []Step    `yaml:"assertions"`
	Timeouts   Timeouts  `yaml:"timeouts"`
	Redact     []string  `yaml:"redact"`
}

// Variant names Compose file layers and environment overrides for one matrix dimension.
type Variant struct {
	Name    string            `yaml:"name"`
	Compose *VariantCompose   `yaml:"compose,omitempty"`
	Env     map[string]string `yaml:"env,omitempty"`
}

// VariantCompose adds Compose files after the selected version's file.
type VariantCompose struct {
	Files []string `yaml:"files"`
}

// Version is a version name with optional Compose deployment settings.
type Version struct {
	Name    string            `yaml:"name"`
	Compose *VersionCompose   `yaml:"compose,omitempty"`
	Env     map[string]string `yaml:"env,omitempty"`
}

// VersionCompose holds the Compose settings a version can replace.
type VersionCompose struct {
	File string `yaml:"file"`
}

// UnmarshalYAML reads a version name or a strict version object.
func (v *Version) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		return node.Load(&v.Name)
	}
	type versionFields Version
	return node.Load((*versionFields)(v), yaml.WithKnownFields(), yaml.WithUniqueKeys())
}

// MarshalYAML preserves the short form for versions without overrides.
func (v Version) MarshalYAML() (any, error) {
	if v.Compose == nil && len(v.Env) == 0 {
		return v.Name, nil
	}
	type versionFields Version
	return versionFields(v), nil
}

// VersionNames returns the ordered labels used by the planner and reports.
func (m *Manifest) VersionNames() []string {
	names := make([]string, len(m.Versions))
	for i, version := range m.Versions {
		names[i] = version.Name
	}
	return names
}

// Metadata names the rehearsal scenario.
type Metadata struct {
	Name string `yaml:"name"`
}

// Target selects one deployment backend.
type Target struct {
	Type    string         `yaml:"type"`
	Compose *ComposeTarget `yaml:"compose"`
	Helm    *HelmTarget    `yaml:"helm"`
}

// ComposeTarget describes a Docker Compose deployment.
type ComposeTarget struct {
	File       string            `yaml:"file"`
	VersionEnv string            `yaml:"versionEnv"`
	Env        map[string]string `yaml:"env,omitempty"`
}

// HelmTarget describes a Helm release in an isolated Kubernetes namespace.
type HelmTarget struct {
	KubeContext   string            `yaml:"kubeContext"`
	Release       string            `yaml:"release"`
	Chart         string            `yaml:"chart"`
	Repo          string            `yaml:"repo"`
	VersionMode   string            `yaml:"versionMode"`
	ImageTagValue string            `yaml:"imageTagValue"`
	Values        []string          `yaml:"values"`
	Set           map[string]string `yaml:"set"`
}

// Paths selects source versions and how they reach the target version.
type Paths struct {
	To            string   `yaml:"to"`
	From          From     `yaml:"from"`
	Strategy      string   `yaml:"strategy"`
	RequiredStops []string `yaml:"requiredStops"`
	History       []string `yaml:"history"`
}

// From selects source versions by one of last, all, or versions.
type From struct {
	Last     int      `yaml:"last"`
	All      bool     `yaml:"all"`
	Versions []string `yaml:"versions"`
}

// Health defines the gate after install and each upgrade hop.
type Health struct {
	Timeout *Duration `yaml:"timeout"`
	Checks  []Step    `yaml:"checks"`
}

// Hooks run around each upgrade hop.
type Hooks struct {
	BeforeUpgrade []Step `yaml:"beforeUpgrade"`
	AfterUpgrade  []Step `yaml:"afterUpgrade"`
}

// Step is one HTTP, command, or SQL action.
type Step struct {
	Name         string   `yaml:"name"`
	OnlyVariants []string `yaml:"onlyVariants,omitempty"`
	At           string   `yaml:"at,omitempty"`
	HTTP         *HTTP    `yaml:"http"`
	Exec         *Exec    `yaml:"exec"`
	SQL          *SQL     `yaml:"sql"`
	Retry        *Retry   `yaml:"retry,omitempty"`
}

// Retry repeats a step with a fixed wait and a total time budget.
type Retry struct {
	Timeout  Duration `yaml:"timeout"`
	Interval Duration `yaml:"interval"`
}

// HTTP describes a request and its expected response.
type HTTP struct {
	URL          string            `yaml:"url"`
	Via          *HTTPVia          `yaml:"via"`
	Status       int               `yaml:"status"`
	BodyContains string            `yaml:"bodyContains"`
	Method       string            `yaml:"method"`
	Headers      map[string]string `yaml:"headers"`
	Body         string            `yaml:"body"`
	Timeout      *Duration         `yaml:"timeout"`
	BodyMatches  string            `yaml:"bodyMatches"`
}

// HTTPVia selects a service and port reached through a target port-forward.
type HTTPVia struct {
	Service string `yaml:"service"`
	Port    int    `yaml:"port"`
}

// Exec describes a command in a target service.
type Exec struct {
	Service        string            `yaml:"service"`
	Command        []string          `yaml:"command"`
	ExitCode       int               `yaml:"exitCode"`
	StdoutContains string            `yaml:"stdoutContains"`
	StdoutEquals   string            `yaml:"stdoutEquals"`
	StdoutMatches  string            `yaml:"stdoutMatches"`
	StdinFile      string            `yaml:"stdinFile"`
	Env            map[string]string `yaml:"env"`
}

// SQL describes a statement or file run inside a database service.
type SQL struct {
	Engine   string            `yaml:"engine,omitempty"`
	Service  string            `yaml:"service"`
	User     string            `yaml:"user"`
	Database string            `yaml:"database"`
	File     string            `yaml:"file"`
	Query    string            `yaml:"query"`
	Expect   string            `yaml:"expect"`
	Env      map[string]string `yaml:"env"`
}

// EffectiveEngine returns the database engine name, defaulting to PostgreSQL.
func (s SQL) EffectiveEngine() string {
	if s.Engine == "" {
		return "postgres"
	}
	return s.Engine
}

// Timeouts bound each stage and the whole path.
type Timeouts struct {
	Install *Duration `yaml:"install"`
	Upgrade *Duration `yaml:"upgrade"`
	Path    *Duration `yaml:"path"`
}

// Duration holds a Go time.Duration decoded from a YAML duration string.
type Duration time.Duration

// UnmarshalYAML parses a Go duration string, such as 90s or 5m.
func (d *Duration) UnmarshalYAML(node *yaml.Node) error {
	var value string
	if err := node.Decode(&value); err != nil {
		return fmt.Errorf("duration must be a Go duration string: %w", err)
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fmt.Errorf("parse duration %q: %w", value, err)
	}
	*d = Duration(parsed)
	return nil
}
