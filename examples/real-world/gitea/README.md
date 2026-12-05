# Gitea: SQLite user and repository upgrade

This scenario follows Gitea's [official Docker Compose installation](https://docs.gitea.com/installation/install-with-docker/),
using its rootful image with a persistent `/data` volume and SQLite. Image
tags `28.0.0` through `28.4.0` were checked in the official
`docker.gitea.com/gitea` registry on 2026-12-05. They are the five latest
stable releases listed by [Gitea releases](https://github.com/go-gitea/gitea/releases)
at that date.

Each path creates a test user through Gitea's documented admin CLI, creates a
public repository through its API, upgrades directly to `28.4.0`, and reads
both objects through the API. The fixture credential in the manifest is
intentionally public and exists only in the disposable test container; never
reuse it for a real installation. The scenario covers SQLite and one user and
repository, not every Gitea configuration or migration.

Run from the repository root:

```sh
bin/rehearse run -f examples/real-world/gitea/rehearsal.yaml --out rehearsal-out/gitea
```

The direct matrix observed locally on 2026-12-05 was:

| From | To | Result |
| --- | --- | --- |
| 28.0.0 | 28.4.0 | passed |
| 28.1.0 | 28.4.0 | passed |
| 28.2.0 | 28.4.0 | passed |
| 28.3.0 | 28.4.0 | passed |

Each path also asserted that `28.4.0` was serving after the upgrade. No
intermediate stop was required in this scenario. The local run left no
Compose containers, networks or volumes behind.
