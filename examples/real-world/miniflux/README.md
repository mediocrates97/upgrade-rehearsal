# Miniflux: PostgreSQL category upgrades

This scenario follows Miniflux's [official Docker Compose guide](https://miniflux.app/docs/docker.html)
with PostgreSQL 17 and a named data volume. The five versions `2.3.2` through
`2.3.6` are the latest stable releases listed on [Miniflux's release page](https://miniflux.app/releases.html)
on 2026-12-05. All five image tags were checked in the official
`docker.io/miniflux/miniflux` registry before use.

Each path creates two categories through Miniflux's documented HTTP Basic
API, upgrades directly to `2.3.6` with `RUN_MIGRATIONS=1`, then reads the
categories through the API. The admin password is an intentionally public,
disposable fixture value and must never be reused for a real installation.
This covers one user and two categories, not feed fetching or every migration.

Run from the repository root:

```sh
bin/rehearse run -f examples/real-world/miniflux/rehearsal.yaml --out rehearsal-out/miniflux
```

The direct matrix observed locally on 2026-12-05 was:

| From | To | Result |
| --- | --- | --- |
| 2.3.2 | 2.3.6 | passed |
| 2.3.3 | 2.3.6 | passed |
| 2.3.4 | 2.3.6 | passed |
| 2.3.5 | 2.3.6 | passed |

Each path asserted the target version and both categories through the API.
No intermediate stop was required for this scenario. The local run left no
Compose containers, networks or volumes behind.
