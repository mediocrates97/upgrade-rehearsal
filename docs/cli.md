# Command reference

Use this reference to run every `rehearse` command and flag with an installed binary.
Commands and flag descriptions come from the current CLI help.

The examples assume a `rehearsal.yaml` manifest in the current directory.
Add a flag example to the command above its table. Run `rehearse plan` first
to see path IDs and variant names.

## Unreleased candidates

Use `--candidate NAME` with `plan` or `run` to append an unreleased version as the target.
The previous last version may become a source path. The candidate inherits its Compose
file and environment. Use `--candidate-compose-file` to replace that file or repeat
`--candidate-env KEY=VALUE` to override values. Those overrides require a Compose target.
The manifest on disk stays unchanged; `validate` checks its listed versions only.

## Exit codes

`rehearse` returns 0 when the command succeeds and all run paths pass.
Code 1 means at least one path failed an application check.
Code 2 means the command or manifest is invalid.
Code 3 means an environment or execution error prevented a reliable result.

## `rehearse`

Rehearse self-hosted software upgrades

```sh
rehearse --help
```

| Flag | Help text | Example |
|---|---|---|
| `-h`, `--help` | help for rehearse | `--help` |

## `rehearse completion`

Generate the autocompletion script for rehearse for the specified shell.

```sh
rehearse completion --help
```

| Flag | Help text | Example |
|---|---|---|
| `-h`, `--help` | help for completion | `--help` |

## `rehearse completion bash`

Generate the autocompletion script for the bash shell.

```sh
rehearse completion bash > rehearse.bash
```

| Flag | Help text | Example |
|---|---|---|
| `-h`, `--help` | help for bash | `--help` |
| `--no-descriptions` | disable completion descriptions | `--no-descriptions` |

## `rehearse completion fish`

Generate the autocompletion script for the fish shell.

```sh
rehearse completion fish > rehearse.fish
```

| Flag | Help text | Example |
|---|---|---|
| `-h`, `--help` | help for fish | `--help` |
| `--no-descriptions` | disable completion descriptions | `--no-descriptions` |

## `rehearse completion powershell`

Generate the autocompletion script for powershell.

```sh
rehearse completion powershell > rehearse.ps1
```

| Flag | Help text | Example |
|---|---|---|
| `-h`, `--help` | help for powershell | `--help` |
| `--no-descriptions` | disable completion descriptions | `--no-descriptions` |

## `rehearse completion zsh`

Generate the autocompletion script for the zsh shell.

```sh
rehearse completion zsh > rehearse.zsh
```

| Flag | Help text | Example |
|---|---|---|
| `-h`, `--help` | help for zsh | `--help` |
| `--no-descriptions` | disable completion descriptions | `--no-descriptions` |

## `rehearse doctor`

Check target prerequisites

```sh
rehearse doctor
```

| Flag | Help text | Example |
|---|---|---|
| `-f`, `--file` | manifest file to select target checks | `-f rehearsal.yaml` |
| `-h`, `--help` | help for doctor | `--help` |
| `--kube-context` | explicit Kubernetes context for Helm checks | `--kube-context kind-test` |

## `rehearse help`

Help provides help for any command in the application.

```sh
rehearse help run
```

| Flag | Help text | Example |
|---|---|---|
| `-h`, `--help` | help for help | `--help` |

## `rehearse plan`

Show upgrade paths

```sh
rehearse plan -f rehearsal.yaml
```

| Flag | Help text | Example |
|---|---|---|
| `--candidate` | append this version as the target | `--candidate nightly` |
| `--candidate-compose-file` | Compose file for the candidate version | `--candidate nightly --candidate-compose-file compose.nightly.yaml` |
| `--candidate-env` | candidate environment KEY=VALUE; repeat for more | `--candidate nightly --candidate-env APP_IMAGE=app:nightly` |
| `-f`, `--file` | manifest file (default "rehearsal.yaml") | `-f rehearsal.yaml` |
| `-h`, `--help` | help for plan | `--help` |
| `-o`, `--output` | output format: text or json (default "text") | `-o json` |
| `--variant` | show only this variant; repeat to select more | `--variant postgres` |

## `rehearse report`

Render a saved rehearsal result

```sh
rehearse report --from rehearsal-out/result.json
```

| Flag | Help text | Example |
|---|---|---|
| `--format` | output format: html, junit or markdown (default "html") | `--format junit` |
| `--from` | saved result.json (default "result.json") | `--from rehearsal-out/result.json` |
| `-h`, `--help` | help for report | `--help` |
| `-o`, `--output` | write to a file instead of standard output | `-o report.html` |

## `rehearse run`

Run upgrade rehearsal paths

```sh
rehearse run -f rehearsal.yaml
```

| Flag | Help text | Example |
|---|---|---|
| `--candidate` | append this version as the target | `--candidate nightly` |
| `--candidate-compose-file` | Compose file for the candidate version | `--candidate nightly --candidate-compose-file compose.nightly.yaml` |
| `--candidate-env` | candidate environment KEY=VALUE; repeat for more | `--candidate nightly --candidate-env APP_IMAGE=app:nightly` |
| `--fail-fast` | skip remaining paths after a failure | `--fail-fast` |
| `-f`, `--file` | manifest file (default "rehearsal.yaml") | `-f rehearsal.yaml` |
| `--format` | comma-separated reports: json,junit,html,markdown (default "json,html") | `--format junit` |
| `-h`, `--help` | help for run | `--help` |
| `--keep-on-failure` | keep a failed target for inspection | `--keep-on-failure` |
| `--kube-context` | explicit Kubernetes context for a Helm target | `--kube-context kind-test` |
| `--out` | result directory (default "./rehearsal-out") | `--out rehearsal-out` |
| `--path` | run only this path ID; repeat to select more | `--path path-0-1` |
| `--variant` | run only this variant; repeat to select more | `--variant postgres` |

## `rehearse validate`

Check a rehearsal manifest

```sh
rehearse validate -f rehearsal.yaml
```

| Flag | Help text | Example |
|---|---|---|
| `-f`, `--file` | manifest file (default "rehearsal.yaml") | `-f rehearsal.yaml` |
| `-h`, `--help` | help for validate | `--help` |

## `rehearse version`

Print version and build information

```sh
rehearse version
```

| Flag | Help text | Example |
|---|---|---|
| `-h`, `--help` | help for version | `--help` |
