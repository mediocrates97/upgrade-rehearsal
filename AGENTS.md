# AGENTS.md

Standing instructions for AI coding agents in this repository. Human contributors: read `CONTRIBUTING.md`, which holds the same rules with their reasons.

## Project

Upgrade Rehearsal is a command-line tool, `rehearse`, written in Go. It installs an older release of a self-hosted application, loads realistic data, performs the upgrade, and reports which upgrade paths break.

- Why it exists: `docs/project/charter.md`
- How it is built: `docs/architecture.md` (the design you must follow)
- What is planned: `docs/roadmap.md`
- Past decisions: `docs/adr/`

If the code and `docs/architecture.md` disagree, fix one of them in the same pull request. Never let them drift.

## Commands

| Command | Purpose |
|---|---|
| `make build` | Build `bin/rehearse` |
| `make test` | Unit tests with the race detector |
| `make lint` | golangci-lint |
| `make fmt` | Format code |
| `make verify` | Everything CI checks that does not need Docker. Run before every push |
| `make test-integration` | Tests that need Docker |
| `make e2e` | End-to-end run against the demo app |

A target that does not exist yet belongs to a later segment. Skip it and say so.

## How work is organised

- The roadmap is split into segments. One segment is one GitHub milestone.
- One task is one issue, one branch and one pull request.
- You are given one segment at a time. Do its tasks in order. Do not start tasks from another segment, even if time remains.

## Start of every session

1. `git switch main && git pull --ff-only`. The working tree must be clean. If an earlier session left a branch or an open pull request, finish that task first.
2. `gh pr list --state open`. Fix or finish your own open pull requests. For Dependabot pull requests: merge when checks are green and the update is a patch or minor version; otherwise leave it and mention it in your report. Spend at most ten minutes here.
3. Make sure the segment's milestone exists and that each task has an issue titled `[S<segment>.<task>] <pull request title>` in that milestone. Create missing ones. A task whose issue is closed is done; skip it.

Because of step 3, the same segment prompt can be pasted again after an interruption and you will resume where the work stopped.

## For every task

1. Branch from current `main`: `<type>/s<segment>-<task>-<slug>`, for example `feat/s2-1-manifest-types`.
2. Make small commits (rules below). Push after every commit so nothing exists only on this computer.
3. Run `make verify` before opening the pull request.
4. Open the pull request with `gh pr create`, filling in the template. Put `Closes #<issue>` in the description and set the milestone.
5. `gh pr checks <number> --watch`. If it says no checks are reported yet, wait a few seconds and run it again. If a check fails, read the log, fix the cause with a new commit and push. Never merge with a failing required check.
6. `gh pr merge <number> --squash --delete-branch`, then `git switch main && git pull --ff-only`.
7. Tell the owner in one line what was merged.

## Commits

Format: Conventional Commits 1.0.0.

    <type>(<scope>): <summary>

    <body>

- Types: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `build`, `ci`, `chore`, `revert`.
- Scope is the package or area: `manifest`, `plan`, `execx`, `target`, `compose`, `helm`, `step`, `runner`, `report`, `cli`, `action`, `demo`, `e2e`, `examples`, `deps`. Omit it when the change is repository-wide.
- Summary: imperative mood, no trailing period, 50 characters or fewer when possible, never more than 72.
- Body: plain text wrapped at 72 columns, saying what changed and why. Skip the body only for trivial commits.
- One logical change per commit, with its tests. Every commit must build and pass `make test`.
- No `@mentions` and no issue-closing keywords in commit messages. Issue links go in the pull request description.

## Pull requests

- The title is a Conventional Commit summary, 65 characters or fewer. It becomes the squash commit on `main`.
- One task per pull request. Aim for under 400 changed lines, not counting `go.sum`, generated files and test data. If a task grows past that, split it and note the split in the issue.
- Behaviour changes come with tests and with documentation updates in the same pull request.
- Unrelated fixes and refactors go in their own pull request.

## Code

- Follow Effective Go, Go Code Review Comments and the Google Go Style Guide. `make lint` is the arbiter for formatting and lint rules.
- Errors: return them, wrap with `%w` and context (`fmt.Errorf("load manifest %s: %w", path, err)`), lower-case messages without trailing punctuation. No `panic` outside `main`.
- `context.Context` is the first parameter of anything that does I/O or runs a command.
- No package-level mutable state and no `init()`. Pass dependencies in.
- Define small interfaces where they are used. Accept interfaces, return concrete types.
- Run external commands only through `internal/execx`, with an argument slice. Never build a shell string from manifest input.
- Tests: standard `testing` package, table-driven with subtests, `go-cmp` for comparisons, fakes instead of mocks. Unit tests must not need Docker or the network.
- Every exported identifier has a doc comment. Every new source file starts with the license header used in existing files.
- Dependencies: standard library first. Approved: `cobra`, one maintained YAML library, `go-cmp` (tests only). Anything else needs an ADR in the same pull request.
- A `//nolint` comment needs a reason on the same line.

## Hard limits

- Work only in this repository and its local folder. Never create, change, or comment on anything in another repository or account.
- Never push to `main` directly, force-push `main`, change repository visibility, or delete the repository, tags or releases.
- Never weaken the branch ruleset, disable a check, or lower a lint or test standard to get a merge through. If a check is wrong, fix the check in its own pull request.
- No secrets in code, logs, issues or pull requests. Never print a token.
- Spend nothing. No paid GitHub features, larger runners, paid services or new accounts.
- The product makes no network calls and sends no telemetry beyond what a user's manifest asks for.
- Use `git` and `gh` rather than a browser. Use the browser only for a sign-in the owner must complete or a setting the CLI and API cannot change.
- If something needs the owner (a password, a two-factor code, a decision marked "owner decision"), stop and ask in one sentence.

## Working within the usage window

The owner's plan meters usage in five-hour windows, and a session can end without warning.

- Finish and merge one task before starting the next.
- Push after every commit.
- Prefer targeted commands (`go test ./internal/plan/...`) while iterating. Run `make verify` once before pushing.
- If the same failure survives three different attempts, stop. Write what you tried in the issue, label it `blocked`, and report it.

## End of every session

Reply with:

1. The segment, and whether it is complete.
2. Tasks merged, with pull request links.
3. Tasks not finished, and the exact state of each.
4. Anything that needs the owner.
5. Surprises: design changes, new dependencies, flaky checks.
