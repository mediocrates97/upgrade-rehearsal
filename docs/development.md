# Development

## Prerequisites

- Go at the version in [`go.mod`](../go.mod) (currently 1.27.4).
- `make` and the version of `golangci-lint` in [`.golangci-version`](../.golangci-version) (currently 2.15.0).
- Git and GitHub CLI for the issue and pull request workflow.

Docker with Compose v2 will be needed for integration and end-to-end tests in later segments. The current unit tests do not need Docker or network access.

After cloning, run `make help` to see the available targets. The CLI currently provides only `rehearse version`; it does not run upgrades yet.

## Make targets

| Target | What it does |
|---|---|
| `help` | List targets; this is the default target. |
| `build` | Build `bin/rehearse` with version, commit, and UTC build date. |
| `test` | Run `go test -race ./...`. |
| `tidy` | Update `go.mod` and `go.sum` with `go mod tidy`. |
| `clean` | Remove the generated `bin/` directory. |
| `fmt` | Apply the configured gofumpt and goimports formatters. |
| `format-check` | Fail if formatting would change Go files. |
| `lint` | Require the pinned golangci-lint version and run its configured linters. |
| `verify` | Run format check, lint, race tests, tidy check, license-header check, commit-subject check, and action-pin check. |

Run `make fmt` after editing Go files and `make verify` before pushing. The `verify` target checks commit subjects in `origin/main..HEAD` locally. CI supplies the pull request's base-to-head range so GitHub's synthetic merge commit is not checked. `make test-integration` and `make e2e` are planned for later segments.

## Tests and CI

Unit tests live beside the code in `*_test.go`. They use the standard `testing` package and must not require Docker or network access. Integration tests will use an `integration` build tag when a Docker target exists; end-to-end tests will live under `test/e2e`.

| CI job | Local equivalent or purpose |
|---|---|
| `lint` | `make lint` on Ubuntu. |
| `test` | `make test` on Ubuntu and macOS. |
| `build` | `make build`, then `bin/rehearse version`. |
| `verify` | `make verify` with full Git history and the pull request commit range. |
| `ci-ok` | Required aggregate check; passes only when all four jobs pass. |
| `pr-title` | Required Conventional Commit title check, at most 65 characters. |
| `govulncheck` | Vulnerability scan on pull requests and weekly; not required for merging. |
| `dependency-review` | Review dependency changes on pull requests. |

CodeQL default setup scans Go on GitHub. Dependabot checks Go modules and GitHub Actions weekly. All workflow actions must be pinned to full commit SHAs; `hack/verify-actions-pinned.sh` enforces that rule.

## Adding a dependency

Prefer the standard library. The approved choices are Cobra, one maintained YAML library, and `go-cmp` for tests. Add an ADR in the same pull request for a dependency outside that set. Use `go get` for the version you need, run `make tidy` and `make verify`, and commit both `go.mod` and `go.sum`. Explain the need and licensing in the pull request.
