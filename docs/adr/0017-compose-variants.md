# Represent variants as Compose layers

## Status

Accepted

## Context

The same upgrade path can behave differently with another database or
deployment setting. Duplicating a manifest for each configuration makes the
paths and checks diverge.

## Decision

Keep `rehearsal/v1alpha1` and add an optional list of named variants. A
variant may add Compose files after the selected version's file, in order,
and override environment values. Names are unique, lowercase path-safe
labels. The selected version's settings still apply; variant environment
values have higher precedence. The Compose version variable remains
reserved for the tool. Variants require a Compose target.

Seed steps, health checks and assertions may select variants with a
nonempty `onlyVariants` list. The list references declared names. Hooks run
for every variant.

## Consequences

Existing manifests behave as before. A manifest can express multiple
deployment configurations while sharing its version history and upgrade
checks. The planner and runner will consume these declarations when matrix
expansion is added in the next task.
