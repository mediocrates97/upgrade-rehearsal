// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package helm controls one Helm release in a namespace owned by rehearse.
package helm

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

const ownerLabel = "rehearse.dev/owner"

// Config identifies the chart, explicit cluster context, and version mapping.
type Config struct {
	ManifestDir    string
	KubeContext    string
	Release        string
	Chart          string
	Repo           string
	VersionMode    string
	ImageTagValue  string
	Values         []string
	Set            map[string]string
	PathID         string
	InstallTimeout time.Duration
	UpgradeTimeout time.Duration
}

// Helm controls one isolated upgrade path.
type Helm struct {
	runner    execx.Runner
	config    Config
	namespace string
	owner     string
	created   bool
}

// New creates a target with a random namespace and ownership token.
func New(runner execx.Runner, config Config) (*Helm, error) {
	var random [12]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, fmt.Errorf("create helm namespace: %w", err)
	}
	owner := hex.EncodeToString(random[:])
	name := "rehearse-" + slug(config.PathID) + "-" + owner[:12]
	return newWithIdentity(runner, config, name, owner)
}

func newWithIdentity(runner execx.Runner, config Config, namespace, owner string) (*Helm, error) {
	if runner == nil || config.ManifestDir == "" || config.KubeContext == "" || config.Release == "" || config.Chart == "" || config.PathID == "" || namespace == "" || owner == "" {
		return nil, fmt.Errorf("helm config: provide a runner, manifest directory, kube context, release, chart, path ID, and namespace identity")
	}
	if config.VersionMode != "chartVersion" && config.VersionMode != "imageTag" {
		return nil, fmt.Errorf("helm config: choose chartVersion or imageTag")
	}
	if config.VersionMode == "imageTag" && config.ImageTagValue == "" {
		return nil, fmt.Errorf("helm config: provide imageTagValue for imageTag mode")
	}
	dir, err := filepath.Abs(config.ManifestDir)
	if err != nil {
		return nil, fmt.Errorf("resolve manifest directory: %w", err)
	}
	config.ManifestDir = dir
	if config.InstallTimeout <= 0 {
		config.InstallTimeout = 5 * time.Minute
	}
	if config.UpgradeTimeout <= 0 {
		config.UpgradeTimeout = 10 * time.Minute
	}
	return &Helm{runner: runner, config: config, namespace: namespace, owner: owner}, nil
}

func slug(value string) string {
	var out strings.Builder
	for _, char := range strings.ToLower(value) {
		if out.Len() >= 24 {
			break
		}
		if char >= 'a' && char <= 'z' || char >= '0' && char <= '9' {
			out.WriteRune(char)
		} else if out.Len() > 0 && !strings.HasSuffix(out.String(), "-") {
			out.WriteByte('-')
		}
	}
	if name := strings.Trim(out.String(), "-"); name != "" {
		return name
	}
	return "path"
}

// Namespace returns the generated namespace for diagnostics.
func (h *Helm) Namespace() string { return h.namespace }

// Install creates the owned namespace and installs the selected version.
func (h *Helm) Install(ctx context.Context, version string) error {
	ctx, cancel := context.WithTimeout(ctx, h.config.InstallTimeout)
	defer cancel()
	object := map[string]any{
		"apiVersion": "v1", "kind": "Namespace",
		"metadata": map[string]any{"name": h.namespace, "labels": map[string]string{ownerLabel: h.owner}},
	}
	data, err := json.Marshal(object)
	if err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "create namespace", Err: err}
	}
	if _, err := h.kubectl(ctx, strings.NewReader(string(data)), "create", "-f", "-"); err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "create namespace", Err: err}
	}
	h.created = true
	return h.deploy(ctx, version, "install")
}

// Upgrade applies another version to the same release and namespace.
func (h *Helm) Upgrade(ctx context.Context, version string) error {
	ctx, cancel := context.WithTimeout(ctx, h.config.UpgradeTimeout)
	defer cancel()
	return h.deploy(ctx, version, "upgrade")
}

func (h *Helm) deploy(ctx context.Context, version, operation string) error {
	if !h.created {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: operation, Err: fmt.Errorf("namespace was not created")}
	}
	timeout := h.config.UpgradeTimeout
	if operation == "install" {
		timeout = h.config.InstallTimeout
	}
	args := []string{"upgrade", "--install", h.config.Release, h.config.Chart, "--wait", "--timeout", timeout.String()}
	if h.config.Repo != "" {
		args = append(args, "--repo", h.config.Repo)
	}
	for _, file := range h.config.Values {
		args = append(args, "--values", file)
	}
	keys := make([]string, 0, len(h.config.Set))
	for key := range h.config.Set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		args = append(args, "--set-literal", key+"="+h.config.Set[key])
	}
	if h.config.VersionMode == "chartVersion" {
		args = append(args, "--version", version)
	} else {
		args = append(args, "--set-literal", h.config.ImageTagValue+"="+version)
	}
	result, err := h.helm(ctx, nil, args...)
	if err != nil {
		kind := target.ApplicationFailure
		if result.ExitCode <= 0 || chartFetchError(result.Stderr) {
			kind = target.EnvironmentFailure
		}
		if errors.Is(err, context.DeadlineExceeded) {
			kind = h.classifyReadinessDeadline(ctx)
		}
		return &target.Failure{Kind: kind, Operation: operation, Err: err}
	}
	return nil
}

// classifyReadinessDeadline distinguishes a chart whose pods failed to become
// ready from an unavailable cluster, unschedulable pod, or image pull failure.
func (h *Helm) classifyReadinessDeadline(ctx context.Context) target.FailureKind {
	probeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	result, err := h.kubectl(probeCtx, nil, "get", "pods", "-o", "json")
	if err != nil {
		return target.EnvironmentFailure
	}
	var pods struct {
		Items []struct {
			Status struct {
				Conditions []struct {
					Type   string `json:"type"`
					Status string `json:"status"`
				} `json:"conditions"`
				ContainerStatuses []struct {
					State struct {
						Waiting struct {
							Reason string `json:"reason"`
						} `json:"waiting"`
					} `json:"state"`
				} `json:"containerStatuses"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(result.Stdout, &pods); err != nil || len(pods.Items) == 0 {
		return target.EnvironmentFailure
	}
	for _, pod := range pods.Items {
		for _, condition := range pod.Status.Conditions {
			if condition.Type == "PodScheduled" && condition.Status == "False" {
				return target.EnvironmentFailure
			}
		}
		for _, container := range pod.Status.ContainerStatuses {
			switch container.State.Waiting.Reason {
			case "ErrImagePull", "ImagePullBackOff", "InvalidImageName", "CreateContainerConfigError":
				return target.EnvironmentFailure
			}
		}
	}
	return target.ApplicationFailure
}

func chartFetchError(stderr []byte) bool {
	message := strings.ToLower(string(stderr))
	return strings.Contains(message, "failed to download") || strings.Contains(message, "repository") || strings.Contains(message, "chart not found") || strings.Contains(message, "could not find protocol handler")
}

// Exec runs a command in a named deployment in this namespace.
func (h *Helm) Exec(ctx context.Context, service string, argv []string, stdin io.Reader) (target.ExecResult, error) {
	if service == "" {
		return target.ExecResult{}, &target.Failure{Kind: target.EnvironmentFailure, Operation: "exec", Err: fmt.Errorf("provide a workload name")}
	}
	if !strings.Contains(service, "/") {
		service = "deployment/" + service
	}
	args := []string{"exec"}
	if stdin != nil {
		args = append(args, "-i")
	}
	args = append(args, service, "--")
	args = append(args, argv...)
	result, err := h.kubectl(ctx, stdin, args...)
	output := target.ExecResult{ExitCode: result.ExitCode, Stdout: result.Stdout, Stderr: result.Stderr, Duration: result.Duration, Killed: result.Killed}
	if err != nil {
		kind := target.ApplicationFailure
		if result.ExitCode <= 0 {
			kind = target.EnvironmentFailure
		}
		return output, &target.Failure{Kind: kind, Operation: "exec", Err: err}
	}
	return output, nil
}

// Logs writes logs from every pod in the owned namespace.
func (h *Helm) Logs(ctx context.Context, w io.Writer) error {
	result, err := h.kubectl(ctx, nil, "get", "pods", "-o", "name")
	if err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "list pods", Err: err}
	}
	for _, pod := range strings.Fields(string(result.Stdout)) {
		logs, err := h.kubectl(ctx, nil, "logs", pod, "--all-containers=true", "--timestamps=true")
		if err != nil {
			return &target.Failure{Kind: target.EnvironmentFailure, Operation: "logs", Err: err}
		}
		if _, err := fmt.Fprintf(w, "== %s ==\n%s%s", pod, logs.Stdout, logs.Stderr); err != nil {
			return &target.Failure{Kind: target.EnvironmentFailure, Operation: "write logs", Err: err}
		}
	}
	return nil
}

// Snapshot captures pod status for a failure bundle.
func (h *Helm) Snapshot(ctx context.Context) ([]byte, error) {
	result, err := h.kubectl(ctx, nil, "get", "pods", "-o", "wide")
	if err != nil {
		return nil, fmt.Errorf("capture pod status: %w", err)
	}
	return result.Stdout, nil
}

// SnapshotFileName names the pod status captured in a failure bundle.
func (h *Helm) SnapshotFileName() string { return "pods.txt" }

// Teardown removes only the namespace created by this target after verifying
// its ownership label. It is safe to call after a failed Install or repeatedly.
func (h *Helm) Teardown(ctx context.Context) error {
	if !h.created {
		return nil
	}
	result, err := h.kubectl(ctx, nil, "get", "namespace", h.namespace, "--ignore-not-found", "-o", "json")
	if err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "verify namespace", Err: err}
	}
	if len(strings.TrimSpace(string(result.Stdout))) == 0 {
		h.created = false
		return nil
	}
	var object struct {
		Metadata struct {
			Labels map[string]string `json:"labels"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(result.Stdout, &object); err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "verify namespace", Err: fmt.Errorf("decode namespace: %w", err)}
	}
	if object.Metadata.Labels[ownerLabel] != h.owner {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "verify namespace", Err: fmt.Errorf("ownership label does not match; refusing to delete %s", h.namespace)}
	}
	var errs []error
	if _, err := h.helm(ctx, nil, "uninstall", h.config.Release, "--ignore-not-found"); err != nil {
		errs = append(errs, fmt.Errorf("uninstall release: %w", err))
	}
	if _, err := h.kubectl(ctx, nil, "delete", "namespace", h.namespace, "--wait=true"); err != nil {
		errs = append(errs, fmt.Errorf("delete namespace: %w", err))
	} else {
		h.created = false
	}
	if err := errors.Join(errs...); err != nil {
		return &target.Failure{Kind: target.EnvironmentFailure, Operation: "teardown", Err: err}
	}
	return nil
}

func (h *Helm) helm(ctx context.Context, stdin io.Reader, action ...string) (execx.Result, error) {
	args := append([]string{}, action...)
	args = append(args, "--kube-context", h.config.KubeContext, "--namespace", h.namespace)
	return h.run(ctx, "helm", stdin, args)
}

func (h *Helm) kubectl(ctx context.Context, stdin io.Reader, action ...string) (execx.Result, error) {
	args := []string{"--context", h.config.KubeContext, "--namespace", h.namespace}
	args = append(args, action...)
	return h.run(ctx, "kubectl", stdin, args)
}

func (h *Helm) run(ctx context.Context, program string, stdin io.Reader, args []string) (execx.Result, error) {
	result, err := h.runner.Run(ctx, execx.Cmd{Program: program, Args: args, Dir: h.config.ManifestDir, Stdin: stdin})
	if err != nil {
		return result, fmt.Errorf("run %s %s: %w", program, actionName(args), err)
	}
	if result.ExitCode != 0 {
		message := strings.TrimSpace(string(result.Stderr))
		if len(message) > 512 {
			message = message[:512]
		}
		return result, fmt.Errorf("%s %s exited %d: %s", program, actionName(args), result.ExitCode, message)
	}
	return result, nil
}

func actionName(args []string) string {
	for _, arg := range args {
		if arg == "upgrade" || arg == "uninstall" || arg == "create" || arg == "get" || arg == "delete" || arg == "exec" || arg == "logs" {
			return arg
		}
	}
	return "command"
}

var _ target.Target = (*Helm)(nil)
