# Composite action reference

The repository root [`action.yml`](../../action.yml) runs a released
`rehearse` binary on a Linux or macOS GitHub Actions runner. It needs Docker
Compose, the preinstalled `gh` CLI, Python 3 and `contents: read` permission.
Windows runners are not supported by the action.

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
| `args` | empty | Extra `rehearse run` arguments, split as shell-style words without running a shell. |
| `upload-artifact` | `true` | Upload the output directory, including when a path fails. |

`result-path` is the absolute path to `result.json` when the invocation writes
one. `passed`, `failed` and `errored` count path states in that file and default
to zero when the invocation writes no result. `exit-code` is the exact exit
status of `rehearse run`. When the action generates a Markdown table from the
current result, it sets `summary-path` and appends the table to the job summary.

The action fails when `rehearse run` returns a nonzero status. The artifact
upload still runs after a failed rehearsal. A failure before the CLI starts,
such as a download or checksum error, also fails the action and may leave
the result outputs empty.

For a pull request image tagged with its commit SHA, set `candidate` to that
tag. The candidate inherits the last manifest version's Compose configuration.
Use `args` for `--candidate-compose-file` or repeated `--candidate-env` values
when the build needs different deployment settings.
