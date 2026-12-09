# Application rehearsals

Three applications were rehearsed across a wide range of releases, upgrading both directly and in steps. Every path passed. The [public reports](https://mediocrates97.github.io/upgrade-rehearsal/) show each path, image digest, and source run.

## Gitea

- **Versions:** Direct and stepwise routes from 1.26.4 through 28.3.0 to 28.4.0. Gitea dropped the leading 1 from its version numbers at 28.0.0, so 28.0.0 is the release line after 1.27. A smaller direct scenario covered 28.0.0 through 28.4.0.
- **Data:** A maintainer, organisation, public and private repositories, commits, issues, comments, a pull request, release attachment, webhook, and SSH key. Checks compared API records, Git history, attachment content, repository counts, and Gitea doctor.
- **Databases:** SQLite, PostgreSQL 17, and MariaDB 11.4, each with separate persistent data. The database matrix prepared data on older releases before each selected starting version.
- **Result:** All tested direct and stepwise paths passed locally and in [Actions](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47687572588). See the [scenario](../../examples/real-world/gitea/wide-range/README.md) and [direct](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-gitea-direct.html) and [stepwise](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-gitea-stepwise.html) reports.

## Miniflux

- **Versions:** Direct and stepwise routes from 2.2.9 through 2.3.4 to 2.3.6. A smaller direct scenario covered 2.3.2 through 2.3.6.
- **Data:** Users, categories, local feeds, entries with read and starred states, and an API key. Checks refreshed feeds and compared records and database rows. The original key remained usable after its [digest migration](https://miniflux.app/releases/2.3.6.html).
- **Database:** PostgreSQL 17.
- **Result:** All tested paths passed locally and in [Actions](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47579213681). See the [scenario](../../examples/real-world/miniflux/wide-range/README.md) and [direct](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-miniflux-direct.html) and [stepwise](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-miniflux-stepwise.html) reports.

## Listmonk

- **Versions:** Direct and stepwise routes from v4.1.0 through v6.1.0 to v6.2.0. A smaller direct scenario covered v5.0.3 through v6.2.0.
- **Data:** Lists, subscribers, templates, and campaigns. Checks compared memberships, attributes, campaign state, send counts, and database rows. Synthetic mail went to Mailpit.
- **Database:** PostgreSQL 17 on a persistent volume.
- **Result:** All tested paths passed locally and in [Actions](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47579213681). See the [scenario](../../examples/real-world/listmonk/wide-range/README.md), [project upgrade guide](https://listmonk.app/docs/upgrade/), and [direct](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-listmonk-direct.html) and [stepwise](https://mediocrates97.github.io/upgrade-rehearsal/wide-range-listmonk-stepwise.html) reports.

## Limits

Each result covers the listed releases, synthetic data, and checks. These runs did not test production workloads, rolling deployments, external integrations, or database-engine migrations. The Miniflux 1.x-to-2.x move uses a [separate import](https://miniflux.app/docs/migration.html), so it was outside the matrix. Upgrade Rehearsal is not affiliated with these projects.
