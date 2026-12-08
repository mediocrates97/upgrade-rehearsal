# Reproduced upgrade failures

Compare reported historical failures with affected and corrected application releases.

## authentik

- **Versions:** 2026.5.6 through 2026.5.7 to affected 2026.8.2 or corrected 2026.8.3.
- **Data:** Synthetic users, groups, and applications prepared before the final hop.
- **Database:** PostgreSQL.
- **Result:** The affected route stopped at the [reported migration dependency error](https://github.com/goauthentik/authentik/issues/25996). The corrected route passed. See the [upstream fix](https://github.com/goauthentik/authentik/pull/26209), [scenario](../../examples/replays/authentik-migration-order/README.md), and [observed result](../../examples/replays/authentik-migration-order/observed.json).

## Gitea

- **Versions:** 1.20.5 to affected 1.21.0 or corrected 1.21.2.
- **Data:** A synthetic user and repository with a nullable repository size modeled in the disposable older database.
- **Database:** SQLite.
- **Result:** The affected route stopped at migration 263, matching the [reported constraint error](https://forum.gitea.com/t/failed-upgrade-from-1-20-5-1-21-0/8151). The corrected route passed and kept the repository readable. See the [upstream correction](https://github.com/go-gitea/gitea/pull/28336), [scenario](../../examples/replays/gitea-null-size/README.md), and [observed result](../../examples/replays/gitea-null-size/observed.json).

## Miniflux

- **Versions:** 2.2.19 to affected 2.3.0 or corrected 2.3.3.
- **Data:** A synthetic feed and an orphaned removed entry prepared in a disposable database.
- **Database:** PostgreSQL.
- **Result:** The affected route stopped at migration 127, matching the [reported foreign-key error](https://github.com/miniflux/v2/issues/4432). The corrected route passed. See the [upstream fix](https://miniflux.app/releases/2.3.3.html), [scenario](../../examples/replays/miniflux-orphaned-entries/README.md), and [observed result](../../examples/replays/miniflux-orphaned-entries/observed.json).

## Limits

These scenarios model the reported failure conditions with synthetic data. They do not reconstruct each user's complete database history or establish behavior for other deployments. The [public reports](https://mediocrates97.github.io/upgrade-rehearsal/) retain per-path logs and image digests. Upgrade Rehearsal is not affiliated with these projects.
