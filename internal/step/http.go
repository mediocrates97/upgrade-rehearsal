// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

type httpAction struct{ spec manifest.HTTP }

func (httpAction) run(context.Context, Env) Outcome {
	return Outcome{Status: Error, Message: "http step is not yet implemented"}
}
