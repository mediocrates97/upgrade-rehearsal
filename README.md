# Upgrade Rehearsal

[![CI](https://github.com/mediocrates97/upgrade-rehearsal/actions/workflows/ci.yml/badge.svg)](https://github.com/mediocrates97/upgrade-rehearsal/actions/workflows/ci.yml) [![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

Upgrade Rehearsal tests upgrades of self-hosted software with data before customers encounter broken paths.

**Status: Docker Compose rehearsals work when built from source. There is no release yet.**

## Five-minute quickstart

You need Go 1.27.4, Docker with Compose, and `make`. From the repository root:

```sh
make build
make demo-images
bin/rehearse plan -f examples/demo-app/rehearsal.yaml
bin/rehearse run -f examples/demo-app/rehearsal.yaml --out rehearsal-out/demo
open rehearsal-out/demo/report.html       # macOS; use xdg-open on Linux
```

The demo run deliberately exits **1**: seeded direct upgrades that skip
`1.2.0` fail. Here is the actual plan and run summary captured on 2026-12-05:

```text
ID        FROM   TO     HOPS
path-0-3  1.0.0  2.0.0  2.0.0
path-1-3  1.1.0  2.0.0  2.0.0
path-2-3  1.2.0  2.0.0  2.0.0

ID        FROM   TO     STATUS  FAILURE
path-0-3  1.0.0  2.0.0  failed  upgrade
path-1-3  1.1.0  2.0.0  failed  upgrade
path-2-3  1.2.0  2.0.0  passed
```

See the [longer quickstart](docs/quickstart.md) to add a required stop and
turn every path green. The [troubleshooting guide](docs/troubleshooting.md)
covers common Docker and rehearsal failures.

## The problem

A release can pass its tests and still fail for customers upgrading from older versions. Customers may skip releases and carry years of data, while maintainers often test only the previous version on an empty database. The upgrade paths customers actually take can therefore go untested. A repeatable rehearsal could show which paths work and where a failure occurs.

## How it works

`rehearse run` reads a versioned manifest, installs an older release in an isolated environment, loads seed data, upgrades, runs assertions, and reports the result. Docker Compose is the first target; Helm support is planned later. A manifest looks like this shortened example from the [architecture](docs/architecture.md#manifest):

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: demo-app
versions: ["1.0.0", "1.1.0", "2.0.0"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
paths:
  to: "2.0.0"
  from:
    last: 2
  strategy: direct
health:
  timeout: 2m
  checks:
    - name: api is up
      http:
        url: http://localhost:8080/healthz
        status: 200
```

Reports distinguish a product failure from an environment error and state the exact scenario tested. A passing scenario does not guarantee every customer environment.

## Project documents

- [Charter](docs/charter.md): the problem, audience, goals, and limits.
- [Architecture](docs/architecture.md): the planned design and manifest.
- [Manifest reference](docs/manifest.md): every field, default, and a minimal example.
- [Upgrade paths](docs/concepts/paths.md): strategy choices and worked plans.
- [Reports](docs/reports.md): JSON, JUnit, HTML and Markdown outputs.
- [Releasing](docs/releasing.md): release gate, provenance checks, and versioning.
- [Quickstart](docs/quickstart.md): reproduce and fix the demo's skipped-release failure.
- [Troubleshooting](docs/troubleshooting.md): symptoms, causes and fixes.
- [Roadmap](docs/roadmap.md): segments and milestones.
- [Development guide](docs/development.md): local commands, tests, CI, and dependencies.

GitHub [Releases](https://github.com/mediocrates97/upgrade-rehearsal/releases)
are the changelog. No version has been published yet.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before proposing a change. Please report security concerns through the [private reporting route](SECURITY.md).

## License

Apache-2.0. See [LICENSE](LICENSE).
