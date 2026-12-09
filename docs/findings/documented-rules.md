# Documented upgrade rules

Some applications refuse an upgrade that skips a major version, and say so in their upgrade instructions. Each rehearsal below ran the skipped upgrade and the documented route side by side.

## Nextcloud

- **Versions:** 32.0.15 to 34.0.6, directly and through 33.0.11.
- **Data:** Synthetic WebDAV files checked by SHA-256 content hash.
- **Database:** PostgreSQL 16.
- **Result:** The direct route failed at the application's major-version skip guard. The route through 33.0.11 passed and preserved the checked files. See the [upgrade manual](https://docs.nextcloud.com/server/stable/admin_manual/maintenance/upgrade.html#approaching-upgrades), [scenario](../../examples/real-world/nextcloud/README.md), [direct report](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-nextcloud-direct.html), and [documented-route report](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-nextcloud-rehearsal.html).

## authentik

- **Versions:** 2026.5.9 to 2026.11.0, directly and through 2026.8.7.
- **Data:** Synthetic users, groups, and applications, with selected API fields and memberships compared after the upgrade.
- **Database:** PostgreSQL 16.
- **Result:** The direct route failed at the application's major-version skip guard. The route through 2026.8.7 passed and preserved the checked records. See the [release notes](https://docs.goauthentik.io/releases/2026.11/#upgrading), [scenario](../../examples/real-world/authentik/README.md), [direct report](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-authentik-direct.html), and [documented-route report](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-authentik-rehearsal.html).

## Limits

Each result covers one source-to-target pair and one synthetic dataset. These runs did not test production data volumes, external integrations, or every supported deployment. Upgrade Rehearsal is not affiliated with these projects.
