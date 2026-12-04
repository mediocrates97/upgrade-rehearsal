# Run SQL through the database CLI

## Status

Accepted

## Context

Seed and assertion steps need database access without publishing a database port or bundling drivers.

## Decision

Run SQL with the database's own CLI inside its container, supporting PostgreSQL first.

## Consequences

The binary stays small and the database remains private to the environment. We accept dependence on a CLI in the container and separate integration work for each database engine.
