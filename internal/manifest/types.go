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
	APIVersion string   `yaml:"apiVersion"`
	Kind       string   `yaml:"kind"`
	Metadata   Metadata `yaml:"metadata"`
	Versions   []string `yaml:"versions"`
	Target     Target   `yaml:"target"`
	Paths      Paths    `yaml:"paths"`
	Health     Health   `yaml:"health"`
	Seed       []Step   `yaml:"seed"`
	Hooks      Hooks    `yaml:"hooks"`
	Assertions []Step   `yaml:"assertions"`
	Timeouts   Timeouts `yaml:"timeouts"`
	Redact     []string `yaml:"redact"`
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
	File       string `yaml:"file"`
	VersionEnv string `yaml:"versionEnv"`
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
	Name string `yaml:"name"`
	HTTP *HTTP  `yaml:"http"`
	Exec *Exec  `yaml:"exec"`
	SQL  *SQL   `yaml:"sql"`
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
	Service  string            `yaml:"service"`
	User     string            `yaml:"user"`
	Database string            `yaml:"database"`
	File     string            `yaml:"file"`
	Query    string            `yaml:"query"`
	Expect   string            `yaml:"expect"`
	Env      map[string]string `yaml:"env"`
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
