// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
)

type sqlAction struct{ spec manifest.SQL }

func (sqlAction) run(context.Context, Env) Outcome {
	return Outcome{Status: Error, Message: "sql step is not yet implemented"}
}
