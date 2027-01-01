# Rehearse with copies of Compose volumes

## Status

Accepted

## Context

Some migration failures depend on data already present in a deployed
application. Synthetic seed steps cannot capture every relevant state.
Testing the upgrade must leave the source containers and their data
untouched.

## Decision

Clone mode discovers an explicitly named Compose project through Docker
container and volume inspection. It requires a running service and
Compose-owned named volumes using the default local driver without driver
options. It ignores one-off containers and ephemeral tmpfs mounts. Bind,
anonymous, and externally managed data mounts are outside this mode.

The rehearsal configuration is supplied separately. A path uses a new
Compose project and fresh volumes, matched to the source by their logical
Compose keys. A network-disabled helper mounts each source volume
read-only with Docker copy-up disabled. Upgrade and teardown use only the
clone project. The clone configuration has separate storage and networks.

## Consequences

The source keeps running. A filesystem copy from a volume being written
is not an atomic database snapshot. The operator must arrange a consistent
copy window or use an application-consistent export for workloads that
require one. Clone runs can contain sensitive data, including in reports
and diagnostics, so their output belongs with the operator.
