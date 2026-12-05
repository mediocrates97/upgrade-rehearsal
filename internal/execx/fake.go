// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package execx

import (
	"context"
	"fmt"
)

// Response is one scripted fake-runner result.
type Response struct {
	Result Result
	Err    error
}

// Fake records calls and returns Responses in order. It is intended for
// sequential unit tests; a missing response is a test error.
type Fake struct {
	Calls     []Cmd
	Responses []Response
}

// Run records an independent copy of the argument and environment slices.
func (f *Fake) Run(ctx context.Context, command Cmd) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("fake run %s: %w", command.Program, err)
	}
	call := command
	call.Args = append([]string(nil), command.Args...)
	call.Env = append([]string(nil), command.Env...)
	f.Calls = append(f.Calls, call)
	if len(f.Responses) == 0 {
		return Result{}, fmt.Errorf("fake run %s: no scripted response", command.Program)
	}
	response := f.Responses[0]
	f.Responses = f.Responses[1:]
	if command.StdoutSink != nil {
		if _, err := command.StdoutSink.Write(response.Result.Stdout); err != nil {
			return response.Result, fmt.Errorf("fake stream %s: %w", command.Program, err)
		}
		response.Result.Stdout = nil
	}
	return response.Result, response.Err
}
