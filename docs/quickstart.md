# Quickstart: find a skipped-release migration bug

This walkthrough runs the demo application's upgrade paths, shows one of them failing because it skips a release, and fixes it by adding the required stop. You need [`rehearse` installed](install.md), Git, Docker
with Compose and a running daemon, plus Go and `make` to build the demo images.
The repository checkout supplies only the demo application and its data.

## Prepare the demo

```sh
git clone https://github.com/mediocrates97/upgrade-rehearsal.git
cd upgrade-rehearsal
make demo-images
rehearse doctor
rehearse validate -f examples/demo-app/rehearsal.yaml
rehearse plan -f examples/demo-app/rehearsal.yaml
```

The plan shows three direct paths to the newest demo release:

```text
ID        FROM   TO     HOPS
path-0-3  1.0.0  2.0.0  2.0.0
path-1-3  1.1.0  2.0.0  2.0.0
path-2-3  1.2.0  2.0.0  2.0.0
```

Each path starts a fresh Compose project, creates three customers at its
source version, and keeps the database volume through the upgrade.

## See the failure

```sh
rehearse run -f examples/demo-app/rehearsal.yaml \
  --out rehearsal-out/demo --format json,html,markdown
```

The command exits with status **1** because two upgrades fail. Its summary
shows where each path stopped:

```text
ID        FROM   TO     STATUS  FAILURE
path-0-3  1.0.0  2.0.0  failed  upgrade
path-1-3  1.1.0  2.0.0  failed  upgrade
path-2-3  1.2.0  2.0.0  passed
```

Open `rehearsal-out/demo/report.html` in a browser. Read
`rehearsal-out/demo/path-0-3/logs.txt` for the first failure. The old
customers have a null `email_normalized` value. Release `1.2.0` backfills
that value, but a direct jump to `2.0.0` skips the backfill. The target
release then rejects those rows. The report and `result.json` identify the
failed upgrade phase; the bundle keeps the application logs after cleanup.

## Add the required stop

Copy the manifest beside the original so its relative file paths still work:

```sh
cp examples/demo-app/rehearsal.yaml examples/demo-app/rehearsal.with-stop.yaml
```

In `examples/demo-app/rehearsal.with-stop.yaml`, replace
`requiredStops: []` with `requiredStops: ["1.2.0"]`. Then run:

```sh
rehearse plan -f examples/demo-app/rehearsal.with-stop.yaml
rehearse run -f examples/demo-app/rehearsal.with-stop.yaml \
  --out rehearsal-out/with-stop --format json,html,markdown
```

The plan inserts `1.2.0` before `2.0.0` for the two older sources. The run
exits with status **0** and all three paths pass. Open
`rehearsal-out/with-stop/report.html` or read
`rehearsal-out/with-stop/supported-paths.md` to see the passing routes and
measured downtime.

## What to try next

For your application, start with a direct path and realistic old data. Read
the failure bundle before adding a stop. Keep a stop only when it represents
a real upgrade requirement. The [scenario guide](guides/writing-scenarios.md)
shows how to choose seed data and checks; the [manifest reference](manifest.md)
explains each field.

## Limit

A pass covers only the versions, data, and checks in this scenario. It does
not guarantee every installation can follow the same path.
