# ADR 0012: Use pgx in the standalone demo module

Status: Accepted (2026-12-05)

The demo needs a PostgreSQL driver to exercise a real skipped-release data
migration. Use `github.com/jackc/pgx/v5/stdlib` through Go's `database/sql`
interface. The pgx repository is active and not archived as checked on
2026-12-05. Keep the demo in its own Go module and track it in Dependabot.

This lets the demo test real PostgreSQL behavior without adding a driver to
the `rehearse` binary. It adds a second module to update and maintain.

Source: https://github.com/jackc/pgx
