# Quickstart: find a skipped-release migration bug

Use the [demo app](../examples/demo-app/) to find a skipped-release migration
bug. Install `rehearse`, clone the demo repository, and start Docker with
Compose available. The demo images need Go and `make`:

```sh
git clone https://github.com/mediocrates97/upgrade-rehearsal.git
cd upgrade-rehearsal
make demo-images
rehearse doctor
rehearse plan -f examples/demo-app/rehearsal.yaml
```

The plan lists three direct paths to `2.0.0`. Each starts a fresh Compose
project, inserts three customers after the source version starts, then
upgrades with its database volume intact. The plan lists:

```text
ID        FROM   TO     HOPS
path-0-3  1.0.0  2.0.0  2.0.0
path-1-3  1.1.0  2.0.0  2.0.0
path-2-3  1.2.0  2.0.0  2.0.0
```

## Run the failing paths

```sh
rehearse run -f examples/demo-app/rehearsal.yaml \
  --out rehearsal-out/demo --format json,html,markdown
open rehearsal-out/demo/report.html       # macOS; use xdg-open on Linux
```

The command exits **1** because two application upgrades fail. The summary is:

```text
ID        FROM   TO     STATUS  FAILURE
path-0-3  1.0.0  2.0.0  failed  upgrade
path-1-3  1.1.0  2.0.0  failed  upgrade
path-2-3  1.2.0  2.0.0  passed
```

`1.0.0` creates `customers.email`; `1.1.0` adds `orders`. `1.2.0` adds a
nullable `email_normalized` column and a trigger for future writes, then
backfills customers that already exist. `2.0.0` requires that column to be
non-null but no longer runs the backfill. A direct upgrade from either older
source reaches `2.0.0` with three null values and fails its migration. The
failure bundle's `logs.txt` names that column and the null values. Starting
at `1.2.0` passes because the seed rows go through its trigger.

The HTML matrix is at `rehearsal-out/demo/report.html`. `result.json` carries
the same path states for scripts, and `supported-paths.md` is a table ready
for upgrade documentation. Each path tears down its containers and volumes.

## Add the missing stop

Copy the manifest beside the original so its relative Compose and seed paths
still resolve, then change `requiredStops: []` to
`requiredStops: ["1.2.0"]` in the copy:

```sh
cp examples/demo-app/rehearsal.yaml examples/demo-app/rehearsal.with-stop.yaml
# Edit examples/demo-app/rehearsal.with-stop.yaml: requiredStops: ["1.2.0"]
rehearse plan -f examples/demo-app/rehearsal.with-stop.yaml
rehearse run -f examples/demo-app/rehearsal.with-stop.yaml \
  --out rehearsal-out/with-stop --format json,html,markdown
```

The plan inserts `1.2.0` before `2.0.0` for the two older sources. The run
exits **0**; the result matrix is:

```text
ID        FROM   TO     STATUS  FAILURE
path-0-3  1.0.0  2.0.0  passed
path-1-3  1.1.0  2.0.0  passed
path-2-3  1.2.0  2.0.0  passed
```

The path results show the passing routes:

| From version | To version | Required stops | Result |
|---|---|---|---|
| 1.0.0 | 2.0.0 | 1.2.0 | passed |
| 1.1.0 | 2.0.0 | 1.2.0 | passed |
| 1.2.0 | 2.0.0 | None | passed |

The generated table also includes the run date and measured downtime for
each hop. A pass covers this scenario only.

`stepwise` also passes because every intermediate release runs. With the
`seed` list empty, direct upgrades pass as well: an empty database has no
old rows to backfill. The [e2e test](../test/e2e/demo_test.go) checks all
four cases in CI. For your own project, start with `direct`, inspect a
failure bundle, and add only stops that its migrations actually require.
