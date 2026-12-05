// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package step

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/manifest"
	"github.com/mediocrates97/upgrade-rehearsal/internal/target"
)

const maxHTTPBodyBytes = 1 << 20

type httpAction struct {
	spec    manifest.HTTP
	matches *regexp.Regexp
}

func newHTTPAction(spec manifest.HTTP) (httpAction, error) {
	action := httpAction{spec: spec}
	if spec.BodyMatches != "" {
		var err error
		action.matches, err = regexp.Compile(spec.BodyMatches)
		if err != nil {
			return httpAction{}, fmt.Errorf("http.bodyMatches: %w", err)
		}
	}
	return action, nil
}

func (a httpAction) run(ctx context.Context, env Env) (outcome Outcome) {
	if a.spec.Timeout != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(*a.spec.Timeout))
		defer cancel()
	}
	method := a.spec.Method
	if method == "" {
		method = http.MethodGet
	}
	requestURL := a.spec.URL
	if a.spec.Via != nil {
		forwarder, ok := env.Target.(target.PortForwarder)
		if !ok {
			return Outcome{Status: Error, Message: "http.via needs a target that supports port-forwarding"}
		}
		forward, err := forwarder.PortForward(ctx, a.spec.Via.Service, a.spec.Via.Port)
		if err != nil {
			return Outcome{Status: Error, Message: "open port-forward: " + err.Error()}
		}
		defer func() {
			if err := forward.Close(); err != nil {
				if outcome.Status == Passed {
					outcome.Status = Error
				}
				outcome.Message += " close port-forward: " + err.Error()
			}
		}()
		parsed, err := url.Parse(requestURL)
		if err != nil {
			return Outcome{Status: Error, Message: "parse HTTP URL: " + err.Error()}
		}
		parsed.Host = forward.Address
		requestURL = parsed.String()
	}
	request, err := http.NewRequestWithContext(ctx, method, requestURL, strings.NewReader(a.spec.Body))
	if err != nil {
		return Outcome{Status: Error, Message: "create HTTP request: " + err.Error()}
	}
	for name, value := range a.spec.Headers {
		request.Header.Set(name, value)
	}
	client := http.Client{}
	if env.HTTPClient != nil {
		client = *env.HTTPClient
	}
	originalRedirect := client.CheckRedirect
	originHost := request.URL.Host
	client.CheckRedirect = func(next *http.Request, previous []*http.Request) error {
		if !strings.EqualFold(next.URL.Host, originHost) {
			return http.ErrUseLastResponse
		}
		if originalRedirect != nil {
			return originalRedirect(next, previous)
		}
		if len(previous) >= 10 {
			return fmt.Errorf("stopped after 10 redirects")
		}
		return nil
	}
	response, err := client.Do(request)
	if err != nil {
		return Outcome{Status: Error, Message: "HTTP request could not run: " + err.Error()}
	}
	defer func() { _ = response.Body.Close() }()
	if location := response.Header.Get("Location"); response.StatusCode >= 300 && response.StatusCode < 400 && location != "" {
		if redirected, err := url.Parse(location); err == nil && !strings.EqualFold(response.Request.URL.ResolveReference(redirected).Host, originHost) {
			return Outcome{Status: Failed, Message: "redirect to another host was blocked"}
		}
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxHTTPBodyBytes+1))
	if err != nil {
		return Outcome{Status: Error, Message: "read HTTP response: " + err.Error()}
	}
	if len(body) > maxHTTPBodyBytes {
		return Outcome{Status: Error, Message: "HTTP response exceeds 1 MiB limit", Excerpt: string(body[:MaxExcerptBytes])}
	}
	excerpt := string(body)
	if a.spec.Status != 0 && response.StatusCode != a.spec.Status {
		return Outcome{Status: Failed, Message: fmt.Sprintf("status: expected %d, got %d", a.spec.Status, response.StatusCode), Excerpt: excerpt}
	}
	if a.spec.BodyContains != "" && !strings.Contains(excerpt, a.spec.BodyContains) {
		return Outcome{Status: Failed, Message: fmt.Sprintf("bodyContains: expected %q in %q", boundedExcerpt(a.spec.BodyContains), boundedExcerpt(excerpt)), Excerpt: excerpt}
	}
	if a.matches != nil && !a.matches.Match(body) {
		return Outcome{Status: Failed, Message: fmt.Sprintf("bodyMatches: expected %q to match %q", boundedExcerpt(a.spec.BodyMatches), boundedExcerpt(excerpt)), Excerpt: excerpt}
	}
	return Outcome{Status: Passed, Excerpt: excerpt}
}
