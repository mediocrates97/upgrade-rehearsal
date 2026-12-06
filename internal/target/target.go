// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package target defines the lifecycle contract for a deployment backend.
package target

import (
	"context"
	"fmt"
	"io"
	"time"
)

// FailureKind tells the runner whether a failed path is an application
// failure or an environmental error.
type FailureKind string

const (
	// ApplicationFailure means the deployed application or its upgrade failed.
	ApplicationFailure FailureKind = "application"
	// EnvironmentFailure means a tool, image, daemon, or execution environment failed.
	EnvironmentFailure FailureKind = "environment"
)

// Failure carries a classified target error and preserves its cause.
type Failure struct {
	Kind      FailureKind
	Operation string
	Err       error
}

// Error returns a contextual, lower-case diagnostic.
func (f *Failure) Error() string {
	return fmt.Sprintf("%s: %s failure: %v", f.Operation, f.Kind, f.Err)
}

// Unwrap exposes the underlying error for errors.Is and errors.As.
func (f *Failure) Unwrap() error { return f.Err }

// ExecResult describes a command run inside an installed target service.
type ExecResult struct {
	ExitCode int
	Stdout   []byte
	Stderr   []byte
	Duration time.Duration
	Killed   bool
	// StdoutTruncated and StderrTruncated report bytes discarded at the capture limit.
	StdoutTruncated bool
	StderrTruncated bool
}

// Target controls one isolated upgrade path. Every method honors its context
// and returns a classified Failure for application or environment faults.
// Teardown is idempotent and safe even when Install failed partway through;
// callers should arrange Teardown before they call Install.
type Target interface {
	Install(ctx context.Context, version string) error
	Upgrade(ctx context.Context, version string) error
	Exec(ctx context.Context, service string, argv []string, stdin io.Reader) (ExecResult, error)
	Logs(ctx context.Context, w io.Writer) error
	Teardown(ctx context.Context) error
}

// DowntimeSource exposes when a target finished stopping the old version for
// its latest upgrade. Targets that do not explicitly stop it omit this method.
type DowntimeSource interface {
	DowntimeStarted() time.Time
}

// Forward is a temporary localhost route to one target service port.
type Forward struct {
	Address string
	Close   func() error
}

// PortForwarder is implemented by targets that can reach internal services.
// A forward lasts only until Close is called or its context is canceled.
type PortForwarder interface {
	PortForward(ctx context.Context, service string, port int) (Forward, error)
}
