# Seed at visited versions and separate history

## Status

Accepted

## Context

Data written by an old release may fail a later upgrade even when freshly
seeded data passes. A path needs to create data at selected versions and may
need to age it through versions before the path under evaluation begins.

## Decision

Seed steps may name `at`, a listed version. The runner runs the step after
health passes when that version is visited. An untagged seed runs after the
initial installation. A path skips seeds tagged for versions it never
visits. `paths.history` lists older versions in order; each path takes only
entries before its `from`, installs the earliest one, and upgrades through
the others to `from` before running its rehearsed hops.

Mark history phases in the result and display them separately from the
rehearsed path. A failure in history has `error` status because the path
under evaluation was never reached.

## Consequences

Existing manifests retain their phase sequence. New manifests can build
data at several releases without duplicating every upgrade path.
