# Use a strict, versioned YAML manifest

## Status

Accepted

## Context

Upgrade scenarios need to be reviewed in pull requests and interpreted consistently by the runner.

## Decision

Describe scenarios in `rehearsal.yaml`, require an API version, and reject unknown fields during decoding.

## Consequences

Scenarios remain readable and typos fail loudly. We accept YAML's parsing complexity and the need to manage schema evolution explicitly.
