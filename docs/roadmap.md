# Roadmap

This page lists what Upgrade Rehearsal does today and what may follow. Nothing here is a promise or a date. If something on this page matters to you, open a discussion and say so, because that is what moves it up.

## Available now

- Rehearse upgrade paths for Docker Compose applications and Helm charts.
- Direct and step-by-step paths, with required stops.
- A separate compose file or settings for each release.
- Unreleased builds, with `--candidate`.
- Several database backends or configurations in one run.
- Seed data that has lived through older releases.
- Checks over HTTP, shell commands, PostgreSQL, MySQL and MariaDB.
- Reports as an HTML matrix, JUnit, JSON and a Markdown table of supported upgrade paths.
- A GitHub Action, and a GitLab CI template.
- Public results for the applications we rehearse.

## Next

- **Rehearse your own instance.** Copy a running Docker Compose project into an isolated clone, upgrade the clone, and report, without touching the original.
- **An easier start.** A container image, and a command that writes a first manifest from your compose file.
- **Daily results for new releases.** The newest releases of popular self-hosted applications, rehearsed every day in public.

## Later

- Larger Helm chart and values matrices beyond a single version path.
- Rollback and restore rehearsal.
- A mixed-version mode for rolling deployments: the old application against the new schema.
- Paths run in parallel.
- Seed data taken from snapshots.
- A check that fails a rehearsal when the application makes unexpected outbound network calls.

## Not planned

- A hosted service that handles production data.
- Provisioning clusters or cloud infrastructure.
- Repairing a failed upgrade automatically.

## More

Design decisions are recorded in [docs/adr](adr/). The engineering history of how the project was built is in [docs/project](project/).
