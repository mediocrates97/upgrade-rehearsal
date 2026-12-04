# ADR 0010: Use jsonschema v6 in schema tests

Status: Accepted (2026-12-05)

The published JSON Schema needs to be checked against real YAML fixtures.
Use `github.com/santhosh-tekuri/jsonschema/v6` only in tests. Its repository
was active and not archived when checked on 2026-12-05; the library is
Apache-2.0 licensed. It supports the JSON Schema 2020-12 dialect used here.

This adds a dependency to test the editor contract without adding a schema
validator to the `rehearse` binary. Go validation remains the source of
actionable semantic and file diagnostics.

Source: https://github.com/santhosh-tekuri/jsonschema
