# Use jsonschema v6 in schema tests

## Status

Accepted

## Context

The published JSON Schema needs to be checked against real YAML fixtures.

## Decision

Use [`github.com/santhosh-tekuri/jsonschema/v6`](https://github.com/santhosh-tekuri/jsonschema)
only in tests. The Apache-2.0-licensed library supports the JSON Schema
2020-12 dialect used here.

## Consequences

This adds a dependency to test the editor contract without adding a schema
validator to the `rehearse` binary. Go validation remains the source of
actionable semantic and file diagnostics.
