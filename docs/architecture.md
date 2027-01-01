# Architecture

This page describes how rehearse is built and the boundaries a change must respect. When the design changes, update this page in the same pull request and record the reason in an [ADR](adr/README.md).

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

For reader-facing definitions of versions, paths, hops, phases, steps,
targets, and variants, see the [concepts overview](concepts/overview.md).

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

The runner distinguishes application failures from environmental errors.
The [concepts overview](concepts/overview.md) explains the result states.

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
examples/demo-app/     small versioned application used in tests
test/e2e/              end-to-end tests that run the built binary
hack/                  verification scripts used by make and CI
docs/                  architecture, ADRs, guides, project records
```

Dependency direction: `cli` wires the packages; `runner` depends on `manifest`, `plan`, `target` and `step`; `report` reads runner outcomes. No package imports `cli`.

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

## Manifest and planning

The manifest package strictly decodes YAML, applies defaults, and reports
all validation problems with field paths. A published JSON Schema supports
editors, while Go validation remains authoritative. See the
[manifest reference](manifest.md) for fields, defaults, and examples.

The planner uses version order from the manifest, not parsed version
numbers. It expands selected sources into direct or stepwise paths, inserts
required stops, and builds history before each path's source. It then
expands paths by Compose variant. A candidate is appended to the in-memory
manifest before planning; it never changes the file on disk. Path IDs stay
stable for the same source, target, and variant positions. See
[paths](concepts/paths.md) for the reader-facing path rules.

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
  followed by the selected variant's extra files and environment overrides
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
- Paths run sequentially, so a Compose file may publish fixed host ports.
- Clone source discovery uses read-only Docker container and volume inspection.
  It verifies the Compose project and logical volume labels, and admits only
  named local volumes without driver options. The
  [clone decision](adr/0020-clone-compose-volumes.md) defines the source
  consistency and isolation boundaries.
- Clone storage holds a read-only Docker reference to the existing source
  mount before copying. The helper has no network and cannot copy files back
  into the source. The destination is verified by its ownership label before
  any data is written. Cleanup removes helpers before copied volumes.
- Clone runs select one path and install over the copied data. Compose
  resolves every version before any copy. The target validates the resolved
  resources, freezes the files in a private temporary directory, and uses
  them through teardown. Clone services use project-scoped internal bridge
  networks with isolated gateways. Host-level steps and host port publishing
  are excluded so checks and services stay in the clone.

## Helm target

- Runs only against a kube context named explicitly in the manifest or on the command line. It never uses the current context implicitly.
- Atomically creates a fresh namespace per path with a unique ownership label. An existing namespace is never reused; teardown verifies that this target created it and that its ownership label still matches before deletion.
- Install and upgrade are `helm upgrade --install --wait --timeout`. The version maps either to `--version` for a repository or OCI chart or to a literal image-tag values key, as the manifest declares.
- `Exec` and `Logs` use `kubectl`. HTTP steps reach services through a port-forward managed by the target.
- An HTTP `via` block names a service and port. The forward uses localhost, the explicit context and namespace, and lasts only for that step.

## CLI boundary

The CLI wires manifest loading, planning, target selection, execution, and
report rendering. It keeps result data on standard output and diagnostics
on standard error. Invalid input stops before target creation. An interrupt
cancels the active path, attempts teardown, and writes the partial result.
The [command reference](cli.md) owns command syntax, flags, and exit codes.

## Results and reports

The runner records a path's ordered phase outcomes, including skipped phases
and any collection error. The report package makes versioned `result.json`
the source of truth; every human or CI view is rendered from that file.
The public JSON shape is checked against
[`schemas/result.v1.schema.json`](../schemas/result.v1.schema.json).
See the [reports reference](reports.md) for files and formats.

## Safety and security

- External commands run only through `internal/execx`, as argument slices. Manifest values are never interpolated into a shell string.
- Captured output and failure bundles pass through redaction for the names listed under `redact` and for common secret patterns.
- No telemetry. The tool delegates image, chart and cluster network access to Docker, Helm and kubectl; HTTP steps go only where the manifest points or through their named service port-forward.
- Teardown runs on success, failure, timeout and interrupt.
- The Helm target refuses to run without an explicit kube context.

## Decisions

The [ADR index](adr/README.md) records each accepted design choice and its
trade-offs.

## Scope boundaries

The CLI does not provision clouds, operate a hosted service, apply automatic
fixes, or run paths in parallel. It tests one isolated path at a time.
