// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

type fakeForwardTarget struct {
	fakeTarget
	address string
	service string
	port    int
	closed  int
}

func (f *fakeForwardTarget) PortForward(_ context.Context, service string, port int) (target.Forward, error) {
	f.service, f.port = service, port
	return target.Forward{Address: f.address, Close: func() error { f.closed++; return nil }}, nil
}

func TestHTTPViaRewritesURLAndClosesForward(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" || r.URL.RawQuery != "check=1" {
			t.Errorf("forwarded URL = %q", r.URL.String())
		}
		_, _ = io.WriteString(w, "ready")
	}))
	defer server.Close()
	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	forward := &fakeForwardTarget{address: parsed.Host}
	check := httpStep(t, manifest.HTTP{URL: "http://app.internal/healthz?check=1", Via: &manifest.HTTPVia{Service: "app", Port: 8080}, Status: 200, BodyContains: "ready"})
	outcome := check.Run(t.Context(), Env{Target: forward, HTTPClient: server.Client()})
	if outcome.Status != Passed || forward.service != "app" || forward.port != 8080 || forward.closed != 1 {
		t.Errorf("outcome = %+v, forward = %+v", outcome, forward)
	}
}

func TestHTTPViaClosesOnTimeoutAndFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wait" {
			<-r.Context().Done()
			return
		}
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()
	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name   string
		path   string
		status Status
	}{
		{"wrong answer", "/fail", Failed},
		{"timeout", "/wait", Error},
	} {
		t.Run(tt.name, func(t *testing.T) {
			forward := &fakeForwardTarget{address: parsed.Host}
			check := httpStep(t, manifest.HTTP{URL: "http://app.internal" + tt.path, Via: &manifest.HTTPVia{Service: "app", Port: 8080}, Timeout: durationPtr(20 * time.Millisecond), Status: 200})
			outcome := check.Run(t.Context(), Env{Target: forward, HTTPClient: server.Client()})
			if outcome.Status != tt.status || forward.closed != 1 {
				t.Errorf("outcome = %+v, closed = %d", outcome, forward.closed)
			}
		})
	}
}

func TestHTTPViaClosesOnInterrupt(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()
	parsed, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	forward := &fakeForwardTarget{address: parsed.Host}
	check := httpStep(t, manifest.HTTP{URL: "http://app.internal/wait", Via: &manifest.HTTPVia{Service: "app", Port: 8080}})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan Outcome, 1)
	go func() { done <- check.Run(ctx, Env{Target: forward, HTTPClient: server.Client()}) }()
	<-started
	cancel()
	outcome := <-done
	if outcome.Status != Error || forward.closed != 1 {
		t.Errorf("outcome = %+v, closed = %d", outcome, forward.closed)
	}
}

func httpStep(t *testing.T, spec manifest.HTTP) Step {
	t.Helper()
	step, err := New(manifest.Step{Name: "request", HTTP: &spec})
	if err != nil {
		t.Fatal(err)
	}
	return step
}

func TestHTTPMethodHeadersBodyAndExpectations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != http.MethodPost || r.Header.Get("X-Mode") != "check" || string(body) != "payload" {
			t.Errorf("request method=%q header=%q body=%q", r.Method, r.Header.Get("X-Mode"), body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, "saved: 3")
	}))
	defer server.Close()
	step := httpStep(t, manifest.HTTP{URL: server.URL, Method: "POST", Headers: map[string]string{"X-Mode": "check"}, Body: "payload", Status: 201, BodyContains: "saved", BodyMatches: `3$`})
	outcome := step.Run(context.Background(), Env{HTTPClient: server.Client()})
	if outcome.Status != Passed || outcome.Excerpt != "saved: 3" {
		t.Errorf("outcome = %+v", outcome)
	}
}

func TestHTTPRedirectPolicy(t *testing.T) {
	var otherHits atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		otherHits.Add(1)
		_, _ = io.WriteString(w, "other")
	}))
	defer other.Close()
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/local":
			http.Redirect(w, r, "/ready", http.StatusFound)
		case "/external":
			http.Redirect(w, r, other.URL, http.StatusFound)
		default:
			_, _ = io.WriteString(w, "ready")
		}
	}))
	defer first.Close()
	tests := []struct {
		name    string
		path    string
		status  Status
		message string
	}{
		{name: "same host", path: "/local", status: Passed},
		{name: "other host blocked", path: "/external", status: Failed, message: "blocked"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outcome := httpStep(t, manifest.HTTP{URL: first.URL + tt.path, Status: 200}).Run(context.Background(), Env{HTTPClient: first.Client()})
			if outcome.Status != tt.status || !strings.Contains(outcome.Message, tt.message) {
				t.Errorf("outcome = %+v", outcome)
			}
		})
	}
	if otherHits.Load() != 0 {
		t.Errorf("redirect followed to another host %d times", otherHits.Load())
	}
}

func TestHTTPWrongAnswerAndTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wait" {
			<-r.Context().Done()
			return
		}
		_, _ = io.WriteString(w, "not ready")
	}))
	defer server.Close()
	tests := []struct {
		name    string
		spec    manifest.HTTP
		status  Status
		message string
	}{
		{name: "status mismatch", spec: manifest.HTTP{URL: server.URL, Status: 201}, status: Failed, message: "expected 201, got 200"},
		{name: "body missing", spec: manifest.HTTP{URL: server.URL, BodyContains: "healthy"}, status: Failed, message: "bodyContains"},
		{name: "body regex mismatch", spec: manifest.HTTP{URL: server.URL, BodyMatches: "^healthy"}, status: Failed, message: "bodyMatches"},
		{name: "request timeout", spec: manifest.HTTP{URL: server.URL + "/wait", Timeout: durationPtr(20 * time.Millisecond)}, status: Error, message: "could not run"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			outcome := httpStep(t, tt.spec).Run(context.Background(), Env{HTTPClient: server.Client()})
			if outcome.Status != tt.status || !strings.Contains(outcome.Message, tt.message) {
				t.Errorf("outcome = %+v", outcome)
			}
		})
	}
}

func durationPtr(value time.Duration) *manifest.Duration {
	converted := manifest.Duration(value)
	return &converted
}
