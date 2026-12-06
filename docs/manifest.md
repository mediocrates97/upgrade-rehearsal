# Manifest reference

Save this complete minimal manifest as `rehearsal.yaml` next to your Compose
file, then run `rehearse validate`. At least one version must precede the
target version; the default source selector uses all older versions.

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/mediocrates97/upgrade-rehearsal/main/schemas/rehearsal.v1alpha1.schema.json
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: my-app
versions: ["1.0", "2.0"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
```

The schema header enables YAML Language Server completion and structural
checks. `rehearse validate` also checks version order, referenced files and
other semantic rules. Paths in `file` fields are relative to the manifest's
directory. Durations use Go notation, such as `90s`, `2m`, or `1h30m`.

In the tables, **conditional** means required when the containing block is
selected. A dash means there is no default; optional fields can be omitted.
The examples are short values to place at the indicated YAML path.

## Identity and versions

| Field | Type | Required | Default | Example |
|---|---|---|---|---|
| `apiVersion` | string | yes | — | `rehearsal/v1alpha1` |
| `kind` | string | yes | — | `Rehearsal` |
| `metadata` | object | yes | — | `name: my-app` |
| `metadata.name` | string | yes | — | `my-app` |
| `versions` | nonempty list of strings or objects with unique names | yes | — | `["1.0", {name: "2.0"}]` |
| `versions[].name` | string | for object entries | — | `"2.0"` |
| `versions[].compose` | object | no | use the target file | `file: versioned/compose.v2.yaml` |
| `versions[].compose.file` | file path | when `compose` is set | — | `versioned/compose.v2.yaml` |
| `versions[].env` | map of variable names to strings | no | inherit the target environment | `DB_IMAGE_TAG: "16"` |

List versions oldest first. Version labels are compared by position in this
list and can use any version naming scheme. `paths` always refers to names.

With Compose, an object entry can replace the default file and override
individual values from `target.compose.env`. Relative files resolve against
the manifest directory. Compose variable names match `[A-Za-z_][A-Za-z0-9_]*`.
Both environment maps reserve `versionEnv` for `rehearse`.

## Variants

Variants name configurations to run across the same upgrade paths. Each
variant can add Compose files after the selected version's file and override
environment values. Compose resolves files in the listed order, so later
files take precedence. With no `variants` block, existing path behavior is
unchanged. Variant names use lowercase letters, digits and hyphens, beginning
with a letter, and must be unique. Variants require a Compose target.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: matrix-app
versions: ["1.0", "2.0"]
variants:
  - name: sqlite
  - name: postgres
    compose:
      files: [compose.yaml]
    env:
      DB_TYPE: postgres
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
```

| Field | Type | Required | Default | Example |
|---|---|---|---|---|
| `variants` | list of named variants | no | no variant dimension | `[{name: sqlite}]` |
| `variants[].name` | unique lowercase name | yes | — | `postgres` |
| `variants[].compose.files` | nonempty list of extra file paths | when `compose` is set | — | `[compose.postgres.yaml]` |
| `variants[].env` | map of variable names to strings | no | `{}` | `DB_TYPE: postgres` |

Seed steps, health checks and assertions can use `onlyVariants: [postgres]`.
The named variants must exist, and the list must not be empty. Steps without
this field run for every variant. Hooks remain common to every variant.
`plan` and `run` expand each source path once per variant; IDs end in the
variant name. Repeat `--variant NAME` to select variants. HTML reports show
one matrix per variant, while Markdown and `result.json` label each path.

To rehearse an unreleased image or chart version, append it at invocation
time with `rehearse plan --candidate nightly` or `rehearse run --candidate
nightly`. It becomes the target, and the previous last version may become a
source path. The candidate inherits the last listed version's Compose file
and environment. Use `--candidate-compose-file compose.nightly.yaml` to
replace its file or repeat `--candidate-env KEY=VALUE` to override values.
These two override flags require a Compose target. The manifest on disk is
unchanged; `rehearse validate` checks only the listed versions.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: versioned-app
versions:
  - "1.9.0"
  - name: "2.0.0"
    compose:
      file: versioned/compose.v2.yaml
    env:
      DB_IMAGE_TAG: "16"
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
    env:
      DB_IMAGE_TAG: "15"
```

## Target

| Field | Type | Required | Default | Example |
|---|---|---|---|---|
| `target` | object | yes | — | `type: compose` |
| `target.type` | `compose` or `helm` | yes | — | `compose` |
| `target.compose` | object | conditional: Compose | — | `file: compose.yaml` |
| `target.compose.file` | file path | conditional: Compose | — | `compose.yaml` |
| `target.compose.versionEnv` | string | conditional: Compose | — | `APP_VERSION` |
| `target.compose.env` | map of variable names to strings | no | `{}` | `DB_IMAGE_TAG: "15"` |
| `target.helm` | object | conditional: Helm | — | `chart: ./chart` |
| `target.helm.kubeContext` | string | conditional: no `--kube-context` flag | — | `kind-rehearse` |
| `target.helm.release` | string | yes for Helm | — | `demo` |
| `target.helm.chart` | local path, repository chart or OCI reference | yes for Helm | — | `./chart` |
| `target.helm.repo` | repository URL | no | — | `https://charts.example.org` |
| `target.helm.versionMode` | `chartVersion` or `imageTag` | no | `chartVersion` | `imageTag` |
| `target.helm.imageTagValue` | values key | yes for `imageTag` | — | `image.tag` |
| `target.helm.values` | list of local file paths | no | `[]` | `[values.yaml]` |
| `target.helm.set` | map of values keys to strings | no | `{}` | `replicaCount: "1"` |

Exactly one target block must match `target.type`. Local chart and values paths
resolve against the manifest directory. A Helm run requires an explicit kube
context in the manifest or `--kube-context`; it never uses the current context.
See the [Compose](targets/compose.md) and [Helm](targets/helm.md) target guides
for complete scenarios and the Helm namespace safety model.

## Upgrade paths

| Field | Type | Required | Default | Example |
|---|---|---|---|---|
| `paths` | object | no | defaults below | `strategy: stepwise` |
| `paths.to` | listed version string | no | last `versions` entry | `"2.0"` |
| `paths.from` | object | no | all older versions | `last: 2` |
| `paths.from.last` | positive integer | selector | — | `2` |
| `paths.from.all` | boolean | selector | `true` when no selector is given | `true` |
| `paths.from.versions` | list of listed version strings | selector | — | `["1.0"]` |
| `paths.strategy` | `direct` or `stepwise` | no | `direct` | `stepwise` |
| `paths.requiredStops` | list of listed version strings | no | empty | `["1.5"]` |
| `paths.history` | ordered list of listed older versions | no | empty | `["1.0", "1.5"]` |

Use one `paths.from` selector. Every source must precede `paths.to`. Explicit
source versions and required stops follow the order of `versions`; required
stops can equal the target but cannot come after it. `direct` hops from each
source toward the target, including required stops. `stepwise` visits each
intermediate version. See [Upgrade paths](concepts/paths.md) for worked plans
and guidance on choosing a strategy.

`paths.history` prepares older data before each rehearsed path. For a path
from `2.0` to `3.0` with history `["1.0", "1.5"]`, the runner installs `1.0`,
upgrades to `1.5` and `2.0`, then rehearses the `2.0` to `3.0` path. A path
from `1.5` uses only `1.0` as history; a path from `1.0` uses none. History
failures are reported as errors, not product findings for the rehearsed path.

## Health, steps and hooks

| Field | Type | Required | Default | Example |
|---|---|---|---|---|
| `health` | object | no | defaults below | `timeout: 2m` |
| `health.timeout` | Go duration | no | `2m` | `90s` |
| `health.checks` | list of steps | no | empty | `- name: api is up` |
| `seed` | list of steps | no | empty | `- name: add customers` |
| `seed[].at` | listed version string | no | initial installed version | `"1.5"` |
| `hooks` | object | no | empty | `beforeUpgrade: []` |
| `hooks.beforeUpgrade` | list of steps | no | empty | `- name: backup` |
| `hooks.afterUpgrade` | list of steps | no | empty | `- name: migrate` |
| `assertions` | list of steps | no | empty | `- name: customers survived` |
| `*.name` | string | conditional: every step | — | `api is up` |
| `*.retry` | object | no | one attempt | `{timeout: 5m, interval: 10s}` |
| `*.retry.timeout` | positive Go duration | yes for `retry` | — | `5m` |
| `*.retry.interval` | positive Go duration | yes for `retry` | — | `10s` |
| `*.http` | object | one action per step | — | `url: http://localhost:8080/healthz` |
| `*.http.url` | absolute HTTP(S) URL | conditional: HTTP | — | `http://localhost:8080/healthz` |
| `*.http.via` | object | no | — | `service: app` |
| `*.http.via.service` | Kubernetes service name | yes for `via` | — | `app` |
| `*.http.via.port` | service port, 1–65535 | yes for `via` | — | `8080` |
| `*.http.status` | integer | no | `0` | `200` |
| `*.http.bodyContains` | string | no | empty | `ready` |
| `*.http.method` | HTTP method | no | `GET` | `POST` |
| `*.http.headers` | string map | no | empty | `{Accept: application/json}` |
| `*.http.body` | string | no | empty | `{"ready":true}` |
| `*.http.timeout` | positive Go duration | no | parent deadline | `5s` |
| `*.http.bodyMatches` | regular expression | no | empty | `^ready` |
| `*.exec` | object | one action per step | — | `service: app` |
| `*.exec.service` | string | no | host command when omitted | `app` |
| `*.exec.command` | nonempty string list | conditional: exec | — | `["/app/demo", "status"]` |
| `*.exec.exitCode` | integer | no | `0` | `0` |
| `*.exec.stdoutContains` | string | no | empty | `ready` |
| `*.exec.stdoutEquals` | string, trimmed comparison | no | empty | `ready` |
| `*.exec.stdoutMatches` | regular expression | no | empty | `^ready` |
| `*.exec.stdinFile` | file path | no | — | `seed/input.txt` |
| `*.exec.env` | string map | no | empty | `{MODE: check}` |
| `*.sql` | object | one action per step | — | `service: db` |
| `*.sql.engine` | `postgres`, `mysql`, or `mariadb` | no | `postgres` | `mariadb` |
| `*.sql.service` | string | conditional: SQL | — | `db` |
| `*.sql.user` | string | no | empty | `app` |
| `*.sql.database` | string | no | empty | `app` |
| `*.sql.file` | file path | one of file or query | — | `seed/customers.sql` |
| `*.sql.query` | string | one of file or query | — | `select count(*) from customers` |
| `*.sql.expect` | string | no | empty | `3` |
| `*.sql.env` | map of shell variable names to strings | no | empty | `{MYSQL_PWD: "example-only"}` |

`*` stands for an item in `health.checks`, `seed`, either hook list, or
`assertions`. Each step needs a name and exactly one of `http`, `exec`, or
`sql`. A SQL action uses exactly one of `file` or `query`.
SQL runs `psql`, `mysql`, or `mariadb` inside the named service. The client
reads SQL from standard input. For a query, the step compares the client's
trimmed output with `expect`. Use `PGPASSWORD` with PostgreSQL and
`MYSQL_PWD` with MariaDB or a MySQL client that supports it. MySQL has
[deprecated `MYSQL_PWD`](https://dev.mysql.com/doc/refman/8.4/en/environment-variables.html),
so check the client version used by the scenario. The SQL step passes `env`
through stdin and exports it inside the container before starting the client.
Password values supplied this way are kept out of command arguments and
masked in captured output. `sql.env` requires `sh` in the container and
reserves variable names starting with `rehearse_sql_`. Use disposable
credentials for rehearsals because container processes with sufficient
access can read a client's environment.

Exec and SQL steps capture up to 1 MiB each of stdout and stderr. If
either stream is cut, the step reports an error before evaluating its
expectations. Reduce the command or query output and run the check again.
For Compose services, `exitCode` applies only after Docker confirms that
the launched command finished. An unavailable service, invalid Compose
configuration, or daemon failure is a step error.

The health gate reruns its checks in order until all pass or `health.timeout`
expires. It stops each attempt at the first failing check, waits with capped
exponential backoff, and reports that check's last message on timeout.
For seeds, hooks, and assertions, `retry` repeats the action after a fixed
interval until it passes or the total timeout expires. The parent phase or
path can end it sooner. The result records the number of attempts and the
final outcome. Use retry with polling steps or actions that are safe to
repeat. The health gate uses its own deadline and backoff even when a check
has a `retry` block.
Each HTTP attempt sends one request and may follow redirects on the same
host. Redirects to another host are blocked.
For a Helm target, `http.via` opens a short-lived port-forward to the named
service in the path's namespace and rewrites the URL host and port to localhost.
The forward closes after the check, including on failure or timeout. Use an
HTTP endpoint or a certificate valid for localhost when the URL uses HTTPS.
An exec step runs inside `service` when it is set, or on the host when omitted.
Its `env` values are passed as command environment additions on the host or
through the container's `env` executable; no shell interprets the command.

## Timeouts and redaction

| Field | Type | Required | Default | Example |
|---|---|---|---|---|
| `timeouts` | object | no | defaults below | `path: 45m` |
| `timeouts.install` | positive Go duration | no | `5m` | `8m` |
| `timeouts.upgrade` | positive Go duration | no | `10m` | `12m` |
| `timeouts.path` | positive Go duration | no | `30m` | `45m` |
| `redact` | list of strings | no | empty | `["POSTGRES_PASSWORD"]` |

All durations, including `health.timeout`, must be positive. The strings in
`redact` name sensitive values to remove from captured output and reports.
The runner masks the current values of those environment variables, values
whose variable names contain `PASSWORD`, `SECRET`, `TOKEN`, or `KEY`, and URL
user information in progress messages, results, logs, and failure bundles.
It also checks environment maps in manifest steps and Compose settings, and masks the quoted forms
used in assertion messages. Matching is best effort. Other transformations,
encodings, and unknown secrets may remain. Avoid putting credentials in
commands and query text.
