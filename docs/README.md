# Documentation

Find the guide or reference you need to install, run, and interpret Upgrade Rehearsal.

## Start here

- [Repository overview](../README.md): see what a rehearsal does and what published runs have found.
- [Install](install.md): download and verify a release.
- [Quickstart](quickstart.md): run the demo, read its failure, and make every path pass.
- [Roadmap](roadmap.md): see what is available and what may come next.

## Use it

- [Writing scenarios](guides/writing-scenarios.md): choose data, paths, and checks for an application.
- [Changing Compose files](guides/changing-compose-files.md): handle release-specific deployment settings.
- [Upgrade paths](concepts/paths.md): choose direct, stepwise, or required-stop paths.
- [How a rehearsal works](concepts/overview.md): understand versions, phases, steps, and results.
- [Docker Compose](targets/compose.md): set up and clean up isolated Compose rehearsals.
- [Helm](targets/helm.md): select a cluster context and rehearse charts safely.
- [GitHub Actions](ci/github-actions.md): run rehearsals in a workflow.
- [GitLab CI](ci/gitlab.md): use the CI template and understand its verification limits.
- [Troubleshooting](troubleshooting.md): diagnose setup, health, and run failures.
- [Request an upgrade rehearsal](rehearse-my-project.md): suggest an application for public rehearsal.
- [Comparison](comparison.md): choose between upgrade-path rehearsals and related approaches.

## Reference

- [Manifest](manifest.md): look up fields, defaults, validation, and examples.
- [Commands](cli.md): find every command and flag with an example.
- [Manifest schema](../schemas/rehearsal.v1alpha1.schema.json): inspect the machine-readable manifest contract.
- [Reports](reports.md): find output formats and fields.
- [Result schema](../schemas/result.v1.schema.json): inspect the machine-readable result contract.
- [Action reference](ci/action-reference.md): look up action inputs, outputs, and behavior.

## Results

- [Findings index](findings/README.md): find published evidence and its limits.
- [Historical bug replays](findings/reproduced-failures.md): compare affected and corrected upgrades.
- [Known-answer rehearsals](findings/documented-rules.md): compare predicted and observed upgrade rules.
- [Real-world findings](findings/applications.md): read the first application rehearsals and their limits.
- [Wide-range findings](findings/applications.md): compare routes across major versions.
- [Gitea scenario](../examples/real-world/gitea/README.md): inspect the Gitea input and observations.
- [Miniflux scenario](../examples/real-world/miniflux/README.md): inspect the Miniflux input and observations.
- [Listmonk scenario](../examples/real-world/listmonk/README.md): inspect the Listmonk input and observations.

## Project

- [Project records](project/README.md): find records about how the project is run.
- [Charter](project/charter.md): read the original scope and goals.
- [Engine review](project/reviews/2026-12-engine-review.md): see reviewed findings and their current status.
- [Replay candidates](project/candidates.md): read the historical bug candidate catalogue.
- [Publication record](project/publication.md): see how public reports are selected.
- [Architecture](architecture.md): read the design and safety model.
- [ADR index](adr/README.md): browse all 19 recorded decisions and the template.
- [Development](development.md): run local checks and development tasks.
- [Releasing](releasing.md): follow the release process.
- [Contributing](../CONTRIBUTING.md): follow contribution and review rules.
- [Governance](../GOVERNANCE.md): see how decisions are made.
- [Maintainers](../MAINTAINERS.md): find maintainer roles.
- [Support](../SUPPORT.md): find help channels.
- [Code of Conduct](../CODE_OF_CONDUCT.md): read community conduct rules.
- [Security policy](../SECURITY.md): report security concerns privately.
- [License](../LICENSE): read the distribution terms.
- [Writing guide](project/style-guide.md): follow the documentation rules.
