# Documentation

Start with the [five-minute demo](quickstart.md), then use the references for your own application. [The repository README](../README.md) gives the one-minute overview.

## Getting started

- [Install](install.md): binaries, checksums, attestations and Go installation.
- [Quickstart](quickstart.md): reproduce the demo's skipped-release failure and fix it with a required stop.
- [Changing Compose files](guides/changing-compose-files.md): rehearse across release definitions, environment changes, and background migrations.
- [Writing scenarios](guides/writing-scenarios.md): choose meaningful data and paths, compare API results, and classify failures.
- [Troubleshooting](troubleshooting.md): symptoms, causes and fixes.
- [Development](development.md): local build, tests and CI checks.

## Concepts

- [Upgrade paths](concepts/paths.md): direct, stepwise and required stops.
- [Comparison with related tools](comparison.md): when to choose an environment matrix, migration tool, custom harness or version-path rehearsal.
- [Request an upgrade rehearsal](rehearse-my-project.md) for a project you maintain.
- [Proof-phase evidence and findings index](findings/README.md) summarize the verified matrices and their limits.
- [Public report publishing](project/publication.md) explains how workflow artifacts become public pages.
- [Real-world findings](findings/2026-12.md): rehearsals of Gitea, Miniflux and Listmonk, including limits.
- [Known-answer rehearsals](findings/known-answers.md) compare predicted and observed upgrade paths for Nextcloud and authentik.
- [Wide-range rehearsals](findings/2026-12-wide-range.md) compare direct and stepwise results for Gitea, Miniflux and Listmonk.
- Real-world scenario notes: [Gitea](../examples/real-world/gitea/README.md), [Miniflux](../examples/real-world/miniflux/README.md) and [Listmonk](../examples/real-world/listmonk/README.md).

## Reference

- [Manifest](manifest.md): fields, defaults, validation and examples.
- [Reports](reports.md): JSON, JUnit, HTML and Markdown outputs.
- [Architecture](architecture.md): interfaces, path lifecycle and safety model.
- [Manifest JSON Schema](../schemas/rehearsal.v1alpha1.schema.json) and [result JSON Schema](../schemas/result.v1.schema.json).

## Targets

- [Docker Compose](targets/compose.md): isolated projects, versioned images and cleanup.
- [Helm](targets/helm.md): context safety, namespace ownership and chart version modes.

## CI

- [GitHub Actions](ci/github-actions.md): minimal and scheduled workflows.
- [Action reference](ci/action-reference.md): inputs, outputs and behavior.
- [GitLab CI](ci/gitlab.md): Docker-in-Docker template and verification limits.

## Project

- [Charter](project/charter.md): purpose, audience and scope.
- [Roadmap](roadmap.md): segment history and future ideas.
- [Independent engine review](project/reviews/2026-12-engine-review.md): findings, evidence, and adversarial coverage.
- [Releasing](releasing.md): release gate, versioning and provenance.
- [Governance](../GOVERNANCE.md), [maintainers](../MAINTAINERS.md) and [support](../SUPPORT.md).
- [Contributing](../CONTRIBUTING.md), [Code of Conduct](../CODE_OF_CONDUCT.md), [security policy](../SECURITY.md), [license](../LICENSE) and [agent rules](../AGENTS.md).
- [ADR index](adr/README.md) and [ADR template](adr/template.md). Decisions:
  [1](adr/0001-record-architecture-decisions.md),
  [2](adr/0002-ship-go-static-binary.md),
  [3](adr/0003-use-deployment-clis.md),
  [4](adr/0004-use-strict-versioned-yaml.md),
  [5](adr/0005-isolate-paths-sequentially.md),
  [6](adr/0006-use-result-json.md),
  [7](adr/0007-use-database-cli.md),
  [8](adr/0008-avoid-unrequested-network-calls.md),
  [9](adr/0009-use-go-yaml-v4.md),
  [10](adr/0010-use-jsonschema-v6-in-tests.md),
  [11](adr/0011-always-write-result-json.md),
  [12](adr/0012-use-pgx-in-demo.md),
  [13](adr/0013-reuse-local-compose-images.md),
  [14](adr/0014-use-kubectl-port-forward-per-http-step.md),
  [15](adr/0015-scope-per-version-overrides-to-compose.md).
