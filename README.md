# Upgrade Rehearsal

[![CI](https://github.com/mediocrates97/upgrade-rehearsal/actions/workflows/ci.yml/badge.svg)](https://github.com/mediocrates97/upgrade-rehearsal/actions/workflows/ci.yml) [![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

Upgrade Rehearsal is an early Go command-line project intended to test upgrades of self-hosted software with data before customers encounter broken paths.

**Status: Pre-alpha. `version`, `validate`, `plan`, `doctor`, `run`, and `report` are available.**

## The problem

A release can pass its tests and still fail for customers upgrading from older versions. Customers may skip releases and carry years of data, while maintainers often test only the previous version on an empty database. The upgrade paths customers actually take can therefore go untested. A repeatable rehearsal could show which paths work and where a failure occurs.

## How it will work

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
- [Roadmap](docs/roadmap.md): segments and milestones.
- [Development guide](docs/development.md): local commands, tests, CI, and dependencies.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before proposing a change. Please report security concerns through the [private reporting route](SECURITY.md).

## License

Apache-2.0. See [LICENSE](LICENSE).
