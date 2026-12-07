# Contributing to Upgrade Rehearsal

Thank you for your interest. The project is young and has one maintainer, so the process is small and strict: small pull requests, clear commit messages, and tests with every change.

## Ground rules

- The [Code of Conduct](CODE_OF_CONDUCT.md) applies everywhere in this project.
- Report security problems privately, as described in [SECURITY.md](SECURITY.md). Do not open a public issue for them.
- Your contribution is licensed under Apache-2.0, the project license. No contributor license agreement or sign-off is required at this stage.

## Documentation

Follow the [documentation writing guide](docs/project/style-guide.md) for reader-facing pages.

## Before you write code

- **Bug:** open an issue with the manifest, the command you ran, the output and `rehearse version`.
- **Feature or design change:** open an issue first and wait for a maintainer to respond. A change to the design in `docs/architecture.md` needs an architecture decision record in `docs/adr/`.
- **Typos and small documentation fixes:** a pull request without an issue is fine.

## Development setup

You need Go (the version in `go.mod`), `make`, `golangci-lint`, and Docker with Compose v2 for integration tests.

    git clone https://github.com/mediocrates97/upgrade-rehearsal
    cd upgrade-rehearsal
    make build
    make verify

`docs/development.md` describes every make target and how the tests are organised.

## Workflow

1. Branch from `main`. External contributors fork first. Name the branch `<type>/<short-slug>`, for example `fix/compose-timeout`.
2. Commit in small logical steps.
3. Run `make verify`.
4. Open a pull request, fill in the template and link the issue.
5. CI must pass. A maintainer reviews.
6. A maintainer squash-merges. The pull request title becomes the commit on `main`.

`main` is always releasable and its history is linear: one commit per pull request.

## Commit messages

We use [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/).

    <type>(<scope>): <summary>

    <body>

- **Types:** `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `build`, `ci`, `chore`, `revert`.
- **Scope:** the package or area, such as `manifest`, `plan`, `compose`, `runner`, `report` or `cli`. Leave it out for repository-wide changes.
- **Summary:** imperative mood ("add", not "added"), no trailing period, 50 characters or fewer when you can, never more than 72.
- **Body:** plain text wrapped at 72 columns. Say what changed and why. The diff already shows how.
- A breaking change has `!` after the type or scope and a `BREAKING CHANGE:` footer.
- Do not put `@mentions` or issue-closing keywords in commit messages. Link issues in the pull request description.

Good:

    fix(compose): wait for health before running seed steps

    Seed steps ran as soon as containers started, so they raced the
    database on slow machines. Install now blocks until every service
    with a healthcheck reports healthy.

Not good:

    Fixed stuff.

Each commit should build and pass `make test`, so that `git bisect` works.

## Pull requests

- **Title:** a Conventional Commit summary of 65 characters or fewer. GitHub appends the pull request number when it squashes.
- **Size:** one logical change. Aim for under 400 changed lines, not counting `go.sum`, generated files and test data. Around 100 lines is ideal. A large change is easier to get wrong and slower to review, so split it.
- **Tests:** a change in behaviour comes with tests in the same pull request.
- **Documentation:** update the docs in the same pull request when behaviour or the manifest changes.
- **Scope:** keep unrelated fixes and refactors out. Send them separately.
- **Review fixes:** push new commits. Do not force-push during review, so reviewers can see what changed.

## Coding standards

The baseline is [Effective Go](https://go.dev/doc/effective_go), [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and the [Google Go Style Guide](https://google.github.io/styleguide/go/guide). `make lint` enforces formatting and lint rules. In addition:

- Return errors and wrap them with `%w` and context. Error strings are lower-case with no trailing punctuation. No `panic` outside `main`.
- `context.Context` is the first parameter of anything that does I/O or runs a command.
- No package-level mutable state and no `init()`.
- Define small interfaces where they are used. Accept interfaces, return concrete types.
- Run external commands only through `internal/execx`, with an argument slice. Never build a shell string from user input.
- Every exported identifier has a doc comment. Every source file starts with the license header.
- A `//nolint` comment needs a reason on the same line.

## Tests

| Kind | Needs | Location | Command |
|---|---|---|---|
| Unit | Nothing | Next to the code, `_test.go` | `make test` |
| Integration | Docker | Files with the `integration` build tag | `make test-integration` |
| End to end | Docker | `test/e2e`, using `examples/demo-app` | `make e2e` |

Use the standard `testing` package, table-driven tests with subtests, `go-cmp` for comparisons, and fakes in place of mocks. Unit tests must not touch Docker or the network.

## Dependencies

The standard library comes first. Each new production dependency needs an ADR that explains why it is worth its weight, and it must be actively maintained and permissively licensed.

## Releases

Maintainers cut releases from `main` by pushing a `vX.Y.Z` tag. `docs/releasing.md` describes the steps. The project follows [Semantic Versioning](https://semver.org/). Before 1.0, a minor version may contain breaking changes, and the release notes will say so.

## Where these rules come from

- [Kubernetes pull request process](https://www.kubernetes.dev/docs/guide/pull-requests): small commits and pull requests, commit message limits, tests with changes.
- [Go contribution guide](https://go.dev/doc/contribute): commit message shape, plain-text bodies, issue first for significant changes.
- [Google engineering practices, small changes](https://google.github.io/eng-practices/review/developer/small-cls.html): what "small" means and how to split work.
- [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/): commit types and breaking-change markers.
- [GitHub Actions secure use reference](https://docs.github.com/en/actions/reference/security/secure-use): pinned actions and least-privilege tokens.
