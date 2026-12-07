# Reproduced upgrade failures

Compare three reported, historical upgrade failures with the affected and corrected releases that `rehearse` ran.

## authentik: migration history

**What users reported.** A [report to authentik](https://github.com/goauthentik/authentik/issues/25996) described an upgrade that stopped when a previously applied username-index migration gained a dependency absent from the database's history.

**How the data was created.** The scenario installed 2026.5.6, created 15 synthetic users, three groups and three applications through the API, then upgraded to 2026.5.7. That release recorded the index migration. The final hop used the same prepared database for each target.

**What `rehearse` reported.** The 2026.5.7 → 2026.8.2 hop failed in the `upgrade` phase at the Django migration consistency check. The captured log matched the reported error:

```text
InconsistentMigrationHistory: Migration authentik_core.0064_user_authentik_c_usernam_2f0e4b_idx is applied before its dependency authentik_core.0063_actor on database 'default'.
```

**Corrected release.** The [upstream fix](https://github.com/goauthentik/authentik/pull/26209) was backported in 2026.8.3. The route through 2026.5.7 to 2026.8.3 passed its API comparisons.

**Scenario and evidence.** [Scenario](../../examples/replays/authentik-migration-order/README.md) · [Expected result](../../examples/replays/authentik-migration-order/expected.json) · [Observed result and image digests](../../examples/replays/authentik-migration-order/observed.json) · [Live reports](https://mediocrates97.github.io/upgrade-rehearsal/)

## Gitea: nullable repository size

**What users reported.** A [Gitea forum report](https://forum.gitea.com/t/failed-upgrade-from-1-20-5-1-21-0/8151) described a 1.20.5 → 1.21.0 upgrade failing at migration 263 when a repository size from older releases was `NULL`.

**How the data was created.** The scenario installed 1.20.5 with SQLite and created a synthetic user and repository. A fresh 1.20.5 database forbids `NULL` in `repository.size`, so the disposable schema was adjusted to model the older nullable column. One repository row was set to `NULL`.

**What `rehearse` reported.** On 1.21.0, the health gate timed out because Gitea did not serve after migration 263. The captured log identified the migration and matched the reported constraint error:

```text
migration[263]: Add git_size and lfs_size columns to repository table failed: NOT NULL constraint failed: repository.git_size
```

**Corrected release.** The [upstream correction](https://github.com/go-gitea/gitea/pull/28336) shipped in 1.21.2. The 1.20.5 → 1.21.2 route passed, and the repository remained readable.

**Scenario and evidence.** [Scenario](../../examples/replays/gitea-null-size/README.md) · [Expected result](../../examples/replays/gitea-null-size/expected.json) · [Observed result and image digests](../../examples/replays/gitea-null-size/observed.json) · [Live reports](https://mediocrates97.github.io/upgrade-rehearsal/)

## Miniflux: orphaned entry

**What users reported.** A [Miniflux report](https://github.com/miniflux/v2/issues/4432) described a 2.2.19 → 2.3.0 upgrade failing at migration 127 when an entry referred to a missing feed.

**How the data was created.** The scenario installed 2.2.19 with PostgreSQL and created an entry from a local synthetic feed. Before upgrading, it marked the entry removed, deleted its feed in a disposable database session with foreign-key triggers disabled, and confirmed one orphaned removed entry with a nonempty hash.

**What `rehearse` reported.** The 2.3.0 route failed in the `upgrade` phase at migration 127. The captured log matched the reported foreign-key error:

```text
[Migration v127] pq: insert or update on table "entry_tombstones" violates foreign key constraint "entry_tombstones_feed_id_fkey" (23503)
```

**Corrected release.** The [upstream fix](https://github.com/miniflux/v2/commit/79d920bc1ac900834322fcfe13b6e228228c2fe0) shipped in [2.3.3](https://miniflux.app/releases/2.3.3.html). The 2.2.19 → 2.3.3 route passed with no orphaned removed entries left.

**Scenario and evidence.** [Scenario](../../examples/replays/miniflux-orphaned-entries/README.md) · [Expected result](../../examples/replays/miniflux-orphaned-entries/expected.json) · [Observed result and image digests](../../examples/replays/miniflux-orphaned-entries/observed.json) · [Live reports](https://mediocrates97.github.io/upgrade-rehearsal/)

## Limits

Each replay uses synthetic data and the named releases. It does not recreate the full history of the reported database or establish behavior for other deployments. Upgrade Rehearsal is not affiliated with these projects.
