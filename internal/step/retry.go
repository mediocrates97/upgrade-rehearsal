// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"fmt"
	"time"
)

func (s *namedStep) runWithRetry(ctx context.Context, env Env, clock Clock, started time.Time) Outcome {
	timeout, interval := time.Duration(s.retry.Timeout), time.Duration(s.retry.Interval)
	retryCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	deadline := started.Add(timeout)
	var result Outcome
	for retryCtx.Err() == nil && clock.Now().Before(deadline) {
		attempts := result.Attempts + 1
		result = s.action.run(retryCtx, env)
		result.Attempts = attempts
		remaining := deadline.Sub(clock.Now())
		if retryCtx.Err() != nil || remaining <= 0 {
			break
		}
		if result.Status == Passed {
			return result
		}
		if err := clock.Sleep(retryCtx, min(interval, remaining)); err != nil {
			if retryCtx.Err() == nil {
				result.Status, result.Message = Error, err.Error()
				return result
			}
			break
		}
	}
	if err := ctx.Err(); err != nil {
		result.Status, result.Message = Error, err.Error()
		return result
	}
	if result.Status == Passed || result.Status == "" {
		result.Status = Error
	}
	note := fmt.Sprintf("retry timeout after %s (%d attempts)", timeout, result.Attempts)
	if result.Message != "" {
		result.Message += "; " + note
	} else {
		result.Message = note
	}
	return result
}
