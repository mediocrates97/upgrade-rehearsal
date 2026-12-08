# Composite action reference

Use the [composite action](../../action.yml) to run a released
`rehearse` binary on a Linux or macOS GitHub Actions runner. It needs Docker
Compose, the preinstalled `gh` CLI, Python 3 and `contents: read` permission.

The action resolves `version: latest` to the latest GitHub release, downloads
the matching archive and `checksums.txt`, and verifies the archive before
running it. Pin a release tag or, preferably, the corresponding full commit
SHA in production workflows. The action source and downloaded binary are
independent: set `version` explicitly when pinning the action source.

| Input | Default | Meaning |
| --- | --- | --- |
| `version` | `latest` | Release tag for the CLI binary. |
| `manifest` | `rehearsal.yaml` | Manifest relative to `working-directory`. |
| `candidate` | empty | Append an unreleased version as the target. |
| `working-directory` | `.` | Directory relative to the checkout. |
| `formats` | `json,html,junit` | Comma-separated output formats. |
| `out` | `rehearsal-out` | Output directory relative to `working-directory`. |
| `args` | empty | Extra run arguments. |
| `upload-artifact` | `true` | Upload output directory. |

`args` splits shell-style words without running a shell. Artifact upload also
runs when a path fails.

`result-path` is the absolute path to `result.json` when the invocation writes
one. `passed`, `failed` and `errored` count path states in that file and default
to zero when the invocation writes no result. `exit-code` is the exact exit
status of `rehearse run`. When the action generates a Markdown table from the
current result, it sets `summary-path` and appends the table to the job summary.

The action fails when `rehearse run` returns a nonzero status. A download or
checksum error also fails the action and may leave the result outputs empty.

For a pull request image tagged with its commit SHA, set `candidate` to that
tag. The candidate inherits the last manifest version's Compose configuration.
Use `args` for `--candidate-compose-file` or repeated `--candidate-env` values
when the build needs different deployment settings.

## Limits

The action supports Linux and macOS runners. It does not support Windows.
Its result counts come from the current `result.json`; they are zero when
the CLI writes no result.
