// Copyright The Upgrade Rehearsal Authors
// SPDX-License-Identifier: Apache-2.0

package report

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mediocrates97/upgrade-rehearsal/internal/runner"
)

type junitSuites struct {
	XMLName xml.Name     `xml:"testsuites"`
	Suites  []junitSuite `xml:"testsuite"`
}

type junitSuite struct {
	Name       string          `xml:"name,attr"`
	Tests      int             `xml:"tests,attr"`
	Failures   int             `xml:"failures,attr"`
	Errors     int             `xml:"errors,attr"`
	Skipped    int             `xml:"skipped,attr"`
	Time       string          `xml:"time,attr"`
	Timestamp  string          `xml:"timestamp,attr"`
	Properties []junitProperty `xml:"properties>property"`
	Cases      []junitCase     `xml:"testcase"`
}

type junitProperty struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type junitCase struct {
	Name      string        `xml:"name,attr"`
	Classname string        `xml:"classname,attr"`
	Time      string        `xml:"time,attr"`
	Failure   *junitProblem `xml:"failure,omitempty"`
	Error     *junitProblem `xml:"error,omitempty"`
	Skipped   *struct{}     `xml:"skipped,omitempty"`
}

type junitProblem struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

// JUnit renders one test suite with one case per path.
func JUnit(result Result) ([]byte, error) {
	if result.ReportVersion != Version {
		return nil, fmt.Errorf("reportVersion %d: expected %d", result.ReportVersion, Version)
	}
	suite := junitSuite{Name: result.Scenario.Application, Tests: len(result.Paths), Time: seconds(result.EndedAt.Sub(result.StartedAt)), Timestamp: result.StartedAt.UTC().Format(time.RFC3339), Properties: []junitProperty{{Name: "toolVersion", Value: result.ToolVersion}, {Name: "targetType", Value: result.Scenario.TargetType}, {Name: "strategy", Value: result.Scenario.Strategy}, {Name: "versions", Value: strings.Join(result.Scenario.Versions, ", ")}, {Name: "manifestSHA256", Value: result.ManifestSHA256}}}
	for _, path := range result.Paths {
		var elapsed time.Duration
		for _, phase := range path.Phases {
			elapsed += phase.Duration
		}
		item := junitCase{Name: path.ID, Classname: result.Scenario.Application, Time: seconds(elapsed)}
		switch path.Status {
		case runner.Passed:
		case runner.Failed:
			suite.Failures++
			item.Failure = &junitProblem{Message: failureMessage(path), Text: path.Message}
		case runner.Error:
			suite.Errors++
			item.Error = &junitProblem{Message: failureMessage(path), Text: path.Message}
		case runner.Skipped:
			suite.Skipped++
			item.Skipped = &struct{}{}
		default:
			return nil, fmt.Errorf("path %q: unknown state %q", path.ID, path.Status)
		}
		suite.Cases = append(suite.Cases, item)
	}
	data, err := xml.MarshalIndent(junitSuites{Suites: []junitSuite{suite}}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("render JUnit XML: %w", err)
	}
	return append(append([]byte(xml.Header), data...), '\n'), nil
}

func failureMessage(path Path) string {
	parts := []string{path.FailurePhase}
	if path.FailureHop > 0 {
		parts = append(parts, fmt.Sprintf("hop %d", path.FailureHop))
	}
	if path.FailureStep != "" {
		parts = append(parts, "step "+path.FailureStep)
	}
	location := strings.TrimSpace(strings.Join(parts, " "))
	if path.Message == "" {
		return location
	}
	return location + ": " + path.Message
}

func seconds(value time.Duration) string {
	return strconv.FormatFloat(value.Seconds(), 'f', 3, 64)
}
