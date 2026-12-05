# Run SQL through the database CLI

## Status

Accepted

## Context

Seed and assertion steps need database access without publishing a database port or bundling drivers.

## Decision

Run SQL with the database's own CLI inside its container. PostgreSQL is the
default. MySQL and MariaDB use their corresponding clients. A fixed shell
launcher streams configured environment values through stdin, exports them
inside the container, and invokes the client with its argument vector.
The client reads the remaining SQL from stdin.

## Consequences

The binary stays small and the database remains private to the environment. We accept dependence on a CLI in the container and separate integration work for each database engine.
