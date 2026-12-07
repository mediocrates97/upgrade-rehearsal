# Upgrade Rehearsal

Rehearse your application's upgrades from older releases, with data, before your customers run them.

[![CI](https://github.com/mediocrates97/upgrade-rehearsal/actions/workflows/ci.yml/badge.svg)](https://github.com/mediocrates97/upgrade-rehearsal/actions/workflows/ci.yml) [![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/mediocrates97/upgrade-rehearsal/badge)](https://scorecard.dev/viewer/?uri=github.com/mediocrates97/upgrade-rehearsal) [![OpenSSF Best Practices: Passing](https://www.bestpractices.dev/projects/17533/badge)](https://www.bestpractices.dev/projects/17533) [![Latest release](https://img.shields.io/github/v/release/mediocrates97/upgrade-rehearsal)](https://github.com/mediocrates97/upgrade-rehearsal/releases/latest) [![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

Most upgrade testing covers one path: the previous release to the new one, on an empty database. Your users take other paths. They skip releases, they carry years of old rows, and they are the ones who find the migration that breaks.

`rehearse` installs an older release of your application, loads data into it, upgrades it the way a user would, and checks that the data survived. It tells you which upgrade paths fail, and at which step.

![Upgrade matrix for the demo application: two paths fail and one passes](docs/assets/demo-matrix.png)

## It catches failures that reached real users

We took upgrade failures that well-known projects shipped and later fixed, and ran those same upgrades through `rehearse`. Each one failed at the step the original report describes, and passed on the release that fixed it.

| Project | Upgrade | What went wrong | Fixed in |
|---|---|---|---|
| authentik | 2026.5.6 through 2026.5.7 to 2026.8.2 | Startup stopped at a migration consistency check | 2026.8.3 |
| Gitea | 1.20.5 to 1.21.0 | A migration failed where a repository's size was empty | 1.21.2 |
| Miniflux | 2.2.19 to 2.3.0 | A migration failed on entries whose feed was missing | 2.3.3 |

None of these appears on a fresh install. Each depends on data that older releases left behind, and a rehearsal carries that data with it. [How these were reproduced](docs/findings/reproduced-failures.md)

It also reproduces the upgrade rules that projects document. Nextcloud and authentik both refuse to skip a major version, and the matrix shows the direct path failing and the documented path passing.

The [results overview](docs/findings/README.md) connects the reproduced failures, documented rules and application matrices. The [live results site](https://mediocrates97.github.io/upgrade-rehearsal/) includes versions, data and image digests. Upgrade Rehearsal is not affiliated with those projects.

## How it works

You describe your releases, and what must still be true after an upgrade:

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: my-app
versions: ["1.0.0", "1.1.0", "1.2.0", "2.0.0"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
paths:
  from:
    last: 3
  strategy: direct
health:
  checks:
    - name: api is up
      http:
        url: http://localhost:8080/healthz
        status: 200
seed:
  - name: create customers
    sql:
      service: db
      user: app
      database: app
      file: seed/customers.sql
assertions:
  - name: customers survived
    sql:
      service: db
      user: app
      database: app
      query: select count(*) from customers
      expect: "3"
```

For every path, `rehearse run` then:

1. starts the old release in its own isolated environment,
2. loads your seed data,
3. upgrades to the target, through any stops you require,
4. waits for the application to be healthy and runs your checks,
5. records what happened and removes the environment.

You can get an HTML matrix, a JUnit file for CI, a JSON result, and a "supported upgrade paths" table you can paste into your own documentation. When a path fails, a bundle holds the logs and names the step.

See [how a rehearsal works](docs/concepts/overview.md) for the terms in the plan and reports.

It handles:

- Docker Compose applications and Helm charts
- a different compose file or settings for each release
- the release you have not shipped yet, with `--candidate`
- several database backends or configurations in one run
- data that has lived through older releases
- checks over HTTP, shell commands, PostgreSQL, MySQL and MariaDB
- how long the application was down at each upgrade step

## Try it

Download `rehearse` for Linux, macOS or Windows from [Releases](https://github.com/mediocrates97/upgrade-rehearsal/releases). Every release carries checksums and signed provenance. Or install with Go:

```sh
go install github.com/mediocrates97/upgrade-rehearsal/cmd/rehearse@latest
```

The [installation guide](docs/install.md) covers verifying a download.

To see it work, run the demo. It needs Docker, Go and `make`, and takes about five minutes:

```sh
git clone https://github.com/mediocrates97/upgrade-rehearsal.git
cd upgrade-rehearsal
make demo-images
rehearse run -f examples/demo-app/rehearsal.yaml --out rehearsal-out/demo
```

Two of the three paths fail, on purpose. Version 2.0.0 of the demo depends on a data fix that only version 1.2.0 performed, so anyone who skips 1.2.0 breaks. The [quickstart](docs/quickstart.md) shows how to read the report and make every path pass.

When you are ready to rehearse your own application, start with [writing a scenario](docs/guides/writing-scenarios.md).

## Use it in CI

```yaml
- uses: mediocrates97/upgrade-rehearsal@v0.6.2
  with:
    manifest: rehearsal.yaml
```

For a stable workflow, pin the action to a reviewed full commit SHA.
The action puts the supported upgrade paths table in the job summary and uploads the reports, including when a path fails. It is on the [GitHub Marketplace](https://github.com/marketplace/actions/upgrade-rehearsal). See the guides for [GitHub Actions](docs/ci/github-actions.md) and [GitLab CI](docs/ci/gitlab.md). The GitLab template has not yet been verified on GitLab.com.

## What a pass means

A passing rehearsal is evidence about the versions, data and checks in your manifest. It is not a guarantee for every environment. The closer your seed data is to what your users hold, the more a pass is worth.

Upgrade Rehearsal does not provision clusters or cloud infrastructure, test multi-node deployments, repair a broken upgrade, or touch production data. It sends no telemetry.

## Documentation

- [Quickstart](docs/quickstart.md)
- [Writing a scenario](docs/guides/writing-scenarios.md)
- [Manifest reference](docs/manifest.md) and [path strategies](docs/concepts/paths.md)
- [Reports](docs/reports.md)
- [Docker Compose](docs/targets/compose.md) and [Helm](docs/targets/helm.md)
- [Troubleshooting](docs/troubleshooting.md)
- [How it compares with other tools](docs/comparison.md)
- [Roadmap](docs/roadmap.md)
- [All documentation](docs/README.md)

## Maintain a self-hosted application?

If you would like your project's upgrade paths rehearsed, [tell us about it](docs/rehearse-my-project.md).

## Contributing

Contributions are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md). Report security problems privately, as [SECURITY.md](SECURITY.md) describes.

Upgrade Rehearsal is licensed under [Apache-2.0](LICENSE).
