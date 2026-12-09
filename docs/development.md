# Development

This page covers building, testing and checking Upgrade Rehearsal from a checkout of the repository.

## Prerequisites

- Go at the version in [`go.mod`](../go.mod).
- `make` and the version of `golangci-lint` in [`.golangci-version`](../.golangci-version).
- Git and GitHub CLI for the issue and pull request workflow.

Docker with the Compose plugin and a running daemon is needed for integration
tests. Unit tests do not need Docker or network access. The Compose lifecycle
fixture uses `busybox:1.36`; SQL integration uses `postgres:17-alpine`.
The runner integration scenarios use the BusyBox image for pass, assertion
failure, and missing image tag cases, and verify that Docker resources are
removed after each run.

After cloning, run `make help` to see the available targets. See the
[command reference](cli.md) for the CLI.

## Make targets

| Target | What it does |
|---|---|
| `help` | List targets; this is the default target. |
| `build` | Build `bin/rehearse` with version, commit, and UTC build date. |
| `test` | Run `go test -race ./...`. |
| `test-integration` | Run the tagged Docker Compose tests with the race detector. |
| `test-helm-integration` | Rehearse demo paths on a disposable kind cluster. |
| `demo-images` | Build four local demo application images. |
| `e2e` | Build and rehearse the demo path matrices with Docker. |
| `tidy` | Update `go.mod` and `go.sum` with `go mod tidy`. |
| `clean` | Remove the generated `bin/` directory. |
| `fmt` | Apply the configured Go formatters. |
| `format-check` | Fail if formatting would change Go files. |
| `lint` | Require the pinned golangci-lint version and run its configured linters. |
| `verify` | Run non-Docker checks, including Python tests and documentation version checks. |

Run `make fmt` after editing Go files and `make verify` before pushing. The
`verify` target runs format, lint, race, and Python tests; it also checks Go
module tidiness, license headers, commit subjects, pinned Actions, and
hand-written project release numbers in user docs. It checks commit subjects
in `origin/main..HEAD` locally. CI
supplies the pull request's base-to-head range so GitHub's synthetic merge
commit is not checked. Run `make test-integration` when Docker is available.
Run `make e2e` to exercise the demo application with Docker. Run
`make test-helm-integration` with Docker, kind, Helm, and kubectl installed.

## Tests and CI

Unit tests live beside the code in `*_test.go`. They use the standard `testing`
package and must not require Docker or network access. Docker tests use the
`integration` build tag, register cleanup before creating resources, and run
on Ubuntu in CI. End-to-end tests live under `test/e2e`.

| Workflow | Job | Purpose |
|---|---|---|
| CI | `lint` | `make lint` on Ubuntu. |
| CI | `test` | `make test` on Ubuntu and macOS. |
| CI | `build` | Build and smoke-test the CLI. |
| CI | `integration` | Docker Compose integration tests. |
| CI | `e2e` | Demo upgrade matrices and report artifacts. |
| CI | `action-demo` | Composite Action outcomes and cleanup. |
| CI | `release-check` | GoReleaser check and snapshot. |
| CI | `verify` | `make verify` with the pull request commit range. |
| CI | `ci-ok` | Required aggregate of all CI jobs above. |
| Pull request title | `pr-title` | Conventional Commit title check. |
| Security | `govulncheck` | Go vulnerability scan. |
| Security | `dependency-review` | Review pull request dependencies. |
| Helm integration | `kind` | Helm demo paths on a kind cluster. |
| Real-world rehearsals | `discover` | Find scenario folders. |
| Real-world rehearsals | `rehearse` | Run each discovered scenario. |
| Wide-range rehearsals | `rehearse` | Run direct and stepwise matrices. |
| Known-answer rehearsals | `rehearse` | Exercise documented paths. |
| Historical bug replays | `replay` | Run replay scenarios. |
| Publish rehearsal results | `build` | Collect reports and generate Pages. |
| Publish rehearsal results | `deploy` | Publish the generated Pages. |
| Release | `release` | Build, attest, and publish archives. |
| OpenSSF Scorecard | `analysis` | Analyze repository practices. |
| CodeQL default setup | `Analyze (actions)` | Scan workflow actions. |
| CodeQL default setup | `Analyze (go)` | Scan Go code. |
| CodeQL default setup | `Analyze (python)` | Scan Python code. |

The CI workflow runs on pull requests and pushes to `main`. Helm integration
also runs for Helm-related pull requests, on `main`, on a schedule, and by
manual dispatch. The scenario workflows run on schedules and manual dispatch;
the publication workflow consumes their completed reports. The release job
runs on release tags. Security jobs run on pull requests and schedules, and
Scorecard runs on `main` and a schedule.

Dependabot checks Go modules and GitHub Actions weekly. All workflow actions
must be pinned to full commit SHAs; `hack/verify-actions-pinned.sh` enforces
that rule.

## Versioned Compose test fixture

The two-file fixture under `test/e2e/testdata/versioned-compose` exercises a
file switch, renamed variable, and sidecar. With Docker running, use the
built development binary to inspect it:

```sh
make build
bin/rehearse plan -f test/e2e/testdata/versioned-compose/rehearsal.yaml
bin/rehearse run -f test/e2e/testdata/versioned-compose/rehearsal.yaml \
  --out rehearsal-out/versioned-compose
```

The path passes when both definitions retain the expected seed data.

## Helm integration fixture

The Helm integration test creates a disposable kind cluster, loads the demo
images, rehearses the chart, and deletes the cluster. With Docker, kind,
Helm, and kubectl installed, run:

```sh
make test-helm-integration
```

The user-facing [Helm guide](targets/helm.md) uses a chart supplied by the
reader instead of this repository fixture.

## Real-world scenario workflow

Place a scenario at `examples/real-world/<name>/rehearsal.yaml`. Directory
names start with a lowercase letter or digit and may also contain lowercase
letters, digits, dots, hyphens, and underscores. The workflow discovers these
folders and skips names beginning with `_`. Ordinary scenarios run on the
weekly schedule and when manually dispatched, with a 40-minute job budget.

For a scenario that needs more time, add `scenario.json` beside the manifest:

```json
{"heavy": true}
```

Heavy scenarios run on the weekly schedule only, with a 90-minute budget.
Each job uploads a separate report artifact when reports are available.

## Adding a dependency

Prefer the standard library. The approved choices are Cobra, one maintained YAML library, and `go-cmp` for tests. Add an ADR in the same pull request for a dependency outside that set. Use `go get` for the version you need, run `make tidy` and `make verify`, and commit both `go.mod` and `go.sum`. Explain the need and licensing in the pull request.
