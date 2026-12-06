// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package manifest

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Problem identifies one manifest field and explains how to fix it.
type Problem struct {
	Path    string
	Message string
}

// Error formats a problem for command-line diagnostics.
func (p Problem) Error() string { return p.Path + ": " + p.Message }

// Validate reports every semantic problem in a loaded manifest.
func (m *Manifest) Validate() []Problem {
	v := validator{positions: make(map[string]int), variantNames: make(map[string]bool)}
	if m.APIVersion != "rehearsal/v1alpha1" {
		v.add("apiVersion", "set to rehearsal/v1alpha1")
	}
	if m.Kind != "Rehearsal" {
		v.add("kind", "set to Rehearsal")
	}
	if strings.TrimSpace(m.Metadata.Name) == "" {
		v.add("metadata.name", "provide a scenario name")
	}
	v.versions(m)
	v.target(m.Target)
	v.variants(m)
	v.paths(m.Paths)
	v.duration("health.timeout", m.Health.Timeout)
	v.steps("health.checks", m.Health.Checks)
	v.steps("seed", m.Seed)
	v.steps("hooks.beforeUpgrade", m.Hooks.BeforeUpgrade)
	v.steps("hooks.afterUpgrade", m.Hooks.AfterUpgrade)
	v.steps("assertions", m.Assertions)
	v.duration("timeouts.install", m.Timeouts.Install)
	v.duration("timeouts.upgrade", m.Timeouts.Upgrade)
	v.duration("timeouts.path", m.Timeouts.Path)
	return v.problems
}

type validator struct {
	problems     []Problem
	positions    map[string]int
	variantNames map[string]bool
}

func (v *validator) variants(m *Manifest) {
	for i, variant := range m.Variants {
		path := fmt.Sprintf("variants[%d]", i)
		switch {
		case !validVariantName(variant.Name):
			v.add(path+".name", "use a lowercase name starting with a letter and containing only letters, digits, or hyphens")
		case v.variantNames[variant.Name]:
			v.add(path+".name", fmt.Sprintf("variant %q is repeated", variant.Name))
		default:
			v.variantNames[variant.Name] = true
		}
		if m.Target.Type != "compose" || m.Target.Compose == nil {
			v.add(path, "variants require a Compose target")
			continue
		}
		if variant.Compose != nil {
			if len(variant.Compose.Files) == 0 {
				v.add(path+".compose.files", "list at least one extra Compose file")
			}
			for j, file := range variant.Compose.Files {
				v.file(fmt.Sprintf("%s.compose.files[%d]", path, j), file)
			}
		}
		v.composeEnv(path+".env", m.Target.Compose.VersionEnv, variant.Env)
	}
}

func validVariantName(name string) bool {
	if name == "" || name[0] < 'a' || name[0] > 'z' {
		return false
	}
	for _, char := range name[1:] {
		if (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '-' {
			return false
		}
	}
	return true
}

func (v *validator) add(path, message string) {
	v.problems = append(v.problems, Problem{Path: path, Message: message})
}

func (v *validator) versions(m *Manifest) {
	if len(m.Versions) == 0 {
		v.add("versions", "list at least one version, oldest first")
	}
	for i, version := range m.Versions {
		path := fmt.Sprintf("versions[%d]", i)
		if strings.TrimSpace(version.Name) == "" {
			v.add(path, "provide a non-empty version")
		} else if first, exists := v.positions[version.Name]; exists {
			v.add(path, fmt.Sprintf("version %q duplicates versions[%d]; remove the duplicate", version.Name, first))
		} else {
			v.positions[version.Name] = i
		}
		if version.Compose == nil && len(version.Env) == 0 {
			continue
		}
		if m.Target.Type != "compose" || m.Target.Compose == nil {
			v.add(path, "use compose and env overrides with a Compose target")
			continue
		}
		if version.Compose != nil {
			if version.Compose.File == "" {
				v.add(path+".compose.file", "provide a Compose file path")
			} else {
				v.file(path+".compose.file", version.Compose.File)
			}
		}
		v.composeEnv(path+".env", m.Target.Compose.VersionEnv, version.Env)
	}
}

func (v *validator) target(target Target) {
	blocks := 0
	if target.Compose != nil {
		blocks++
	}
	if target.Helm != nil {
		blocks++
	}
	if blocks != 1 {
		v.add("target", "provide exactly one of compose or helm")
	}
	switch target.Type {
	case "compose":
		if target.Compose == nil {
			v.add("target.compose", "provide the compose block for target.type compose")
		} else {
			if target.Compose.File == "" {
				v.add("target.compose.file", "provide a Compose file path")
			} else {
				v.file("target.compose.file", target.Compose.File)
			}
			if target.Compose.VersionEnv == "" {
				v.add("target.compose.versionEnv", "provide the version environment variable name")
			} else if !validEnvName(target.Compose.VersionEnv) {
				v.add("target.compose.versionEnv", "use an environment variable name matching [A-Za-z_][A-Za-z0-9_]*")
			}
			v.composeEnv("target.compose.env", target.Compose.VersionEnv, target.Compose.Env)
		}
		if target.Helm != nil {
			v.add("target.helm", "remove the helm block when target.type is compose")
		}
	case "helm":
		if target.Helm == nil {
			v.add("target.helm", "provide the helm block for target.type helm")
		} else {
			v.helm(target.Helm)
		}
		if target.Compose != nil {
			v.add("target.compose", "remove the compose block when target.type is helm")
		}
	default:
		v.add("target.type", "choose compose or helm")
	}
}

func (v *validator) composeEnv(path, versionEnv string, env map[string]string) {
	for _, name := range slices.Sorted(maps.Keys(env)) {
		switch {
		case !validEnvName(name):
			v.add(path, fmt.Sprintf("environment variable name %q must match [A-Za-z_][A-Za-z0-9_]*", name))
		case name == versionEnv:
			v.add(path+"."+name, "remove this key; versionEnv is set by rehearse")
		case strings.ContainsRune(env[name], 0):
			v.add(path+"."+name, "remove null bytes from the environment variable value")
		}
	}
}

func validEnvName(name string) bool {
	match, _ := regexp.MatchString(`^[A-Za-z_][A-Za-z0-9_]*$`, name)
	return match
}

// ValidateEnvironment checks that SQL environment values can be exported in the container.
func (s SQL) ValidateEnvironment() error {
	for _, name := range slices.Sorted(maps.Keys(s.Env)) {
		if !validEnvName(name) || strings.HasPrefix(name, "rehearse_sql_") {
			return fmt.Errorf("invalid environment name %q; use a shell identifier outside the reserved rehearse_sql_ prefix", name)
		}
		if strings.ContainsRune(s.Env[name], 0) {
			return fmt.Errorf("remove null bytes from the value for %s", name)
		}
	}
	return nil
}

func (v *validator) helm(helm *HelmTarget) {
	if strings.TrimSpace(helm.Release) == "" {
		v.add("target.helm.release", "provide a Helm release name")
	}
	if strings.TrimSpace(helm.Chart) == "" {
		v.add("target.helm.chart", "provide a local chart path, repository chart, or OCI reference")
	} else if localChart(helm.Chart) {
		info, err := os.Stat(helm.Chart)
		if err != nil {
			v.add("target.helm.chart", fmt.Sprintf("chart %q cannot be read; provide an existing chart", helm.Chart))
		} else if info.IsDir() {
			v.file("target.helm.chart", helm.Chart+"/Chart.yaml")
		}
	}
	if helm.Repo != "" {
		parsed, err := url.Parse(helm.Repo)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			v.add("target.helm.repo", "provide an absolute Helm repository URL")
		}
	}
	switch helm.VersionMode {
	case "chartVersion":
		if helm.ImageTagValue != "" {
			v.add("target.helm.imageTagValue", "remove imageTagValue unless versionMode is imageTag")
		}
	case "imageTag":
		if strings.TrimSpace(helm.ImageTagValue) == "" {
			v.add("target.helm.imageTagValue", "provide the values key containing the image tag")
		}
	default:
		v.add("target.helm.versionMode", "choose chartVersion or imageTag")
	}
	for i, file := range helm.Values {
		v.file(fmt.Sprintf("target.helm.values[%d]", i), file)
	}
}

func (v *validator) paths(paths Paths) {
	to, toExists := v.positions[paths.To]
	if !toExists {
		v.add("paths.to", fmt.Sprintf("version %q is not in versions; choose a listed version", paths.To))
	}
	if paths.Strategy != "direct" && paths.Strategy != "stepwise" {
		v.add("paths.strategy", "choose direct or stepwise")
	}
	selectors := 0
	if paths.From.All {
		selectors++
	}
	if paths.From.Last != 0 {
		selectors++
	}
	if len(paths.From.Versions) > 0 {
		selectors++
	}
	if selectors != 1 {
		v.add("paths.from", "choose exactly one of all, last, or versions")
	}
	if paths.From.Last < 0 || (toExists && paths.From.Last > to) {
		v.add("paths.from.last", "choose a positive count no greater than the versions before paths.to")
	}
	if paths.From.All && toExists && to == 0 {
		v.add("paths.from.all", "choose a paths.to with at least one older version")
	}
	selected := make(map[string]bool)
	previousSource := -1
	for i, version := range paths.From.Versions {
		path := fmt.Sprintf("paths.from.versions[%d]", i)
		position, exists := v.positions[version]
		if !exists {
			v.add(path, fmt.Sprintf("version %q is not in versions; choose a listed version", version))
		} else if toExists && position >= to {
			v.add(path, fmt.Sprintf("version %q must come before paths.to in versions", version))
		}
		if exists {
			if position < previousSource {
				v.add(path, "list source versions in the same order as versions")
			}
			previousSource = position
		}
		if selected[version] {
			v.add(path, fmt.Sprintf("version %q is repeated; remove the duplicate", version))
		}
		selected[version] = true
	}
	previous := -1
	stops := make(map[string]bool)
	for i, version := range paths.RequiredStops {
		path := fmt.Sprintf("paths.requiredStops[%d]", i)
		position, exists := v.positions[version]
		if !exists {
			v.add(path, fmt.Sprintf("version %q is not in versions; choose a listed version", version))
		} else {
			if toExists && position > to {
				v.add(path, fmt.Sprintf("version %q must not come after paths.to in versions", version))
			}
			if position <= previous {
				v.add(path, "list required stops in the same order as versions, without duplicates")
			}
			previous = position
		}
		if stops[version] {
			v.add(path, fmt.Sprintf("version %q is repeated; remove the duplicate", version))
		}
		stops[version] = true
	}
	previous = -1
	for i, version := range paths.History {
		path := fmt.Sprintf("paths.history[%d]", i)
		position, exists := v.positions[version]
		if !exists {
			v.add(path, fmt.Sprintf("version %q is not in versions", version))
			continue
		}
		if position >= to && toExists {
			v.add(path, "history version must come before paths.to")
		}
		if position <= previous {
			v.add(path, "list history versions in version order without duplicates")
		}
		previous = position
	}
}

func (v *validator) duration(path string, value *Duration) {
	if value == nil || time.Duration(*value) <= 0 {
		v.add(path, "use a positive Go duration such as 2m")
	}
}

func (v *validator) file(path, file string) {
	info, err := os.Stat(file)
	if err != nil {
		v.add(path, fmt.Sprintf("file %q cannot be read; provide an existing file", file))
	} else if info.IsDir() {
		v.add(path, fmt.Sprintf("%q is a directory; provide a file", file))
	}
}

func (v *validator) steps(path string, steps []Step) {
	for i, step := range steps {
		prefix := fmt.Sprintf("%s[%d]", path, i)
		if step.At != "" {
			if path != "seed" {
				v.add(prefix+".at", "use at only on seed steps")
			}
			if _, exists := v.positions[step.At]; !exists {
				v.add(prefix+".at", fmt.Sprintf("version %q is not in versions", step.At))
			}
		}
		if step.OnlyVariants != nil {
			if path != "seed" && path != "health.checks" && path != "assertions" {
				v.add(prefix+".onlyVariants", "use onlyVariants on seed, health checks, or assertions")
			} else if len(step.OnlyVariants) == 0 {
				v.add(prefix+".onlyVariants", "list at least one variant")
			}
			seen := make(map[string]bool)
			for j, name := range step.OnlyVariants {
				entry := fmt.Sprintf("%s.onlyVariants[%d]", prefix, j)
				if !v.variantNames[name] {
					v.add(entry, fmt.Sprintf("variant %q is not in variants", name))
				}
				if seen[name] {
					v.add(entry, fmt.Sprintf("variant %q is repeated", name))
				}
				seen[name] = true
			}
		}
		if step.Retry != nil {
			v.duration(prefix+".retry.timeout", &step.Retry.Timeout)
			v.duration(prefix+".retry.interval", &step.Retry.Interval)
		}
		if strings.TrimSpace(step.Name) == "" {
			v.add(prefix+".name", "provide a step name")
		}
		blocks := 0
		if step.HTTP != nil {
			blocks++
		}
		if step.Exec != nil {
			blocks++
		}
		if step.SQL != nil {
			blocks++
		}
		if blocks != 1 {
			v.add(prefix, "provide exactly one of http, exec, or sql")
		}
		if step.HTTP != nil {
			parsed, err := url.Parse(step.HTTP.URL)
			if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
				v.add(prefix+".http.url", "provide an absolute http or https URL")
			}
			if step.HTTP.Via != nil {
				if strings.TrimSpace(step.HTTP.Via.Service) == "" || strings.Contains(step.HTTP.Via.Service, "/") {
					v.add(prefix+".http.via.service", "provide a Kubernetes service name without a slash")
				}
				if step.HTTP.Via.Port < 1 || step.HTTP.Via.Port > 65535 {
					v.add(prefix+".http.via.port", "choose a service port from 1 to 65535")
				}
			}
			if step.HTTP.Method != "" {
				if _, err := http.NewRequest(step.HTTP.Method, "http://example.test", nil); err != nil {
					v.add(prefix+".http.method", "provide a valid HTTP method")
				}
			}
			if step.HTTP.Status != 0 && (step.HTTP.Status < 100 || step.HTTP.Status > 599) {
				v.add(prefix+".http.status", "use a status code from 100 to 599")
			}
			if step.HTTP.Timeout != nil {
				v.duration(prefix+".http.timeout", step.HTTP.Timeout)
			}
			if step.HTTP.BodyMatches != "" {
				if _, err := regexp.Compile(step.HTTP.BodyMatches); err != nil {
					v.add(prefix+".http.bodyMatches", "provide a valid regular expression: "+err.Error())
				}
			}
		}
		if step.Exec != nil {
			if len(step.Exec.Command) == 0 {
				v.add(prefix+".exec.command", "provide a command argument list")
			}
			if step.Exec.StdinFile != "" {
				v.file(prefix+".exec.stdinFile", step.Exec.StdinFile)
			}
			if step.Exec.StdoutMatches != "" {
				if _, err := regexp.Compile(step.Exec.StdoutMatches); err != nil {
					v.add(prefix+".exec.stdoutMatches", "provide a valid regular expression: "+err.Error())
				}
			}
			for name := range step.Exec.Env {
				if name == "" || strings.ContainsAny(name, "=\x00") {
					v.add(prefix+".exec.env", "use environment variable names without = or null bytes")
				}
			}
		}
		if step.SQL != nil {
			switch step.SQL.EffectiveEngine() {
			case "postgres", "mysql", "mariadb":
			default:
				v.add(prefix+".sql.engine", "choose postgres, mysql, or mariadb")
			}
			if step.SQL.Service == "" {
				v.add(prefix+".sql.service", "provide a service name")
			}
			if (step.SQL.File == "") == (step.SQL.Query == "") {
				v.add(prefix+".sql", "provide exactly one of file or query")
			}
			if step.SQL.File != "" {
				v.file(prefix+".sql.file", step.SQL.File)
			}
			if err := step.SQL.ValidateEnvironment(); err != nil {
				v.add(prefix+".sql.env", err.Error())
			}
		}
	}
}
