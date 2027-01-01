# Command reference

This page lists every rehearse command and its flags, and what each exit code means. The descriptions are the CLI's own help text.

The examples assume a `rehearsal.yaml` manifest in the current directory.
Run `rehearse plan` to find path IDs and variant names for your manifest.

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
| `--clone-from` | copy named volumes from a running Compose project | `--clone-from notes` |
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
