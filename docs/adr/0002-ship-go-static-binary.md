# Ship Go as a single static binary

## Status

Accepted

## Context

The runner must be easy to add to CI and drive tools in an ecosystem where Go is common.

## Decision

Implement `rehearse` in Go and distribute it as one static binary.

## Consequences

Users can install one executable without a runtime. We accept Go's build and binary size costs, and will keep dependencies small.
