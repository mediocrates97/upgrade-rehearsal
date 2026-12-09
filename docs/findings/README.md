# Results

These pages record the upgrades `rehearse` has been run against and what each run showed. Every result links to its scenario, so you can run it yourself, and to a report with the logs and image digests.

## Upgrade failures reproduced

Three upgrade failures reached users of well-known projects and were later fixed. Each was rehearsed twice: to the release where users hit the failure, and to the release that fixed it.

| Project | Upgrade | Where it stopped | Passes on |
|---|---|---|---|
| authentik | 2026.5.6 through 2026.5.7 to 2026.8.2 | Migration consistency check at startup | 2026.8.3 |
| Gitea | 1.20.5 to 1.21.0 | Migration 263 | 1.21.2 |
| Miniflux | 2.2.19 to 2.3.0 | Migration 127 | 2.3.3 |

Each rehearsal stopped at the step, and with the error, in the original report. None of the three fails on a fresh install: each needs data that an older release left behind. [Reproduced upgrade failures](reproduced-failures.md) gives the report, the data and the fix for each.

## Documented upgrade rules confirmed

Nextcloud and authentik refuse an upgrade that skips a major version, and their upgrade instructions say so. Rehearsing both routes shows the rule holding.

| Project | Skipping a version | Documented route |
|---|---|---|
| Nextcloud | 32.0.15 to 34.0.6: refused | Through 33.0.11: passed |
| authentik | 2026.5.9 to 2026.11.0: refused | Through 2026.8.7: passed |

[Documented upgrade rules](documented-rules.md) has the details.

## Upgrades that passed

Gitea, Miniflux and Listmonk were rehearsed across a wide range of releases, upgrading directly and in steps. Gitea was also run on SQLite, PostgreSQL and MariaDB. Every path passed. [Application rehearsals](applications.md) lists the versions, the data and the checks.

## Reading a result

A path that does not pass is not always a defect in the application. [Classify a non-passing result](../guides/classifying-results.md) shows how to tell a documented requirement from a defect, a limitation of the tool, or a mistake in the scenario.

The [public reports](<https://mediocrates97.github.io/upgrade-rehearsal/>) hold the path details, logs, source runs and image digests behind every result on these pages.

## Limits

Each result covers its named versions, synthetic data, database, and assertions. A pass does not establish support for production workloads or every deployment configuration. Upgrade Rehearsal is not affiliated with the projects rehearsed.
