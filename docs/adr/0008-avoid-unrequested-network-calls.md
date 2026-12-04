# Make no unrequested network calls

## Status

Accepted

## Context

The runner executes in other projects' CI and may handle sensitive test data.

## Decision

Do not add telemetry or make network calls beyond destinations requested by the manifest. External tools may fetch images as part of a declared run.

## Consequences

Users can understand the runner's network behavior from their scenario. We accept less usage data for product decisions and will rely on voluntary feedback.
