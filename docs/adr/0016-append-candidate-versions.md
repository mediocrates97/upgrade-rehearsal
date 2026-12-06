# Append candidate versions at invocation time

## Status

Accepted

## Context

An unreleased build has an image tag or chart version, but is not part of the
manifest's released version list. Editing a shared scenario for each pull
request build would make its baseline unstable.

## Decision

`plan` and `run` accept `--candidate VERSION` and append it to the loaded
manifest in memory. The candidate becomes `paths.to`, even when the manifest
names a different target. It copies the last listed version's Compose file
and environment. `--candidate-compose-file` replaces that file, and repeated
`--candidate-env KEY=VALUE` entries replace or add environment keys. Those
overrides require a Compose target. The resulting manifest passes ordinary
validation before planning or running. Helm candidates use the same chart
and version mapping as other Helm versions.

## Consequences

Existing manifests and path IDs are unchanged without the flag. With a
candidate, path IDs use its appended position and the previous target may
become a source path. The on-disk manifest is not modified.
