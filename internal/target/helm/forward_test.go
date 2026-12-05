// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package helm

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/mediocrates97/upgrade-rehearsal/internal/execx"
)

type forwardRunner struct {
	call    chan execx.Cmd
	stopped chan struct{}
}

func (r *forwardRunner) Run(ctx context.Context, command execx.Cmd) (execx.Result, error) {
	r.call <- command
	parts := strings.Split(command.Args[len(command.Args)-1], ":")
	command.OutputNotify <- []byte(fmt.Sprintf("Forwarding from 127.0.0.1:%s -> 8080\n", parts[0]))
	<-ctx.Done()
	close(r.stopped)
	return execx.Result{}, ctx.Err()
}

func TestPortForwardUsesExplicitScopeAndCloses(t *testing.T) {
	runner := &forwardRunner{call: make(chan execx.Cmd, 1), stopped: make(chan struct{})}
	h := testHelm(t, &execx.Fake{}, testConfig())
	h.runner = runner
	h.created = true
	forward, err := h.PortForward(t.Context(), "app", 8080)
	if err != nil {
		t.Fatal(err)
	}
	call := <-runner.call
	if call.Program != "kubectl" || !strings.HasPrefix(forward.Address, "127.0.0.1:") || strings.Join(call.Args[:8], " ") != "--context kind-test --namespace rehearse-path-0-1-test port-forward --address 127.0.0.1 service/app" || !strings.HasSuffix(call.Args[8], ":8080") {
		t.Errorf("forward = %+v, call = %+v", forward, call)
	}
	if err := forward.Close(); err != nil {
		t.Fatal(err)
	}
	<-runner.stopped
	if err := forward.Close(); err != nil {
		t.Errorf("second Close = %v", err)
	}
}
