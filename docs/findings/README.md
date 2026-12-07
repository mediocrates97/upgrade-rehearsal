# Proof-phase evidence

Upgrade Rehearsal reproduced two documented upgrade requirements. It found no undocumented upgrade failures. A pass covers that scenario only. Upgrade Rehearsal is not affiliated with the projects rehearsed.

- [Original real-world rehearsals](2026-12.md) describe the smaller Gitea, Miniflux and Listmonk scenarios.
- [Known answers](known-answers.md) compare Nextcloud and authentik against their published upgrade rules.
- [Wide ranges](2026-12-wide-range.md) compare direct and stepwise paths with richer data.
- [Gitea database matrix](2026-12-wide-range.md#gitea-database-matrix-segment-21) adds SQLite, PostgreSQL and MariaDB with staged seeding and history hops.
- [Public matrices](https://mediocrates97.github.io/upgrade-rehearsal/) show the datasets, dates, resolved image digests and per-path results. See [how the reports are published](../project/publication.md).

## Verified counts

The proof snapshot uses the post-fix AMD64 [wide-range run](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47582770305) and [paired known-answer run](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47582775859) of 2026-12-05 UTC. Each direct or stepwise execution counts once. The [separate weekly regression run](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47582764793) passed 13 paths, with zero failures or errors.

| Application or measure | Versions and tested data | Run | Passed | Failed | Errored | Evidence |
| --- | --- | ---: | ---: | ---: | ---: | --- |
| Gitea | 8 versions, 1.26.4–28.4.0. An organisation, two repositories and their collaboration objects, release attachment, webhook and SSH key. | 14 | 14 | 0 | 0 | [Direct](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-gitea-direct.html) · [Stepwise](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-gitea-stepwise.html) |
| Miniflux | 9 versions, 2.2.9–2.3.6. Two local feeds, 12 entries, read and starred states, categories, a second user and an API key. | 16 | 16 | 0 | 0 | [Direct](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-miniflux-direct.html) · [Stepwise](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-miniflux-stepwise.html) |
| Listmonk | 9 versions, v4.1.0–v6.2.0. Two lists, 24 subscribers, two templates and three campaigns, including delivery to local Mailpit. | 16 | 16 | 0 | 0 | [Direct](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-listmonk-direct.html) · [Stepwise](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-listmonk-stepwise.html) |
| Nextcloud | 32.0.15, 33.0.11 and 34.0.6. 27 synthetic files seeded and checked through WebDAV. | 2 | 1 | 1 | 0 | [Direct](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-nextcloud-direct.html) · [Documented stop](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-nextcloud-rehearsal.html) |
| authentik | 2026.5.9, 2026.8.7 and 2026.11.0. 15 users, three groups and three applications seeded and checked through the API. | 2 | 1 | 1 | 0 | [Direct](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-authentik-direct.html) · [Documented stop](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-authentik-rehearsal.html) |
| **Proof snapshot** | **5 applications, 32 application-version entries** | **50** | **48** | **2** | **0** | No skipped paths |
| Documented requirement rediscovered | 2. For each direct known-answer route, this path did not pass in this scenario. The application logged its published skip guard. | | | | | [Logs and rules](known-answers.md) |
| Other non-passing classifications | 0 suspected application defects, 0 tool limitations and 0 scenario problems in this snapshot. Seven preliminary runs did not pass because of scenario problems, corrected before the snapshot. | | | | | [Preliminary results](2026-12-wide-range.md) |
| Engine findings | 0 new defects identified by these application trials. Two findings from the independent review were fixed before the snapshot: cut-off assertion output and Docker failures accepted as expected command exits. | | | | | [Output handling](https://github.com/mediocrates97/upgrade-rehearsal/pull/202) · [Docker exit handling](https://github.com/mediocrates97/upgrade-rehearsal/pull/203) |

## What this shows

- Both known-answer fixtures rejected the direct major skip in the upgrade phase and preserved the checked data through the documented stop.
- All 46 wide-range paths preserved the objects each fixture checked. Gitea and Listmonk crossed major boundaries. Miniflux covered an 18-month range within major version 2.
- The post-fix Actions matrices matched the earlier matrices. The wide-range trials also completed on a Mac with Docker Desktop.

## What remains untested

- Production data volumes, rolling deployments, external integrations and database major upgrades.
- The Miniflux 1.x-to-2.x migration, which uses a separate import and is limited to bookmarked entries. The available 1.x image uses an obsolete manifest format.
- Whether a realistic, currently supported application scenario can expose an undocumented upgrade failure.

## What would extend the evidence

- Repeat with representative anonymized data, production-like persistence and application-specific assertions.
- Add engine-specific database major migration fixtures and verify their documented backup and restore procedures.
- Agree on the scenario and expected outcomes with a maintainer, then reproduce unexpected results independently on clean runners.
