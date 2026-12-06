# Historical bug replay evidence

Three synthetic scenarios reproduced an upstream upgrade failure and then passed on a corrected release. Each row below is **one recorded final local execution**. Preparatory fixture and image-pull attempts are described in the scenario notes and are outside these counts. The [public results](https://mediocrates97.github.io/upgrade-rehearsal/) show scheduled executions, workflow attempt numbers, exact migration signatures, dates, and resolved image digests. The scheduled workflow runs both variants monthly on the second day at 06:13 UTC; it also supports manual dispatch.

| Scenario | Affected execution | Corrected execution | Recorded final executions | Evidence |
|---|---|---|---:|---|
| authentik migration order | 2026.5.6 → 2026.5.7 → 2026.8.2: failed at migration consistency check | 2026.5.6 → 2026.5.7 → 2026.8.3: passed | 2 (one per variant) | [Prediction](../../examples/replays/authentik-migration-order/expected.json) · [Observation](../../examples/replays/authentik-migration-order/observed.json) · [Scenario notes](../../examples/replays/authentik-migration-order/README.md) |
| Gitea nullable size | 1.20.5 → 1.21.0: migration 263 error in logs; health gate timed out | 1.20.5 → 1.21.2: passed | 2 (one per variant) | [Prediction](../../examples/replays/gitea-null-size/expected.json) · [Observation](../../examples/replays/gitea-null-size/observed.json) · [Scenario notes](../../examples/replays/gitea-null-size/README.md) |
| Miniflux orphaned entries | 2.2.19 → 2.3.0: failed at migration 127 | 2.2.19 → 2.3.3: passed | 2 (one per variant) | [Prediction](../../examples/replays/miniflux-orphaned-entries/expected.json) · [Observation](../../examples/replays/miniflux-orphaned-entries/observed.json) · [Scenario notes](../../examples/replays/miniflux-orphaned-entries/README.md) |

The scheduled replay workflow checks the path state, exit code, failure phase and hop, and the exact upstream error in the captured logs. Its artifacts retain full `result.json` reports and failure bundles. The site removes command output and diagnostics before rendering reports, and links to the source run for full evidence. If any required result, matching log signature, or image digest is missing, publication stops.

A pass covers only the named versions and synthetic data. Upgrade Rehearsal is not affiliated with these projects.
