# Results

Find the upgrade failures `rehearse` reproduced, the documented rules it confirmed, and the application paths it checked.

## Reproduced upgrade failures

Three synthetic scenarios reproduced failures reported in project histories. Each affected release failed at the reported migration or startup check. Each corrected release passed with the same prepared data. These are historical failures fixed by the projects.

| Application | Affected upgrade | Reported failure | Corrected release | Evidence |
| --- | --- | --- | --- | --- |
| authentik | 2026.5.6 → 2026.5.7 → 2026.8.2 | Migration dependency check | 2026.8.3 | [Report](https://github.com/goauthentik/authentik/issues/25996) · [Replay](reproduced-failures.md) |
| Gitea | 1.20.5 → 1.21.0 | Migration 263, nullable repository size | 1.21.2 | [Report](https://forum.gitea.com/t/failed-upgrade-from-1-20-5-1-21-0/8151) · [Replay](reproduced-failures.md) |
| Miniflux | 2.2.19 → 2.3.0 | Migration 127, orphaned entry | 2.3.3 | [Report](https://github.com/miniflux/v2/issues/4432) · [Replay](reproduced-failures.md) |

## Documented upgrade rules

The [Nextcloud manual](https://docs.nextcloud.com/server/stable/admin_manual/maintenance/upgrade.html#approaching-upgrades) requires each major release in sequence. A direct 32.0.15 → 34.0.6 upgrade failed with the application's skip guard. The route through 33.0.11 passed and preserved the 27 checked files.

The [authentik release notes](https://docs.goauthentik.io/releases/2026.11/#upgrading) also require sequential major releases. A direct 2026.5.9 → 2026.11.0 upgrade failed with its skip guard. The route through 2026.8.7 passed and matched all 21 checked API records. [Read both route comparisons](documented-rules.md).

## Applications rehearsed

The [application results](applications.md) cover Gitea, Miniflux and Listmonk across selected versions, synthetic data and direct and stepwise upgrades. Smaller scenarios checked direct paths. In the post-fix AMD64 [wide-range run](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47582770305), 46 paths passed; 46 also passed on Docker Desktop. A [separate weekly regression run](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47582764793) passed 13 paths without failure or error. The [paired documented-rules run](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47582775859) had two direct-route stops. The combined proof snapshot had 48 passes, two failures, no errors or skips across 50 executions and 32 application-version entries.

The later Gitea database matrix used SQLite, PostgreSQL 17 and MariaDB 11.4. All 42 local and 42 Actions paths passed with staged data and history hops. Its [matrix fixture](../../examples/real-world/gitea/wide-range/README.md) and [public reports](https://mediocrates97.github.io/upgrade-rehearsal/) show the checked objects and per-path details.

## What these results show

Each result covers its named versions, synthetic data, database and assertions. A pass does not establish support for production data volumes, rolling deployments, external integrations or database major upgrades. The Miniflux 1.x-to-2.x move uses a separate import limited to bookmarked entries; the archived 1.2.4 image could not be used as a Compose upgrade on the tested Docker Desktop. The runs do not establish whether a currently supported application scenario exposes an undocumented failure. Upgrade Rehearsal is not affiliated with the projects rehearsed.

## Live results

The [public results site](https://mediocrates97.github.io/upgrade-rehearsal/) shows reports, source runs, image digests and per-path evidence. See [how reports are published](../project/publication.md).
