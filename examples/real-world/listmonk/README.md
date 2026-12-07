# Listmonk: PostgreSQL public list upgrade

This scenario follows Listmonk's [official Docker Compose file](https://github.com/knadh/listmonk/blob/v6.2.0/docker-compose.yml)
and its [installation guide](https://listmonk.app/docs/installation/).
The five most recent stable release tags, excluding the v7 beta and nightly,
were `v5.0.3`, `v5.1.0`, `v6.0.0`, `v6.1.0` and `v6.2.0` on 2026-12-05.
Each corresponding image tag was checked in the official
`docker.io/listmonk/listmonk` registry before use.

The app command runs Listmonk's documented idempotent install and upgrade
operations on a PostgreSQL 17 data volume. A SQL seed creates one public
mailing list, and the assertion reads it through the unauthenticated
`/api/public/lists` endpoint after the upgrade. This tests one mailing list
and does not cover subscribers, email delivery or every migration. The
password in Compose is a public, disposable fixture value; never reuse it.

Run from the repository root:

```sh
bin/rehearse run -f examples/real-world/listmonk/rehearsal.yaml --out rehearsal-out/listmonk
```

The direct matrix observed locally on 2026-12-05 was:

| From | To | Result |
| --- | --- | --- |
| v5.0.3 | v6.2.0 | passed |
| v5.1.0 | v6.2.0 | passed |
| v6.0.0 | v6.2.0 | passed |
| v6.1.0 | v6.2.0 | passed |

No intermediate stop was needed in the corrected scenario. The local run left no Compose containers, networks or volumes behind.

## Notes

The initial probe failed during seeding because it referenced a nonexistent `lists.status` column in v5. Inspecting that schema in a disposable Listmonk container identified the fixture mistake. Removing the column made every path pass. This was a scenario error, not evidence of an application defect.
