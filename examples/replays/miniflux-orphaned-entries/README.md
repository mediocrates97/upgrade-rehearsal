# Miniflux orphaned entry migration replay

The [public report](https://github.com/miniflux/v2/issues/4432) describes a 2.2.19 to 2.3.0 upgrade failing at migration 127 when an entry refers to a missing feed. The [upstream fix](https://github.com/miniflux/v2/commit/79d920bc1ac900834322fcfe13b6e228228c2fe0) skips those entries when creating tombstones and deletes them. It shipped in [2.3.3](https://miniflux.app/releases/2.3.3.html).

Both paths install Miniflux 2.2.19 with PostgreSQL and create one entry from a local synthetic RSS feed. The `beforeUpgrade` steps mark that entry `removed`, disable foreign-key triggers in one disposable PostgreSQL session, delete its feed, and confirm that exactly one removed entry with a nonempty hash is orphaned. No real data or external feed is used.

From the repository root, after `make build`:

```sh
source scripts/known-answer-env.sh
bin/rehearse run -f examples/replays/miniflux-orphaned-entries/affected.yaml --out rehearsal-out/miniflux-orphaned-affected
bin/rehearse run -f examples/replays/miniflux-orphaned-entries/fixed.yaml --out rehearsal-out/miniflux-orphaned-fixed
```

The [prediction](expected.json) requires the 2.3.0 path to fail during the upgrade with the reported `entry_tombstones_feed_id_fkey` error and the 2.3.3 path to pass with the orphan removed. The [observations](observed.json) record the local states, run times, and image digests. The affected path failed at the upgrade step with the exact migration 127 error; the fixed path passed and the database contained no entries afterward. A failure from a different step or constraint does not count as a match.

This is one synthetic row and a direct release hop. It does not recreate the reporter's entire restored database. Upgrade Rehearsal is not affiliated with Miniflux.
