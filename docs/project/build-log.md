# Build log

This records how the project was built.

The work is split into segments. Each segment is one GitHub milestone with the same name, and each task in a segment is one issue and one pull request. Live status is on the [milestones page](https://github.com/mediocrates97/upgrade-rehearsal/milestones); this file describes the plan.

## Segments

| Segment (milestone name) | Outcome | Release |
|---|---|---|
| S0 Bootstrap | Repository, settings, branch rules, charter, architecture, community files | |
| S1 Skeleton and CI | Go module, `rehearse version`, lint, tests and security checks on every pull request | |
| S2 Manifest | `rehearsal.yaml` types, strict loading, validation, JSON Schema, `rehearse validate` | |
| S3 Path planner | Versions expanded into upgrade paths, `rehearse plan` | |
| S4 Compose target | Command runner, target interface, Docker Compose target, `rehearse doctor` | |
| S5 Steps and assertions | `exec`, `http` and `sql` steps, health gate | |
| S6 Runner | One path through all phases, failure bundles, redaction, `rehearse run` | |
| S7 Reports | JSON, JUnit XML, HTML matrix, Markdown upgrade-path table | |
| S8 Demo app and e2e | Demo application with a skip-version break, end-to-end test, quickstart | |
| S9 First release | GoReleaser, release workflow with provenance, install docs | v0.1.0 |
| S10 CI integrations | GitHub Action, GitLab CI template, CI guides | next minor |
| S11 Real-world rehearsals | Three open-source applications rehearsed, findings published | |
| S12 Helm target | Helm charts on a local cluster | |
| S13 Launch readiness | Scorecard, complete README and docs, governance, comparison page | next minor |

## Proof phase

Run `rehearse` on real software to see whether it reproduces documented upgrade rules and finds undocumented breaks. Publish the scenarios and evidence so readers can distinguish application behavior from limits of the tool and its test data.

| Segment (milestone name) | Outcome | Release |
|---|---|---|
| S14 Review and hardening | Independent code review, fixes, provenance file on releases | v0.3.1 |
| S15 Per-version config | Per-version compose files and environment, step retries, image digests in reports | v0.4.0 |
| S16 Scenario toolkit | MySQL and MariaDB steps, scenario template, authoring guide | |
| S17 Known-answer rehearsals | Two applications with documented upgrade rules | |
| S18 Wide-range rehearsals | Three applications across major versions with realistic data | |
| S19 Publish proof | Public results site, evidence summary | v0.5.0 |

## Value phase

Find upgrade failures that depend on real data and real configuration. Test unreleased builds against those scenarios so maintainers can fix failures before shipping.

| Segment (milestone name) | Outcome |
| --- | --- |
| S20 Replay real bugs | Real upgrade bugs from project histories, reproduced |
| S21 Matrix dimensions | Candidate builds, variants, staged seed data, downtime per hop |
| S22 Clone mode | Rehearse an upgrade on a copy of a running instance |
| S23 Upgrade radar | Daily public rehearsal of the newest releases |
| S24 Chart upgrade paths | Helm chart upgrades across versions and values |
| S25 Adoption | Container image, `rehearse init`, vendor and update guides |

## Order and dependencies

Segments run in order. Each one leaves `main` green and releasable. S10 needs the release from S9, because the action downloads a released binary.

## After these segments

Ideas that are not planned in detail yet. Each needs an issue and, where it changes the design, an ADR.

- Mixed-version mode for rolling deployments: old application code against the new schema, and application rollback.
- Parallel path execution.
- Snapshot-based seed data.
- A check that fails a rehearsal when the application makes unexpected outbound network calls.
