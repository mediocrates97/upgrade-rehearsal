// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

// Package targettest checks lifecycle rules shared by target implementations.
package targettest

import (
	"context"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

// CheckFailedInstallTeardown verifies that teardown works after an install
// error and can be called again. The factory must create an isolated target;
// badVersion must cause Install to fail. Cleanup is registered before Install.
func CheckFailedInstallTeardown(t *testing.T, factory func() target.Target, badVersion string) {
	t.Helper()
	instance := factory()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := instance.Teardown(ctx); err != nil {
			t.Errorf("cleanup teardown: %v", err)
		}
	})
	if err := instance.Install(t.Context(), badVersion); err == nil {
		t.Error("Install with a failing version succeeded")
	}
	if err := instance.Teardown(t.Context()); err != nil {
		t.Errorf("Teardown after failed Install: %v", err)
	}
	if err := instance.Teardown(t.Context()); err != nil {
		t.Errorf("second Teardown: %v", err)
	}
}
