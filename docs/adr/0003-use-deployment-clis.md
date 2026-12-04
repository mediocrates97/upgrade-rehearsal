# Drive deployment tools through their CLIs

## Status

Accepted

## Context

Compose, Helm, and kubectl already expose the operations the runner needs. Their Go libraries would enlarge the dependency tree and couple us to internals.

## Decision

Invoke the installed `docker compose`, `helm`, and `kubectl` CLIs through `internal/execx` using argument slices.

## Consequences

Commands match what users can run by hand, and dependencies stay small. We accept external tool installation, version differences, and the need to capture subprocess failures carefully.
