# Isolate paths and run sequentially

## Status

Accepted

## Context

Each upgrade path must start with clean state. Compose files may publish fixed host ports.

## Decision

Give every path its own environment and run paths one at a time by default.

## Consequences

Results cannot leak state between paths and fixed ports remain usable. We accept longer matrix runs until safe parallel execution is designed.
