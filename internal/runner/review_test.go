// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/plan"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

func TestReviewUnhealthyServiceStopsPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(server.Close)
	limit := manifest.Duration(600 * time.Millisecond)
	fake := &fakeTarget{}
	result := Run(t.Context(), plan.Path{ID: "review-health", From: "1", To: "2", Hops: []string{"2"}}, Config{
		Manifest: &manifest.Manifest{Health: manifest.Health{Timeout: &limit, Checks: []manifest.Step{{
			Name: "ready", HTTP: &manifest.HTTP{URL: server.URL, Status: http.StatusOK},
		}}}},
		Factory: func(plan.Path) (target.Target, error) { return fake, nil },
	})
	if result.Status != Failed || result.FailurePhase != "health" || result.FailureStep != "ready" || fake.teardown != 1 {
		t.Fatalf("unhealthy service result = %+v, teardown = %d", result, fake.teardown)
	}
}

func TestReviewHostileNameAndOutputStayInsideBundle(t *testing.T) {
	const name = "../outside\n<script>alert(1)</script>"
	const output = "$(false) | <script>text</script>"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = fmt.Fprint(w, output)
	}))
	t.Cleanup(server.Close)
	fake := &fakeTarget{}
	dir := t.TempDir()
	result := Run(t.Context(), plan.Path{ID: "review-hostile", From: "1", To: "1"}, Config{
		Manifest: &manifest.Manifest{Seed: []manifest.Step{{Name: name, HTTP: &manifest.HTTP{URL: server.URL, Status: http.StatusOK}}}},
		Factory:  func(plan.Path) (target.Target, error) { return fake, nil }, OutDir: dir,
	})
	if result.Status != Failed || result.FailureStep != name || result.CollectionError != "" {
		t.Fatalf("hostile input result = %+v", result)
	}
	file := filepath.Join(dir, "review-hostile", "step-02-00.txt")
	data, err := os.ReadFile(file) //nolint:gosec // The path is inside the private test directory.
	if err != nil || !strings.Contains(string(data), output) {
		t.Fatalf("bundle file = %q, err = %v", data, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "review-hostile" {
		t.Fatalf("output directory contains %v, err = %v", entries, err)
	}
}

func TestReviewLargeResponseCannotPassOnMatchingPrefix(t *testing.T) {
	body := "expected prefix\n" + strings.Repeat("x", 2<<20)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	fake := &fakeTarget{}
	result := Run(t.Context(), plan.Path{ID: "review-large", From: "1", To: "1"}, Config{
		Manifest: &manifest.Manifest{Assertions: []manifest.Step{{Name: "response", HTTP: &manifest.HTTP{URL: server.URL, BodyContains: "expected prefix"}}}},
		Factory:  func(plan.Path) (target.Target, error) { return fake, nil },
	})
	if result.Status != Error || result.FailurePhase != "assertions" || !strings.Contains(result.Message, "exceeds 1 MiB") || fake.teardown != 1 {
		t.Fatalf("large response result = %+v, teardown = %d", result, fake.teardown)
	}
}

type canceledUpgradeTarget struct {
	fakeTarget
	cancel     context.CancelFunc
	cleanupErr error
}

func (f *canceledUpgradeTarget) Upgrade(ctx context.Context, _ string) error {
	f.cancel()
	return ctx.Err()
}

func (f *canceledUpgradeTarget) Teardown(ctx context.Context) error {
	f.cleanupErr = ctx.Err()
	return f.fakeTarget.Teardown(ctx)
}

func TestReviewInterruptInUpgradeStillCleansUp(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	fake := &canceledUpgradeTarget{cancel: cancel}
	result := Run(ctx, plan.Path{ID: "review-cancel", From: "1", To: "2", Hops: []string{"2"}}, Config{
		Manifest: &manifest.Manifest{}, Factory: func(plan.Path) (target.Target, error) { return fake, nil }, KeepOnFailure: true,
	})
	if result.Status != Error || result.FailurePhase != "upgrade" || fake.teardown != 1 || fake.cleanupErr != nil {
		t.Fatalf("canceled upgrade = %+v, teardown = %d (%v)", result, fake.teardown, fake.cleanupErr)
	}
}
