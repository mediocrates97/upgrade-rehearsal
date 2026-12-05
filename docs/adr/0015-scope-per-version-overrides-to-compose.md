# Scope per-version overrides to Compose deployment settings

## Status

Accepted

## Context

Release histories can change the services and environment needed to boot.
Using only a version tag forces authors to flatten those differences into
one Compose file, which can hide the upgrade they need to test.

## Decision

Keep `rehearsal/v1alpha1`. A version can be a string or an object with a
`name`, a replacement Compose file, and an environment map. Keep a default
file and `versionEnv` on the target. Compose receives the target-wide extra
environment followed by per-version overrides. Both maps reserve `versionEnv`.
Resolve each file relative to the manifest. Planning and reports continue
to use names in manifest order.

The overrides apply only to Compose. The target type, project isolation,
version variable name, paths, hooks, assertions, and timeouts stay common
to the scenario. Helm has its own version modes and retains its current
configuration model. Compose settings are inputs to the existing trusted
Docker process boundary.

## Consequences

Existing manifests work unchanged. Two releases can use different Compose
definitions but still share a project and its persistent volumes. Authors
must keep compatible service and volume names wherever continuity matters.
