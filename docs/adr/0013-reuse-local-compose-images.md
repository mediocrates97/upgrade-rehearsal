# ADR 0013: Reuse local Compose images before pulling

Status: Accepted (2026-12-05)

The demo and source-built projects tag images locally. An unconditional
`docker compose pull` attempts a registry pull even when the image is already
present, so valid local rehearsals fail before install.

Run `docker compose pull --policy missing` before `up`. Docker Compose then
uses local images and still reports absent images as environment failures.
This preserves the separate pull step and the missing-tag diagnostic while
making locally built images usable.
