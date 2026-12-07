# Gitea nullable repository size migration replay

The [public report](https://forum.gitea.com/t/failed-upgrade-from-1-20-5-1-21-0/8151) describes Gitea 1.20.5 failing on the upgrade to 1.21.0 at migration 263, with `NOT NULL constraint failed: repository.git_size`. The [upstream correction](https://github.com/go-gitea/gitea/pull/28336) was included in 1.21.2.

Both paths install the official 1.20.5 Docker Hub image with SQLite, create a synthetic user through Gitea's admin CLI and a repository through its API, then upgrade directly to 1.21.0 or 1.21.2. The report says the empty repository size came from much older releases. A fresh 1.20.5 database already forbids `NULL` in `repository.size`, so the fixture adjusts that disposable database's schema to model a historical nullable column, then sets one row to `NULL` with one SQL `UPDATE` statement. No real data is used.

From the repository root, after `make build`:

```sh
bin/rehearse run -f examples/replays/gitea-null-size/affected.yaml --out rehearsal-out/gitea-null-size-affected
bin/rehearse run -f examples/replays/gitea-null-size/fixed.yaml --out rehearsal-out/gitea-null-size-fixed
```

The [prediction](expected.json) requires the 1.21.0 path to stop while migration 263 reports the `repository.git_size` constraint error, and the 1.21.2 path to pass. The [observations](observed.json) record the local runs and image digests. On 1.21.0, Compose started the container, then the runner's health gate timed out because Gitea never served. Its logs show migration 263 and the exact error in the public report. The 1.21.2 path passed and the repository remained readable. A failure for another migration step or error does not count as a match.

This replay covers one synthetic SQLite row and the direct release hop. It does not reproduce the reporter's full database history. Upgrade Rehearsal is not affiliated with Gitea.

## Notes

An initial fixture attempt stopped before the upgrade because a fresh 1.20.5 schema rejects `NULL`. Inspecting that schema showed why it could not represent the reported historical row. Adjusting the disposable schema to model the older nullable column resolved the setup issue. The first 1.21.2 image pull from `docker.gitea.com` returned a missing manifest on this arm64 host; the official Docker Hub image completed the comparison.
