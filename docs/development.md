# Development

Build and check Upgrade Rehearsal from a repository checkout with the commands
on this page.

## Prerequisites

- Go at the version in [`go.mod`](../go.mod) (currently 1.27.4).
- `make` and the version of `golangci-lint` in [`.golangci-version`](../.golangci-version) (currently 2.15.0).
- Git and GitHub CLI for the issue and pull request workflow.

Docker with the Compose plugin and a running daemon is needed for integration
tests. Unit tests do not need Docker or network access. The Compose lifecycle
fixture uses `busybox:1.36`; SQL integration uses `postgres:17-alpine`.
The runner integration scenarios use the BusyBox image for pass, assertion
failure, and missing image tag cases, and verify that Docker resources are
removed after each run.

After cloning, run `make help` to see the available targets. The CLI provides
`version`, `validate`, `plan`, `doctor`, `run`, and `report`.

## Make targets

| Target | What it does |
|---|---|
| `help` | List targets; this is the default target. |
| `build` | Build `bin/rehearse` with version, commit, and UTC build date. |
| `test` | Run `go test -race ./...`. |
| `test-integration` | Run the tagged Docker Compose tests with the race detector. |
| `tidy` | Update `go.mod` and `go.sum` with `go mod tidy`. |
| `clean` | Remove the generated `bin/` directory. |
| `fmt` | Apply the configured gofumpt and goimports formatters. |
| `format-check` | Fail if formatting would change Go files. |
| `lint` | Require the pinned golangci-lint version and run its configured linters. |
| `verify` | Run format check, lint, race tests, tidy check, license-header check, commit-subject check, and action-pin check. |

Run `make fmt` after editing Go files and `make verify` before pushing. The
`verify` target checks commit subjects in `origin/main..HEAD` locally. CI
supplies the pull request's base-to-head range so GitHub's synthetic merge
commit is not checked. Run `make test-integration` when Docker is available.
Run `make e2e` to exercise the demo application with Docker.

## Tests and CI

Unit tests live beside the code in `*_test.go`. They use the standard `testing`
package and must not require Docker or network access. Docker tests use the
`integration` build tag, register cleanup before creating resources, and run
on Ubuntu in CI. End-to-end tests live under `test/e2e`.

| CI job | Local equivalent or purpose |
|---|---|
| `lint` | `make lint` on Ubuntu. |
| `test` | `make test` on Ubuntu and macOS. |
| `build` | `make build`, then `bin/rehearse version`. |
| `integration` | `make test-integration` against Docker on Ubuntu. |
| `verify` | `make verify` with full Git history and the pull request commit range. |
| `ci-ok` | Required aggregate check; passes only when lint, test, build, integration, and verify pass. |
| `pr-title` | Required Conventional Commit title check, at most 65 characters. |
| `govulncheck` | Vulnerability scan on pull requests and weekly; not required for merging. |
| `dependency-review` | Review dependency changes on pull requests. |

CodeQL default setup scans Go on GitHub. Dependabot checks Go modules and GitHub Actions weekly. All workflow actions must be pinned to full commit SHAs; `hack/verify-actions-pinned.sh` enforces that rule.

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
