# Write an upgrade scenario

A scenario is a manifest and the steps that create data on an older release and check it after the upgrade. This guide builds one. You need [`rehearse` installed](../install.md), a working
[Compose target](../targets/compose.md) or [Helm target](../targets/helm.md),
and an API or command that can create and read your application's data.

## Choose the versions and path

Start with the oldest release you support, an intermediate release called out
in your application's upgrade notes, and the target release. Use the exact
image or chart labels you deploy. Check that each release exists before
running. A direct path tests the jump to the target; a stepwise path visits
each listed release. Include a required stop when the application's upgrade
instructions call for one. See [paths](../manifest.md#paths) for the fields.

For a notes service with images tagged `1.8`, `1.9`, and `2.0`, save this as
`rehearsal.yaml` beside `compose.yaml`. The Compose file should publish the
service on `127.0.0.1:18080`, keep its data in a named volume, and select
the image tag with `APP_VERSION`. Replace the example endpoints, image, and
versions with your application's own.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: notes-upgrade
versions: ["1.8", "1.9", "2.0"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
paths:
  to: "2.0"
  from: {all: true}
  strategy: direct
health:
  checks:
    - name: notes API is ready
      http:
        url: http://127.0.0.1:18080/healthz
        status: 200
seed:
  - name: create an old note
    http:
      url: http://127.0.0.1:18080/api/notes
      method: POST
      headers: {Content-Type: application/json}
      body: '{"slug":"first","title":"東京"}'
      status: 201
assertions:
  - name: old note survives
    http:
      url: http://127.0.0.1:18080/api/notes/first
      status: 200
      bodyContains: 東京
```

Run `rehearse validate -f rehearsal.yaml`, then
`rehearse plan -f rehearsal.yaml` to inspect the paths. Run
`rehearse run -f rehearsal.yaml --out rehearsal-out --format json,html`
and read `rehearsal-out/report.html`. Each path gets a fresh deployment.

## Seed data that exposes upgrade mistakes

Create records through the old application's API or CLI so its validation,
defaults, and side effects shape the data. Cover the objects your users need:
for notes, that might include Unicode titles, empty bodies, archived notes,
and attachments. Use synthetic data. Make every seed step safe to repeat on a
fresh deployment. After the upgrade, assert both that old records remain and
that deleted records stay deleted.

An HTTP check can confirm one record. For a larger collection, use an `exec`
step to call your own comparison script. Have it save stable fields before
the upgrade and compare them afterward. Put the baseline in the scenario's
working directory, reset it for each path, and remove only fields that are
expected to change. Use `hooks.beforeUpgrade` to capture the baseline once,
then use `assertions` to compare it. The [step reference](../manifest.md#steps) lists
HTTP, exec, and SQL options. See the
[complete data comparison example](comparing-data.md) for a manifest and script.

If a migration continues after the API responds, add an `afterUpgrade` hook
with `retry` that checks migration completion. Set its timeout from observed
migration time so the next hop does not start too early.

## Test deployment variants

Compose variants run every path with different files or environment values.
For the notes service, add a PostgreSQL override file while retaining the
default SQLite deployment:

```yaml
variants:
  - name: sqlite
  - name: postgres
    compose:
      files: [compose.postgres.yaml]
```

Put this block above `target` in the manifest. The override file should add
the database service and set the notes service's database settings. It needs
its own named database volume. To run only one variant, pass
`--variant postgres` to `plan` or `run`. Use `onlyVariants: [postgres]` on a
seed, health, or assertion step when it applies only to that database. Hooks
run for every variant. Variants require Compose; for Helm, use separate
manifests or values files.

## Prepare history and seed in stages

Some bugs depend on data created several releases before the upgrade under
test. Add an older release to `paths.history`, then attach `at` to the seed
step that must run there. For the notes example, these additions prepare a
note on `1.8` even for the path that starts at `1.9`:

```yaml
paths:
  to: "2.0"
  from: {versions: ["1.9"]}
  strategy: direct
  history: ["1.8"]
seed:
  - name: create an early note
    at: "1.8"
    http:
      url: http://127.0.0.1:18080/api/notes
      method: POST
      headers: {Content-Type: application/json}
      body: '{"slug":"early","title":"old data"}'
      status: 201
```

Replace the `paths` and `seed` blocks above with these blocks when you need
history. A seed without `at` runs after the starting installation. History
failures are preparation errors; the rehearsed path has not begun. Check the
plan to see which history versions precede each path.

## Try an unreleased candidate

Build and tag your candidate image in the same registry or local Docker
daemon that Compose uses. If your Compose image reads `APP_VERSION`, tag the
candidate `next` and append it at invocation time:

```sh
rehearse plan -f rehearsal.yaml --candidate next
rehearse run -f rehearsal.yaml --candidate next \
  --out rehearsal-out/candidate
```

The candidate inherits the last listed version's Compose settings unless
overridden. If its image selection changes, use `--candidate-compose-file`
for a candidate Compose file or repeat `--candidate-env KEY=VALUE` for its
environment. The manifest stays unchanged. See the
[candidate flags](../cli.md#unreleased-candidates).

## Interpret the result

Read `result.json` and the failure bundle for the path, phase, step, and
container output. A failed assertion means the application did not meet that
check; an error may mean the image, deployment, command, or environment was
unavailable. Repeat a surprising result with the same seed and inspect the
application's upgrade notes before drawing a conclusion. Record the versions,
variant, data covered, and any required stop alongside the result.
Use the [classification guide](classifying-results.md) to identify the
evidence needed for a non-passing path.

## Limits

These notes endpoints and images are illustrative. A passing rehearsal covers
only the paths, variants, data, and assertions in its manifest. It cannot
prove that every production workload or deployment configuration will work.
