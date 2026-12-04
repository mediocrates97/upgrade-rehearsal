// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package target

import (
	"errors"
	"strings"
	"testing"
)

func TestFailurePreservesClassificationAndCause(t *testing.T) {
	cause := errors.New("image not found")
	failure := &Failure{Kind: EnvironmentFailure, Operation: "pull image", Err: cause}
	if !errors.Is(failure, cause) {
		t.Error("failure does not preserve cause")
	}
	var got *Failure
	if !errors.As(failure, &got) || got.Kind != EnvironmentFailure {
		t.Errorf("classification = %v, want environment", got)
	}
	if !strings.Contains(failure.Error(), "pull image: environment failure: image not found") {
		t.Errorf("diagnostic = %q", failure.Error())
	}
}
