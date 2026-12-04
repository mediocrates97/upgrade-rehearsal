// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

type execAction struct{ spec manifest.Exec }

func (execAction) run(context.Context, Env) Outcome {
	return Outcome{Status: Error, Message: "exec step is not yet implemented"}
}
