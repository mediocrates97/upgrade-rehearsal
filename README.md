# Upgrade Rehearsal

Upgrade Rehearsal runs data-filled upgrade paths of a self-hosted application and shows which paths break.

**Status:** Docker Compose and Helm rehearsals are available in [releases for Linux, macOS and Windows](https://github.com/mediocrates97/upgrade-rehearsal/releases/latest). The [public matrices](https://mediocrates97.github.io/upgrade-rehearsal/) show results from five self-hosted applications.

[![CI](https://github.com/mediocrates97/upgrade-rehearsal/actions/workflows/ci.yml/badge.svg)](https://github.com/mediocrates97/upgrade-rehearsal/actions/workflows/ci.yml) [![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/mediocrates97/upgrade-rehearsal/badge)](https://scorecard.dev/viewer/?uri=github.com/mediocrates97/upgrade-rehearsal) [![OpenSSF Best Practices: Passing](https://www.bestpractices.dev/projects/17533/badge)](https://www.bestpractices.dev/projects/17533) [![Latest release](https://img.shields.io/github/v/release/mediocrates97/upgrade-rehearsal)](https://github.com/mediocrates97/upgrade-rehearsal/releases/latest) [![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

## The problem

A release can pass its own tests yet fail when a customer upgrades from an older version with data. Maintainers often test only the previous release or an empty database, while customers skip versions and retain old rows. A rehearsal runs the paths those customers may take, then records the exact upgrade or assertion that fails.

## What the demo finds

This is a trimmed terminal capture from `bin/rehearse run -f examples/demo-app/rehearsal.yaml --out rehearsal-out/readme-capture --format json,html` on 2026-12-05. The command exited **1** as expected:

```text
path-0-3 upgrade 2.0.0 failed
path-1-3 upgrade 2.0.0 failed
path-2-3 upgrade 2.0.0 passed
ID        FROM   TO     STATUS  FAILURE
path-0-3  1.0.0  2.0.0  failed  upgrade
path-1-3  1.1.0  2.0.0  failed  upgrade
path-2-3  1.2.0  2.0.0  passed
```

The demo seeds three customers before upgrading. Version `1.2.0` backfills a new column; `2.0.0` requires it but no longer performs the backfill. [The quickstart](docs/quickstart.md) shows why adding `1.2.0` as a required stop makes every path pass.

## Tried on real software

On 2026-12-05 UTC, 48 of 50 proof paths passed, two failed and zero errored. The seeded scenarios exercised repositories and collaboration records in Gitea, feeds and user state in Miniflux, campaigns and subscribers in Listmonk, files in Nextcloud, and users, groups and applications in authentik. The [public matrices](https://mediocrates97.github.io/upgrade-rehearsal/) show the exact versions, datasets, run dates and resolved image digests.

For the direct major skip in each of Nextcloud and authentik, this path did not pass in this scenario. Both were classified as documented requirements rediscovered, and both passed through the documented stop. The proof phase found no undocumented upgrade failures. A pass covers that scenario only. Upgrade Rehearsal is not affiliated with the projects rehearsed. [Evidence summary](docs/findings/README.md)

The [historical bug replays](docs/findings/replays.md) compare affected and corrected releases of authentik, Gitea and Miniflux. Scheduled results and exact migration signatures appear on the [public results page](https://mediocrates97.github.io/upgrade-rehearsal/).

Maintain a self-hosted application? [Request an upgrade rehearsal](docs/rehearse-my-project.md).

## Install

Download the archive for your system from [Releases](https://github.com/mediocrates97/upgrade-rehearsal/releases/latest) and verify its checksum. For example, on an Apple Silicon Mac with the GitHub CLI, start in an empty directory:

```sh
tag=$(gh release view -R mediocrates97/upgrade-rehearsal --json tagName --jq .tagName)
archive="rehearse_${tag#v}_darwin_arm64.tar.gz"
gh release download "$tag" -R mediocrates97/upgrade-rehearsal \
  -p checksums.txt -p "$archive"
awk -v name="$archive" '$2 == name { print }' checksums.txt | shasum -a 256 -c -
tar -xzf "$archive"
./rehearse version
```

Or install the latest published module with Go 1.27.4 or newer:

```sh
go install github.com/mediocrates97/upgrade-rehearsal/cmd/rehearse@latest
```

The [installation guide](docs/install.md) covers all platforms, PATH setup and release attestation verification.

## Five-minute quickstart

With Go 1.27.4, Docker Compose and `make` installed, run these commands from a clone of this repository:

```sh
git clone https://github.com/mediocrates97/upgrade-rehearsal.git
cd upgrade-rehearsal
make build demo-images
bin/rehearse doctor
bin/rehearse plan -f examples/demo-app/rehearsal.yaml
bin/rehearse run -f examples/demo-app/rehearsal.yaml --out rehearsal-out/demo
open rehearsal-out/demo/report.html # macOS; use xdg-open on Linux
```

The run exits **1** because the two skipped-release paths fail on purpose. The HTML report and `result.json` are in `rehearsal-out/demo/`. Follow the [longer walkthrough](docs/quickstart.md) to add a required stop, rerun and see all three paths pass. See [troubleshooting](docs/troubleshooting.md) if Docker or a health check fails.

## How it works

The manifest names versions, a target, health checks, seed steps and assertions. Each path gets an isolated Compose project or Helm namespace; data survives its upgrade hops and the environment is removed afterward. Reports are rendered from a versioned `result.json`.

- Switch Compose files and environment variables as the application changes between releases. [Changing Compose files](docs/guides/changing-compose-files.md)
- Retry a hook or assertion while a background migration finishes. [Steps and hooks](docs/manifest.md#health-steps-and-hooks)
- Seed and check PostgreSQL, MySQL or MariaDB through the database service. [SQL steps](docs/manifest.md#health-steps-and-hooks)
- See resolved image digests and runtime identities for install and upgrade phases in JSON and HTML. [Reports](docs/reports.md)

```mermaid
flowchart LR
  M[rehearsal.yaml] --> L[manifest: load and validate]
  L --> P[plan: expand paths]
  P --> R[runner: one path at a time]
  R --> T[target: compose or helm]
  R --> S[steps: http, exec, sql]
  R --> J[result.json]
  J --> H[HTML matrix]
  J --> X[JUnit XML]
  J --> D[Markdown table]
```

The [manifest reference](docs/manifest.md), [path strategies](docs/concepts/paths.md) and [report guide](docs/reports.md) explain the inputs and outputs. Read the [Compose](docs/targets/compose.md) or [Helm](docs/targets/helm.md) guide for target-specific setup and safety.

## Using it in CI

The [GitHub Action](docs/ci/github-actions.md) downloads a checksummed release, writes a job summary and uploads reports even when a path fails. The [GitLab CI template](docs/ci/gitlab.md) uses Docker-in-Docker and publishes JUnit; it has not yet been verified on GitLab.com. The [public matrices](https://mediocrates97.github.io/upgrade-rehearsal/) refresh from separate rehearsal workflows that use third-party registries.

## What it does not do

A pass covers the named versions, seed data, checks and environment only; it is not a guarantee for every installation. Rehearsals do not test rollback or mixed-version rolling deployments. The Helm target requires an explicit kube context and creates a new namespace per path; use a disposable cluster when testing an unfamiliar chart.

## Links

- [Documentation index](docs/README.md), [tool comparison](docs/comparison.md) and [roadmap](docs/roadmap.md)
- [Contributing](CONTRIBUTING.md), [support](SUPPORT.md), [governance](GOVERNANCE.md) and [security policy](SECURITY.md)
- [License](LICENSE) (Apache-2.0)

GitHub [Releases](https://github.com/mediocrates97/upgrade-rehearsal/releases) are the changelog.
