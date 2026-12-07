# Documented upgrade rules

Compare each application's published upgrade rule with direct and sequential routes run by `rehearse`. Each route seeded the oldest release in an independent Docker Compose project. The predictions were recorded before the runs.

## Nextcloud

The [Nextcloud upgrade manual](https://docs.nextcloud.com/server/stable/admin_manual/maintenance/upgrade.html#approaching-upgrades) says, “You cannot skip major releases.” We tested 32.0.15 to 34.0.6 with and without a stop at 33.0.11. The [scenario](../../examples/real-world/nextcloud/README.md) uploads 27 synthetic files through WebDAV and compares their SHA-256 content hashes before and after the upgrade.

| Route | Versions | Predicted | Observed on Docker Desktop and GitHub Actions |
| --- | --- | --- | --- |
| Direct | 32.0.15 → 34.0.6 | Failed | Failed, exit 1 |
| Documented | 32.0.15 → 33.0.11 → 34.0.6 | Passed | Passed, exit 0 |

The rule reproduced on both platforms. On the direct route, installation, health, seed and the snapshot hook passed. The first `upgrade` phase failed before any upgrade step or final assertion ran. The relevant `logs.txt` excerpts include the app's internal version numbers.

```text
Can't start Nextcloud because upgrading from 32.0.15.1 to 34.0.6.2 is not supported.
It is only possible to upgrade one major version at a time.
```

On the documented route, both hops and their background-job passes completed, all 27 file hashes matched, and the endpoint reported 34.0.6. Teardown passed on both routes. The local check also found zero Compose containers, volumes or networks after the trials. See the [ARM64 observation](../../examples/real-world/nextcloud/observed.json), the [AMD64 manual run and reports](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47573908196), the [direct report](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-nextcloud-direct.html) and the [documented-route report](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-nextcloud-rehearsal.html).

Coverage is limited to one freshly installed account, these file contents and these release tags. It leaves sharing, federation, third-party apps, encryption, external storage and production-scale migrations untested.

## authentik

The [2026.11 release notes](https://docs.goauthentik.io/releases/2026.11/#upgrading) say, “Upgrades MUST be performed sequentially by major version.” We tested 2026.5.9 to 2026.11.0 with and without a stop at 2026.8.7. The [scenario](../../examples/real-world/authentik/README.md) uses the application API to create 15 users, three groups and three applications, then compares selected fields and group memberships against a pre-upgrade snapshot.

| Route | Versions | Predicted | Observed on GitHub Actions |
| --- | --- | --- | --- |
| Direct | 2026.5.9 → 2026.11.0 | Failed | Failed, exit 1 |
| Documented | 2026.5.9 → 2026.8.7 → 2026.11.0 | Passed | Passed, exit 0 |

The rule reproduced. On the direct route, the API was healthy, the fixture seeded and the pre-upgrade snapshot succeeded. The first `upgrade` phase failed before any upgrade step or final assertion ran. The server and worker entries in `logs.txt` both identify the skipped major release.

```text
Major version skips are not allowed. See: https://docs.goauthentik.io/install-config/upgrade/?from=2026.5.9&to=2026.11.0 from_version=<Version('2026.5.9')> to_version=<Version('2026.11.0')>
Error: python exited with exit status: 1
```

The documented route completed both hops, confirmed 2026.11.0 and matched all 21 API records checked. Teardown passed on both routes. See the [AMD64 observation](../../examples/real-world/authentik/observed.json), the [manual run and reports](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47574078139), the [direct report](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-authentik-direct.html) and the [documented-route report](https://mediocrates97.github.io/upgrade-rehearsal/known-answers-authentik-rehearsal.html).

Coverage is limited to one instance and the fields in the synthetic API snapshot. It leaves user sign-ins, password devices, provider credentials, policy evaluation, external outposts, multi-tenancy and large event-table migrations untested.

## Image digests

These are the platform-specific digests captured by `rehearse` during the Linux AMD64 runs, including the attempted images that rejected a direct upgrade. The local Nextcloud run's ARM64 digests are in its [observation file](../../examples/real-world/nextcloud/observed.json).

| Image | Digest |
| --- | --- |
| `nextcloud:32.0.15-apache` | `sha256:a2b6ce3d02c59b9c7037d8685df7690fd5a75f99d9b20a1d61ec70f5fea36341` |
| `nextcloud:33.0.11-apache` | `sha256:dac919ead1963ff3a4e1548c879ed95dd59007b273559eaacae11081a0385ed1` |
| `nextcloud:34.0.6-apache` | `sha256:c384979ba712f583cbe603661e9e9c7582e11d272aa48ddbd738a074aa7adf2c` |
| `redis:7-alpine` | `sha256:e4ee3e03ce8f75471f40937a7c6b2b0e500390b6812fcdf5cb32c01295ded446` |
| `ghcr.io/goauthentik/server:2026.5.9` | `sha256:37b766ac6bd024dc088de114ea652241c9fa42baac8af6dfe2a41c84759d1652` |
| `ghcr.io/goauthentik/server:2026.8.7` | `sha256:5112124f50967c64e8c6ea1a34c57fffec75de2adc379d3e2b7fea518792ca07` |
| `ghcr.io/goauthentik/server:2026.11.0` | `sha256:8c0a4d243e1edd6ecb31b3147e9b799a3a85ce8c4d675d1ef1a2de450dec14b1` |
| `postgres:16-alpine` (both applications) | `sha256:9d9e487c1bd6413c52ccb3c02f46c8e37fa1e1d1a32a84519eb4e68d0ad1da30` |

## Limits

Both results cover one source-to-target pair and one synthetic dataset per application. The failure bundles distinguished the application's skip guards from registry, fixture and assertion failures. The documented routes reached their target releases and preserved the data they checked.
