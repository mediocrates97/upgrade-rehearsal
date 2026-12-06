# Wide-range upgrade rehearsals, December 2026

## Gitea database matrix, Segment 21

The expanded Gitea fixture runs seven starting versions by three database
backends, with direct and stepwise strategies. Each path installs and seeds
synthetic data at 1.26.4, carries it through history hops to its selected
starting version, and then rehearses the upgrade to 28.4.0. SQLite uses the
original named data volume; PostgreSQL 17 and MariaDB 11.4 use separate named
database volumes. API objects, Git commits, the attachment hash, database
repository counts and Gitea doctor checks are verified. The fixture does not
exercise database engine migrations or production-scale data.

The local run used Docker Desktop 29.10.1 on Linux ARM64. The separate
[GitHub Actions run](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47687572588)
uses Linux AMD64. A path passes only when its final
assertions pass; a history failure is an error rather than an upgrade finding.
See the [matrix fixture](../../examples/real-world/gitea/wide-range/README.md)
and the [public direct](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-gitea-direct.html)
and [stepwise](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-gitea-stepwise.html)
reports for per-path details and image digests. Downtime in those reports was
measured on each runner and this synthetic data set; it is not a production
availability estimate.

| Backend | Local direct | Local stepwise | Actions direct | Actions stepwise |
| --- | ---: | ---: | ---: | ---: |
| SQLite | 7 passed | 7 passed | 7 passed | 7 passed |
| PostgreSQL | 7 passed | 7 passed | 7 passed | 7 passed |
| MariaDB | 7 passed | 7 passed | 7 passed | 7 passed |

All 42 local and 42 Actions path executions passed. There were zero
non-passing paths to classify and no suspected application defects.

## Earlier proof snapshot

We ran the same seed and assertions on every selected starting release, then compared direct and stepwise upgrades to the target. A path starts with a fresh install and keeps that project's data through every hop. The weekly smoke scenarios remain separate from these larger matrices.

| Platform | Paths | Passed | Failed | Errored | Skipped |
| --- | ---: | ---: | ---: | ---: | ---: |
| Docker Desktop | 46 | 46 | 0 | 0 | 0 |
| GitHub Actions | 46 | 46 | 0 | 0 | 0 |

No path in the final matrices was non-passing. Seven preliminary path failures were scenario problems, detailed below. The legacy Miniflux image check was outside either matrix.

Times below are the reported phase durations summed for each path. They include install, seed, upgrade, assertions and teardown. Image pulls on a cold runner can increase the first path's duration. The reports also include the hop versions, individual phase timing and resolved image digests. [Manual workflow run and artifacts](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47579213681)

## Gitea

We crossed from 1.x to 28.x, using 1.26.4, 1.27.0, 1.27.3, 28.0.0, 28.1.0, 28.2.0, 28.3.0 and 28.4.0. The new Compose file at 28.0.0 applies Gitea's documented outbound-policy change to the local webhook host. The project retains the same SQLite and Git data volume. The seed creates a maintainer, organisation, public and private repositories with HTTP-pushed commits, labelled issues and comments, a pull request, a release attachment, a webhook and an SSH key. We compare API records, commit history and the attachment hash, check SQLite counts, and run Gitea doctor. [Fixture and tagged sources](../../examples/real-world/gitea/wide-range/README.md) · [28.0.0 release notes](https://blog.gitea.com/release-of-28.0.0/)

All paths target `28.4.0`.

| From | Mac direct | Mac stepwise | CI direct | CI stepwise |
| --- | --- | --- | --- | --- |
| 1.26.4 | passed, 9.5 s | passed, 16.7 s | passed, 30.4 s | passed, 30.8 s |
| 1.27.0 | passed, 11.8 s | passed, 15.4 s | passed, 21.6 s | passed, 30.6 s |
| 1.27.3 | passed, 9.4 s | passed, 14.3 s | passed, 26.0 s | passed, 28.1 s |
| 28.0.0 | passed, 8.8 s | passed, 13.3 s | passed, 23.4 s | passed, 27.5 s |
| 28.1.0 | passed, 9.6 s | passed, 11.9 s | passed, 21.2 s | passed, 24.3 s |
| 28.2.0 | passed, 9.6 s | passed, 10.8 s | passed, 24.8 s | passed, 21.8 s |
| 28.3.0 | passed, 9.6 s | passed, 8.9 s | passed, 23.3 s | passed, 20.1 s |

Two preliminary direct paths from **1.26.4** and **1.27.3** stopped in the seed step that opens a pull request. Git receive-pack returned 200, then `POST /api/v1/repos/field-operations/field-guide/pulls` returned 404 from `mustAllowPulls`. Gitea's gate stays closed while the repository is marked empty. The fixture now waits for that endpoint to accept a read before sending the creation request. Both paths reached the upgrade and passed on a clean rerun. **Problem with our scenario.** [Seed correction and verification](https://github.com/mediocrates97/upgrade-rehearsal/pull/197) · [Tagged repository gate](https://github.com/go-gitea/gitea/blob/95ba37d9af58db7d9163f9e92e07b5eb4f792bbc/models/repo/repo.go)

## Miniflux

The tested versions span 18 months, from 2.2.9 through 2.2.16, 2.2.18, 2.2.19, 2.3.0, 2.3.2, 2.3.3, 2.3.4 and 2.3.6. We use two users, two categories, two local RSS feeds, 12 entries with read and starred state, and one API key. At the target we refresh both feeds, authenticate with the original key, compare API fields and row counts, and run the built-in health check. Version 2.2.18 requires the documented private-feed setting for the local fixture. Version 2.3.6 retains access with existing keys after migrating them to digests, which the API comparison verifies without recording the plaintext key. [Fixture and tagged sources](../../examples/real-world/miniflux/wide-range/README.md) · [Private-feed change](https://miniflux.app/releases/2.2.18.html) · [Key migration](https://miniflux.app/releases/2.3.6.html)

All paths target `2.3.6`.

| From | Mac direct | Mac stepwise | CI direct | CI stepwise |
| --- | --- | --- | --- | --- |
| 2.2.9 | passed, 10.5 s | passed, 19.1 s | passed, 26.3 s | passed, 28.5 s |
| 2.2.16 | passed, 22.6 s | passed, 17.8 s | passed, 19.5 s | passed, 27.1 s |
| 2.2.18 | passed, 29.3 s | passed, 16.4 s | passed, 19.5 s | passed, 25.6 s |
| 2.2.19 | passed, 22.8 s | passed, 15.3 s | passed, 19.4 s | passed, 24.2 s |
| 2.3.0 | passed, 18.5 s | passed, 14.1 s | passed, 19.5 s | passed, 22.3 s |
| 2.3.2 | passed, 10.6 s | passed, 12.8 s | passed, 19.2 s | passed, 20.9 s |
| 2.3.3 | passed, 10.6 s | passed, 11.7 s | passed, 19.0 s | passed, 19.2 s |
| 2.3.4 | passed, 10.5 s | passed, 10.5 s | passed, 18.9 s | passed, 17.7 s |

The v1-to-v2 boundary was **unavailable as a Compose image upgrade**. Docker Desktop 29.10.1 rejected the official archived 1.2.4 image with `media type "application/vnd.docker.distribution.manifest.v1+prettyjws" is no longer supported`. Upstream documents a separate PHP import into a new PostgreSQL schema that migrates only bookmarked entries. This was an image-availability check outside either matrix. [Fixture evidence](../../examples/real-world/miniflux/wide-range/README.md#major-version-limit) · [Migration guide](https://miniflux.app/docs/migration.html)

A preliminary direct probe from **2.2.9** stopped in the `beforeUpgrade` snapshot because `GET categories/3` returned 404. The oldest release exposes category details through the list. Selecting the original ID from that list let the same path pass. **Problem with our scenario.** [Fixture and verification](https://github.com/mediocrates97/upgrade-rehearsal/pull/198)

## Listmonk

We rehearsed v4.1.0, v5.0.0, v5.0.1, v5.0.2, v5.0.3, v5.1.0, v6.0.0, v6.1.0 and v6.2.0. Each seeded installation has two lists, 24 subscribers, two templates, and draft, scheduled and finished campaigns. Reserved synthetic addresses route to Mailpit. We compare 31 objects, including memberships, attributes, campaign state and send counts, and verify PostgreSQL row counts. The v6 variant switches the database hostname from the tagged v4 and v5 alias to the v6 service name while retaining PostgreSQL 17 and the same named data volume. [Fixture and tagged Compose files](../../examples/real-world/listmonk/wide-range/README.md) · [Upgrade guide](https://listmonk.app/docs/upgrade/)

All paths target `v6.2.0`.

| From | Mac direct | Mac stepwise | CI direct | CI stepwise |
| --- | --- | --- | --- | --- |
| v4.1.0 | passed, 21.9 s | passed, 35.4 s | passed, 37.9 s | passed, 42.0 s |
| v5.0.0 | passed, 17.9 s | passed, 24.4 s | passed, 24.6 s | passed, 40.1 s |
| v5.0.1 | passed, 16.5 s | passed, 22.8 s | passed, 24.5 s | passed, 32.5 s |
| v5.0.2 | passed, 16.5 s | passed, 21.7 s | passed, 25.1 s | passed, 30.8 s |
| v5.0.3 | passed, 16.5 s | passed, 20.4 s | passed, 22.7 s | passed, 28.6 s |
| v5.1.0 | passed, 16.4 s | passed, 19.2 s | passed, 22.4 s | passed, 31.7 s |
| v6.0.0 | passed, 14.1 s | passed, 15.5 s | passed, 20.1 s | passed, 21.2 s |
| v6.1.0 | passed, 14.1 s | passed, 14.2 s | passed, 20.2 s | passed, 19.0 s |

- Two preliminary direct probes from **v4.1.0** stopped during seed when the settings update triggered an asynchronous reload. API writes overlapped with the reload, and the second run reported `POST /api/subscribers: Remote end closed connection without response`. The fixture now waits for the application to announce its local SMTP messenger before writing any seed objects. **Problem with our scenario.**
- Preliminary direct paths from **v5.0.0** and **v5.0.1** stopped at the SMTP readiness step. The containers logged `initialized email (SMTP) messenger: @mail` while the fixture still expected the v4 verb `loaded`. Matching the common messenger address fixed the probe, and both versions passed through upgrade on fresh runs. **Problem with our scenario.** [Readiness correction and verification](https://github.com/mediocrates97/upgrade-rehearsal/pull/199)

## What the exercise taught us

A healthy HTTP server can still be processing a Git push or reloading configuration. Readiness checks tied to the exact operation prevented these seed races from being mistaken for upgrade regressions. The tag-specific Compose variants also exercised an outbound policy change, a private-feed setting and a database hostname change while keeping the data volume intact. The selected evidence exposed no engine defect requiring a fix.

Each scenario used one synthetic dataset, one persistence layout and the listed releases. Docker Desktop used Linux ARM64 and the manually dispatched workflow used Linux AMD64. We did not test production workloads, rolling deployments, external integrations or database major upgrades. The runs found no undocumented upgrade failure.

## For the owner to decide

There are no suspected upstream defects to report from these rehearsals.
