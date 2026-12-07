# Reuse local Compose images before pulling

## Status

Accepted

## Context

The demo and source-built projects tag images locally. An unconditional
`docker compose pull` attempts a registry pull even when the image is already
present, so valid local rehearsals fail before install.

## Decision

Run `docker compose pull --policy missing` before `up`. Docker Compose then
uses local images and still reports absent images as environment failures.

## Consequences

This preserves the separate pull step and the missing-tag diagnostic while
making locally built images usable.
