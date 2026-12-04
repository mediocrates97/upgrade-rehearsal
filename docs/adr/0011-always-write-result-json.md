# Always write result.json for a run

## Status

Accepted

## Context

The format flag selects human and CI views, while ADR 6 makes `result.json`
the source of truth for regenerating those views. Omitting JSON would leave a
run that could not be rendered again without rerunning Docker.

## Decision

Every `rehearse run` writes `result.json`. The `--format` list selects
additional JUnit, HTML and Markdown files; `json` is accepted explicitly for
consistency with the documented format list.

## Consequences

Every run remains reproducible as reports without Docker. A run requesting only
JUnit still has one extra JSON file in its output directory.
