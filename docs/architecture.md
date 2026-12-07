# Architecture

This document is the design the code must follow. When the design changes, change this file in the same pull request and record the reason in an ADR under `docs/adr/`.

## Overview

`rehearse` is a single Go binary. It reads a manifest, expands it into upgrade paths, runs each path in an isolated environment, and writes a result file from which every report is rendered.

```mermaid
flowchart LR
  M[rehearsal.yaml] --> L[manifest: load and validate]
  L --> P[plan: expand paths]
  P --> R[runner: one path at a time]
  R --> T[target: compose or helm]
  R --> S[steps: http, exec, sql]
  R --> J[result.json]
  J --> H[HTML matrix]
  J --> X[JUnit XML]
  J --> D[Markdown table]
```

## Vocabulary

| Term | Meaning |
|---|---|
| Version | A released version of the application under test. The manifest lists versions oldest first; that order defines "older" |
| Variant | A named Compose file and environment configuration run across paths |
| Path | One rehearsal: start at a `from` version and end at the `to` version |
| Hop | One upgrade inside a path, from one version to the next stop |
| Phase | A stage of a path: `install`, `seed`, `upgrade`, `assert`, `teardown` |
| Step | One action inside a phase: an `http` request, an `exec` command or a `sql` statement |
| Target | The thing that can install and upgrade the application: Docker Compose or Helm |
| Result | The machine-readable record of a run. Reports are views of it |

## Life of a path

1. **Prepare.** Create a unique environment name and an output directory.
2. **Install.** Bring the application up at the `from` version. Wait for the health gate.
3. **Seed.** Run the seed steps to load data.
   If `paths.history` lists older versions, install the oldest applicable
   version first and upgrade through history to `from`. An untagged seed runs
   after the initial installation; a seed with `at` runs when its version is
   reached. History failures are `error` because the rehearsed path was not reached.
4. **Upgrade.** For each hop: run `beforeUpgrade` hooks, switch the target to the next version, wait for the health gate, run `afterUpgrade` hooks.
   For Compose, record the interval from the old deployment stopping until
   the new health gate passes. Targets without an explicit stop event leave
   the interval unavailable.
5. **Assert.** Run the assertions.
6. **Collect.** On failure, save logs, target status and step output into a failure bundle.
7. **Teardown.** Always remove the environment, including Compose volumes or the Helm namespace, unless the user passed `--keep-on-failure` and the path failed.

The first failing step stops the path. The result records the phase, the hop and the step.
The runner records skipped later phases after a failure and uses a separate
cleanup context for teardown, including when the path context has timed out.
Install, upgrade and whole-path timeouts are enforced with contexts.
On a failed path, diagnostics are collected before teardown into
`<out>/<path-id>/`: logs, Compose service or Kubernetes pod status, the resolved manifest,
phase timeline and step excerpts. Collection has its own short timeout and
its errors are recorded without replacing the path failure.
Captured messages, target logs, step output and serialized bundles pass through
the same redactor before they are emitted or written.

A path ends in one of four states:

| State | Meaning |
|---|---|
| `passed` | Every phase succeeded |
| `failed` | The application, the upgrade or an assertion failed. This is a finding about the product under test |
| `error` | The rehearsal could not be evaluated: Docker missing, image not found, timeout before install. This is a problem with the environment |
| `skipped` | Not run, for example after `--fail-fast` |

## Package layout

The layout follows the official [Organizing a Go module](https://go.dev/doc/modules/layout) guidance: one command under `cmd/`, everything else under `internal/`.

```
cmd/rehearse/          main package; wiring only
internal/buildinfo/    version, commit, build date
internal/cli/          cobra commands, flags, exit codes
internal/manifest/     types, YAML loading, defaults, validation
internal/plan/         expands a manifest into paths
internal/execx/        the only place that runs external commands; has a fake
internal/target/       Target interface and shared types
internal/target/compose/
internal/target/helm/
internal/step/         http, exec and sql steps; health gate
internal/runner/       runs one path through its phases; failure bundles; redaction
internal/report/       result model; JSON, JUnit, HTML, Markdown renderers
schemas/               JSON Schema for the manifest
examples/demo-app/     small versioned application used in docs and e2e tests
test/e2e/              end-to-end tests that run the built binary
hack/                  verification scripts used by make and CI
docs/                  architecture, ADRs, guides, project records
```

Dependency direction: `cli` depends on everything; `runner` depends on `plan`, `target`, `step` and `report`; `manifest`, `plan`, `execx` and `report` depend on nothing else in the module. No package imports `cli`.

## Key interfaces

These are sketches. Names may change; the shape should not without an ADR.

```go
// Package execx
type Runner interface {
    Run(ctx context.Context, cmd Cmd) (Result, error)
}

// Package target
type Target interface {
    Install(ctx context.Context, version string) error
    Upgrade(ctx context.Context, version string) error
    Exec(ctx context.Context, service string, argv []string, stdin io.Reader) (ExecResult, error)
    Logs(ctx context.Context, w io.Writer) error
    Teardown(ctx context.Context) error
}

// Package step
type Step interface {
    Run(ctx context.Context, env Env) Outcome
}
```

`Teardown` must be safe to call more than once and after a failed `Install`.
Target methods honor context cancellation. A target error carries an
`application` or `environment` kind: the runner reports the first as `failed`
and the second as `error`. Command launch failures and missing images are
environment errors; a running application's failed upgrade is an application
failure.
`execx` invokes programs with argument slices, never a shell. A normal nonzero
exit is a result with its exit code; failure to start or cancellation is a
runner error. It caps each captured output stream at 1 MiB and records when any
bytes were cut. Exec and SQL steps report an error before evaluating
expectations on a truncated stream. On cancellation,
it sends an interrupt and kills the process after a two-second grace period.
After the process exits, it waits at most half a second for inherited output
pipes to close so a descendant cannot hold up path cleanup.
Step outcomes use `passed` when expectations match, `failed` when a completed
check has the wrong answer, and `error` when the check cannot run. They carry
duration, a message, and at most 512 bytes of output excerpt. Step lists run
in order and stop at the first non-passing outcome.
An exec step without `service` runs on the host through `execx`. In-service
environment additions use an `env` argument vector through `Target.Exec`;
host additions use the command environment. Neither path invokes a shell.
HTTP steps send one request with an optional per-request timeout. They may
follow same-host redirects but never follow redirects to another host. Health
retries are handled by the gate, not by an individual HTTP step.

## Manifest

File name: `rehearsal.yaml`. API version: `rehearsal/v1alpha1`. Decoding is strict: an unknown field is an error. Relative file paths are resolved against the manifest's directory. Durations use Go syntax (`90s`, `5m`).

Editors can use `schemas/rehearsal.v1alpha1.schema.json`. Add this as the first
line of a manifest to enable YAML Language Server completion and checks:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/mediocrates97/upgrade-rehearsal/main/schemas/rehearsal.v1alpha1.schema.json
```

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: demo-app

# Released versions, oldest first.
versions: ["1.0.0", "1.1.0", "1.2.0", "2.0.0"]

variants:
  - name: sqlite
  - name: postgres
    compose:
      files: [compose.postgres.yaml]
    env:
      DB_TYPE: postgres

target:
  type: compose
  compose:
    file: compose.yaml        # uses ${APP_VERSION} in image tags
    versionEnv: APP_VERSION

paths:
  to: "2.0.0"                 # default: the last entry in versions
  from:
    last: 3                   # or `all: true`, or `versions: ["1.0.0"]`
  strategy: direct            # direct | stepwise
  requiredStops: []           # versions every path must stop at
  history: []                 # older versions traversed before from

health:
  timeout: 2m
  checks:
    - name: api is up
      http:
        url: http://localhost:8080/healthz
        status: 200

seed:
  - name: create customers
    at: "1.0.0"              # optional: run when this version is reached
    sql:
      service: db
      user: app
      database: app
      file: seed/customers.sql

hooks:
  beforeUpgrade: []
  afterUpgrade: []

assertions:
  - name: customers survived
    sql:
      service: db
      user: app
      database: app
      query: select count(*) from customers
      expect: "3"
  - name: api lists customers
    http:
      url: http://localhost:8080/customers
      status: 200
      bodyContains: ada@example.com
  - name: schema version is current
    exec:
      service: app
      command: ["/app/demo", "schema-version"]
      exitCode: 0
      stdoutContains: "4"

timeouts:
  install: 5m
  upgrade: 10m
  path: 30m

redact:
  - POSTGRES_PASSWORD
```

A step has a `name` and exactly one of `http`, `exec` or `sql`.
Seed steps, health checks and assertions may name a nonempty `onlyVariants`
list. A variant adds Compose files after the selected version's file and
overrides environment values. Variant names are unique, lowercase path-safe
labels. Without variants, the manifest retains its existing single-path
behavior. Variants are supported for Compose targets.
The health gate reruns checks in order until all pass or its timeout expires.
It stops each attempt at the first failure and retries with capped exponential
backoff; the timeout reports the last failing check and message.
Outside the health gate, a step with `retry` has a fixed interval and total
timeout. Its outcome keeps the final attempt's result and the attempt count.

Validation reports every problem with its YAML field path. Versions and
explicit source versions are listed oldest first; source versions and required
stops must be at or before `paths.to`. Required stops are listed in the same order as
`versions`. A SQL step uses exactly one of `file` or `query`, and local files
must exist. HTTP steps use absolute `http` or `https` URLs. All timeouts must
be positive.

When omitted, `paths.to` defaults to the last listed version, `paths.strategy` to `direct`, and `paths.from` to all older versions. Default timeouts are `health.timeout: 2m`, `timeouts.install: 5m`, `timeouts.upgrade: 10m`, and `timeouts.path: 30m`.

The Helm target block uses `kubeContext`, `release`, `chart`, optional `repo`, `versionMode` (`chartVersion` or `imageTag`), `imageTagValue` (the Helm values key when using an image tag), `values` files, and `set` pairs. Local chart and values paths resolve relative to the manifest. A context must be named in the manifest or supplied by `--kube-context` before a Helm run.

### Path strategies

With versions `1.0.0, 1.1.0, 1.2.0, 2.0.0`, target `2.0.0` and all older versions selected:

| Strategy | Paths |
|---|---|
| `direct` | `1.0.0 → 2.0.0`, `1.1.0 → 2.0.0`, `1.2.0 → 2.0.0` |
| `direct` with `requiredStops: ["1.2.0"]` | `1.0.0 → 1.2.0 → 2.0.0`, `1.1.0 → 1.2.0 → 2.0.0`, `1.2.0 → 2.0.0` |
| `stepwise` | `1.0.0 → 1.1.0 → 1.2.0 → 2.0.0`, `1.1.0 → 1.2.0 → 2.0.0`, `1.2.0 → 2.0.0` |

Version order comes from the manifest list. The planner never parses version strings, so tags that are not semantic versions work.
`plan` and `run` can append an unreleased candidate version at invocation time.
It becomes the path target and inherits the last listed version's Compose
settings; command-line candidate Compose and environment overrides take
precedence. The manifest file is not changed.
Each path has a stable ID based on source and target positions and a `hops`
list of visited versions after the source, including the target. A required
stop equal to a path's source or target does not add a duplicate hop.
When variants are listed, the planner makes each path once per variant, in
variant order, and appends the variant name to its ID. `--variant` on plan or
run selects one or more names. A path's variant selects its Compose layers
and environment. Health checks, seed steps and assertions with
`onlyVariants` run only on matching paths.
`paths.history` is an ordered list of earlier listed versions. Each path uses
only entries before its own `from`, then upgrades to `from` before the
rehearsed hops. A seed tagged with `at` runs after health at that version if
visited; paths starting later skip it.

## Docker Compose target

- Every command is `docker compose -p <project> -f <file> --project-directory <manifest dir> ...`. The project name is unique per path (`rehearse-<slug>-<random>`), which isolates containers, networks and volumes.
- The version is passed through the environment variable named by `versionEnv`. Nothing is written to the user's files.
- Install and upgrade run `pull --policy missing` before `up`, under the
  operation timeout. An existing local image is reused. A pull failure,
  including a missing image tag, is an environment error that
  names the requested version.
- Upgrade stops the old Compose deployment after pulling the new image and
  before applying the new configuration. Stop completion starts the per-hop
  downtime clock.
- Install and upgrade use the selected version's Compose file and environment
  followed by the selected variant's extra files and environment overrides.
  within the same project. Both run `up -d --wait --remove-orphans`.
  Before switching files, the target compares the resolved service lists and
  runs `rm --stop --force --volumes` for retired services with the old file.
  `up --remove-orphans` alone leaves those containers' anonymous volumes
  behind. Compose recreates changed services. A shared named volume keeps
  its data if both files resolve it to the same volume name and the new
  service mounts it.
- `Exec` validates the Compose configuration, selects the first running
  replica of the named service, and uses the Docker Engine's non-TTY exec API.
  The Docker CLI tunnel uses the same Docker context as Compose. The Engine
  reports the command's exit code separately from configuration, connection,
  and launch errors. `Logs` uses `logs --no-color --timestamps`.
- Teardown runs `down --volumes --remove-orphans` for each configuration that
  reached `up`, newest first. Compose only removes named volumes declared in
  the file passed to `down`, so a volume declared only in an earlier file
  needs that earlier file during teardown. External volumes are managed by
  their owner.
- Paths run one after another in the first releases, so a compose file may publish fixed host ports.

## Helm target

- Runs only against a kube context named explicitly in the manifest or on the command line. It never uses the current context implicitly.
- Atomically creates a fresh namespace per path with a unique ownership label. An existing namespace is never reused; teardown verifies that this target created it and that its ownership label still matches before deletion.
- Install and upgrade are `helm upgrade --install --wait --timeout`. The version maps either to `--version` for a repository or OCI chart or to a literal image-tag values key, as the manifest declares.
- `Exec` and `Logs` use `kubectl`. HTTP steps reach services through a port-forward managed by the target.
- An HTTP `via` block names a service and port. The forward uses localhost, the explicit context and namespace, and lasts only for that step.

## Command line

| Command | Purpose |
|---|---|
| `rehearse validate -f rehearsal.yaml` | Check a manifest and print every problem with its field path |
| `rehearse plan -f rehearsal.yaml [-o text\|json] [--candidate VERSION] [--variant NAME]` | Show the paths that would run |
| `rehearse run -f rehearsal.yaml [--candidate VERSION] [--variant NAME] [--out DIR] [--path ID] [--fail-fast] [--keep-on-failure] [--format LIST] [--kube-context NAME]` | Run the rehearsal |
| `rehearse report --from result.json --format html\|junit\|markdown` | Render a report from an earlier run |
| `rehearse doctor [-f rehearsal.yaml] [--kube-context NAME]` | Check the selected target's tools and cluster access; without `-f`, check Compose |
| `rehearse version` | Print version, commit, build date and Go version |

`rehearse validate` uses `rehearsal.yaml` in the current directory when `-f`
is omitted. It prints one `path: message` diagnostic per problem to standard
error and exits with code 2 for an invalid manifest.
`rehearse plan` has the same file default and diagnostics. Its text output is
an aligned table with ID, FROM, TO, and HOPS columns, plus VARIANT when
variants exist. `-o json` emits an array of objects with `id`, `from`, `to`,
and `hops` fields, plus an optional `variant`.
`rehearse doctor` checks the Docker CLI, Compose plugin, and daemon separately.
It prints each check and a remedy for failures, exiting 0 only when all three
work and 3 otherwise.
`rehearse run` executes selected paths sequentially, prints phase progress to
standard error and a summary table to standard output, and writes
`result.json` under `--out` (default `./rehearsal-out`). Repeated `--path`
flags select IDs from `plan`; `--fail-fast` skips later paths after a failure.
`--keep-on-failure` retains a failed target for inspection. Interrupts cancel
the active path, run teardown, and write the partial result.
`--format` defaults to `json,html`; JUnit and Markdown are optional exports.
`result.json` is always written so reports can be regenerated. `rehearse
report` reads it without Docker, writes to standard output by default, and
accepts `-o FILE` for file output.

Results go to standard output, diagnostics to standard error.

Exit codes:

| Code | Meaning |
|---|---|
| 0 | Every path passed |
| 1 | At least one path failed |
| 2 | Invalid usage or invalid manifest |
| 3 | No path failed, but at least one ended in `error` |

## Reports

`result.json` is the source of truth and carries a `reportVersion`. Every other format is rendered from it, so a report can be regenerated without rerunning the rehearsal.
Version 1 records the tool version, UTC start and end times, SHA-256 of the
input manifest, scenario, ordered paths and per-phase outcomes. Phase and step
durations in JSON are nanoseconds. The public shape is checked against
[`schemas/result.v1.schema.json`](../schemas/result.v1.schema.json).

- **JUnit XML:** one test case per path, for CI test summaries.
  `failed` becomes a failure, `error` an error, and `skipped` a skipped case.
  The diagnostic names the failed phase, hop and step before its message.
- **HTML:** one self-contained file with no external assets. A from-by-to matrix with a text label in every cell, and a drill-down per path with phases, timings and the failing step.
  For variant runs, it shows one matrix per variant.
  History preparation and rehearsed hops have separate timeline tables.
  The timeline shows downtime on each health phase with a measured interval.
  The scenario box states that a pass covers that scenario only. Text labels
  accompany state colours, and template escaping covers manifest and step text.
- **Markdown:** a "supported upgrade paths" table that a project can paste into its documentation.
  It shows required stops separately from other stepwise hops, plus result
  and rehearsal date, followed by the generating tool and scenario. A variant
  column appears when variants are present.
  Its downtime column lists each measured hop and states that the interval
  depends on the data set and machine.

Every report states the scenario it covers, so a pass is not mistaken for a general guarantee.

## Safety and security

- External commands run only through `internal/execx`, as argument slices. Manifest values are never interpolated into a shell string.
- Captured output and failure bundles pass through redaction for the names listed under `redact` and for common secret patterns.
- No telemetry. The tool delegates image, chart and cluster network access to Docker, Helm and kubectl; HTTP steps go only where the manifest points or through their named service port-forward.
- Teardown runs on success, failure, timeout and interrupt.
- The Helm target refuses to run without an explicit kube context.

## Testing strategy

| Level | What it proves | Needs |
|---|---|---|
| Unit | Logic in `manifest`, `plan`, `report`, `step`, and the exact commands built by targets, using the `execx` fake | Nothing |
| Integration | Targets and steps against a real Docker daemon, with a tiny fixture | Docker |
| End to end | The built binary against `examples/demo-app`, asserting the known broken paths | Docker |
| Helm integration | The same four demo matrices against a test-created kind cluster, with namespace and cluster cleanup | Docker, kind, Helm, kubectl |

Aim for high coverage in the pure-logic packages. Do not chase a number in glue code.

## Decisions

Each row is an ADR in `docs/adr/`.

| # | Decision | Main reason |
|---|---|---|
| 1 | Record architecture decisions as ADRs | Decisions outlive memory and chat logs |
| 2 | Go, shipped as a single static binary | One file to drop into CI; the ecosystem this tool drives is written in Go |
| 3 | Drive Docker Compose, Helm and kubectl through their CLIs, not their Go libraries | Stable interfaces, small dependency tree, identical to what users run by hand |
| 4 | A declarative YAML manifest, versioned and strictly decoded | Reviewable in pull requests; typos fail loudly |
| 5 | One isolated environment per path; sequential by default | Correctness and simple port handling first; parallelism later |
| 6 | `result.json` is the source of truth; other formats render from it | Reports can be regenerated and new formats added without rerunning |
| 7 | SQL steps use each engine's CLI inside its container | No database drivers in the binary and no published database port |
| 8 | No telemetry and no network calls beyond the manifest | Trust; the tool runs inside other people's CI |
| 9 | Use YAML organization Go YAML v4 | Maintained strict YAML decoding |
| 10 | Use jsonschema v6 in schema tests | Check published editor schemas without a runtime dependency |
| 11 | Always write `result.json` for a run | Preserve the source of truth when callers select only CI or human-readable exports |
| 12 | Use pgx only in the standalone demo module | Exercise real PostgreSQL migrations without adding a database driver to `rehearse` |
| 13 | Reuse local Compose images before pulling | Support images built from source without hiding missing tags |
| 14 | Use a kubectl port-forward for each Helm HTTP step | Keep service access scoped to one check and close it on every outcome |
| 15 | Scope per-version overrides to Compose deployment settings | Allow release-specific definitions within the same isolated project |
| 16 | Append candidate versions at invocation time | Rehearse unreleased builds without editing a scenario |
| 17 | Represent variants as Compose layers and environment | Reuse one scenario across deployment configurations |
| 18 | Seed at visited versions and mark history separately | Build aged data without treating preparation failures as product findings |
| 19 | Measure Compose downtime from stop to health | Report a bounded interruption without claiming unobserved Helm downtime |

## Out of scope for now

Cloud provisioning, multi-node topologies, automatic fixes, production data, a hosted service, and parallel execution. See `docs/roadmap.md` for what may come later.
