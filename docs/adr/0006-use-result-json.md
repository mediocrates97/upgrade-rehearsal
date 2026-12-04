# Make result.json the source of truth

## Status

Accepted

## Context

Users need several report formats and may want to regenerate a report after a run.

## Decision

Write a versioned `result.json` record of each run; render HTML, JUnit XML, and Markdown from that record.

## Consequences

Reports can be recreated or extended without rerunning an upgrade. We accept the work of maintaining a stable result schema and handling older versions.
