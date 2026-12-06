// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

// Redactor masks selected environment values and URL user information.
type Redactor struct {
	values []string
	urls   *regexp.Regexp
}

// NewRedactor derives sensitive values from the manifest and process
// environment. environ uses os.Environ's NAME=value format.
func NewRedactor(m *manifest.Manifest, environ []string) *Redactor {
	r := &Redactor{urls: regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://[^\s/"'<>]+`)}
	if m == nil {
		return r
	}
	named := make(map[string]bool, len(m.Redact))
	for _, name := range m.Redact {
		named[strings.ToUpper(name)] = true
	}
	values := make(map[string]bool)
	add := func(name, value string) {
		upper := strings.ToUpper(name)
		if value != "" && (named[upper] || secretName(upper)) {
			values[value] = true
			// Assertion diagnostics quote user data with %q. Match the bytes
			// inside those quotes even if the secret is part of a larger value.
			quoted := strconv.Quote(value)
			values[quoted[1:len(quoted)-1]] = true
		}
	}
	for _, entry := range environ {
		name, value, ok := strings.Cut(entry, "=")
		if ok {
			add(name, value)
		}
	}
	if m.Target.Compose != nil {
		for name, value := range m.Target.Compose.Env {
			add(name, value)
		}
	}
	for _, version := range m.Versions {
		for name, value := range version.Env {
			add(name, value)
		}
	}
	for _, variant := range m.Variants {
		for name, value := range variant.Env {
			add(name, value)
		}
	}
	for _, steps := range [][]manifest.Step{m.Health.Checks, m.Seed, m.Hooks.BeforeUpgrade, m.Hooks.AfterUpgrade, m.Assertions} {
		for _, item := range steps {
			if item.Exec != nil {
				for name, value := range item.Exec.Env {
					add(name, value)
				}
			}
			if item.SQL != nil {
				for name, value := range item.SQL.Env {
					add(name, value)
				}
			}
			if item.HTTP != nil {
				for name, value := range item.HTTP.Headers {
					add(name, value)
				}
			}
		}
	}
	for value := range values {
		r.values = append(r.values, value)
	}
	sort.Slice(r.values, func(i, j int) bool { return len(r.values[i]) > len(r.values[j]) })
	return r
}

func secretName(name string) bool {
	if name == "MYSQL_PWD" {
		return true
	}
	for _, word := range []string{"PASSWORD", "SECRET", "TOKEN", "KEY"} {
		if strings.Contains(name, word) {
			return true
		}
	}
	return false
}

// Clean masks known sensitive values wherever they appear in text.
func (r *Redactor) Clean(value string) string {
	if r == nil {
		return value
	}
	for _, secret := range r.values {
		value = strings.ReplaceAll(value, secret, "[REDACTED]")
	}
	return r.urls.ReplaceAllStringFunc(value, func(raw string) string {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.User == nil {
			return raw
		}
		return strings.Replace(raw, parsed.User.String()+"@", "[REDACTED]@", 1)
	})
}

// RedactResult masks all printable text fields in a path result.
func (r *Redactor) RedactResult(result *PathResult) {
	if r == nil || result == nil {
		return
	}
	result.Message = r.Clean(result.Message)
	result.From = r.Clean(result.From)
	result.To = r.Clean(result.To)
	result.FailureStep = r.Clean(result.FailureStep)
	result.CollectionError = r.Clean(result.CollectionError)
	for i := range result.Phases {
		r.RedactPhase(&result.Phases[i])
	}
}

// RedactPhase masks phase and step messages before events or persistence.
func (r *Redactor) RedactPhase(phase *PhaseResult) {
	if r == nil || phase == nil {
		return
	}
	phase.Message = r.Clean(phase.Message)
	phase.Version = r.Clean(phase.Version)
	phase.ImageError = r.Clean(phase.ImageError)
	for i := range phase.Images {
		image := &phase.Images[i]
		image.Service, image.Container = r.Clean(image.Service), r.Clean(image.Container)
		image.Name, image.Tag = r.Clean(image.Name), r.Clean(image.Tag)
		image.Digest, image.ImageID = r.Clean(image.Digest), r.Clean(image.ImageID)
	}
	for i := range phase.Steps {
		phase.Steps[i].Name = r.Clean(phase.Steps[i].Name)
		phase.Steps[i].Message = r.Clean(phase.Steps[i].Message)
		phase.Steps[i].Excerpt = r.Clean(phase.Steps[i].Excerpt)
	}
}
