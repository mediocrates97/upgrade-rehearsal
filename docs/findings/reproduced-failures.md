# Reproduced upgrade failures

Each failure on this page reached users of the project and was later fixed by it. A rehearsal recreates the data the failure depends on, then upgrades twice: to the release where users hit the failure, and to the release that fixed it. A result counts only when the affected run matches the reported migration and error, and the corrected run passes.

## authentik 2026.8.2

Users upgrading to 2026.8.2 found that authentik stopped at startup. A migration their database had already applied had since gained a prerequisite the database had never seen, and Django's migration consistency check refused to continue ([report](<https://github.com/goauthentik/authentik/issues/25996>)).

The rehearsal installs 2026.5.6 on PostgreSQL, creates synthetic users, groups and applications through authentik's API, and upgrades to 2026.5.7 so that the application records the migration itself. It then upgrades to 2026.8.2.

That last upgrade stopped with the error from the report, naming the same two migrations. The same route to 2026.8.3, which carries the [fix](<https://github.com/goauthentik/authentik/pull/26209>), passed every check.

[Scenario](../../examples/replays/authentik-migration-order/README.md) · [Recorded result](../../examples/replays/authentik-migration-order/observed.json)

## Gitea 1.21.0

Users upgrading from 1.20.5 to 1.21.0 reported that migration 263 failed with `NOT NULL constraint failed: repository.git_size` ([report](<https://forum.gitea.com/t/failed-upgrade-from-1-20-5-1-21-0/8151>)). The repositories involved had an empty size, left by much older releases.

The rehearsal installs 1.20.5 on SQLite and creates a user and a repository. A fresh 1.20.5 database no longer accepts an empty size, so the scenario relaxes that column in its own disposable database and empties the size of one repository. It then upgrades to 1.21.0.

Gitea 1.21.0 never came up, and its log shows migration 263 and the error from the report. The same upgrade to 1.21.2, which carries the [correction](<https://github.com/go-gitea/gitea/pull/28336>), passed, and the repository stayed readable.

[Scenario](../../examples/replays/gitea-null-size/README.md) · [Recorded result](../../examples/replays/gitea-null-size/observed.json)

## Miniflux 2.3.0

Users upgrading from 2.2.19 to 2.3.0 reported that migration 127 failed when the database held an entry whose feed no longer existed ([report](<https://github.com/miniflux/v2/issues/4432>)).

The rehearsal installs 2.2.19 on PostgreSQL and creates one entry from a local feed. Before the upgrade it marks the entry as removed and deletes the feed, which leaves the entry orphaned. It then upgrades to 2.3.0.

The upgrade failed at migration 127 with the reported `entry_tombstones_feed_id_fkey` error. The same upgrade to [2.3.3](<https://miniflux.app/releases/2.3.3.html>), which removes such entries instead of failing on them, passed.

[Scenario](../../examples/replays/miniflux-orphaned-entries/README.md) · [Recorded result](../../examples/replays/miniflux-orphaned-entries/observed.json)

## Limits

Each scenario recreates the one condition its report describes, using synthetic data. It does not rebuild the reporter's whole database or its history, and it says nothing about other deployments. The [public reports](<https://mediocrates97.github.io/upgrade-rehearsal/>) list image digests and link to the runs that contain the failure logs. Upgrade Rehearsal is not affiliated with these projects.
