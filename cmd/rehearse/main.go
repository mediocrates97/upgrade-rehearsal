// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package main connects process I/O to the testable CLI.
package main

import (
	"context"
	"os"

	"github.com/mediocrates97/upgrade-rehearsal/internal/cli"
)

func main() {
	os.Exit(cli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}
