# authentik sequential major releases

The [2026.11 release notes](https://docs.goauthentik.io/releases/2026.11/#upgrading) say, “Upgrades MUST be performed sequentially by major version.” The [upgrade guide](https://docs.goauthentik.io/install-config/upgrade/) also recommends the latest patch in each release line.

## Source of the Compose file

The server, worker and PostgreSQL 16 layout follows the tagged `lifecycle/container/compose.yml` for [2026.5.9](https://github.com/goauthentik/authentik/blob/a7bb822b1adda35c6c5b6481cc72d5f91f0c1bda/lifecycle/container/compose.yml), [2026.8.7](https://github.com/goauthentik/authentik/blob/37f6d5ecba4c29ad63bb60b1f0fe742560dcb050/lifecycle/container/compose.yml) and [2026.11.0](https://github.com/goauthentik/authentik/blob/0973e7e14c9c021f68d9bd30abea6dceb076a70a/lifecycle/container/compose.yml). Those examples differ only in the image tag. This adaptation uses a local-only HTTP port, named volumes, disposable credentials and [worker bootstrap](https://docs.goauthentik.io/install-config/automated-install/). The worker runs without the host Docker socket because the scenario uses no external outposts. The base URL introduced in 2026.8 and required in 2026.11 is set through each of those versions' manifest environment overrides. See [authentik's license](https://github.com/goauthentik/authentik/blob/0973e7e14c9c021f68d9bd30abea6dceb076a70a/LICENSE).

## Versions and why

Both variants start from 2026.5.9. `direct.yaml` skips 2026.8.7 on the way to 2026.11.0. `rehearsal.yaml` includes the intermediate release. [expected.json](expected.json) records the prediction from the documentation before dispatch. Run both using the manually dispatched Known-answer rehearsals workflow. The weekly real-world workflow runs the documented variant as a heavy scenario.

## Seed data and assertions

The API creates 15 synthetic users, three groups and three application records, with group membership, inactive accounts, a long display name, Unicode, a blank email and a null attribute. Before the first upgrade a hook reads the records back from the API. After the last hop another API read compares selected fields and memberships with the snapshot and confirms the target version. The fixture keeps its API token in the environment and uses a loopback base URL.

## Not covered

This scenario does not exercise users signing in, password-device migration, SSO provider configuration, policies, outposts, multi-tenancy or production-sized event tables.
