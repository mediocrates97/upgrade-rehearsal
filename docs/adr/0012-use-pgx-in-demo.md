# Use pgx in the standalone demo module

## Status

Accepted

## Context

The demo needs a PostgreSQL driver to exercise a real skipped-release data
migration.

## Decision

Use [`github.com/jackc/pgx/v5/stdlib`](https://github.com/jackc/pgx)
through Go's `database/sql` interface. Keep the demo in its own Go module
and track it in Dependabot.

## Consequences

This lets the demo test real PostgreSQL behavior without adding a driver to
the `rehearse` binary. It adds a second module to update and maintain.
