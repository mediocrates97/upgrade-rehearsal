// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package main connects process I/O to the testable CLI.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/mediocrates97/upgrade-rehearsal/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
