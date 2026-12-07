# Manifest reference

Use this reference to describe a rehearsal for an installed `rehearse` binary.
Save `rehearsal.yaml` beside the files it names, then run `rehearse validate`.
Paths in file fields resolve from that directory. Durations use Go notation,
such as `90s` or `2m`.

## Smallest manifest

This manifest rehearses a direct upgrade from `1` to `2` with Compose. The
schema comment enables editor completion; the CLI checks semantic rules too.

| Field | Required | Meaning |
|---|---|---|
| `apiVersion` | yes | Manifest format |
| `kind` | yes | `Rehearsal` |
| `metadata.name` | yes | Scenario name |
| `versions` | yes | Oldest first |
| `target` | yes | Deployment method |

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/mediocrates97/upgrade-rehearsal/main/schemas/rehearsal.v1alpha1.schema.json
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: my-app
versions: ["1", "2"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
```

## Versions

List unique versions oldest first. Their positions set upgrade order; labels
need not be semantic versions. Object entries can replace a Compose file or
override target environment values for one version.

| Field | Default | Meaning |
|---|---|---|
| `versions` | — | Names or objects |
| `versions[].name` | — | Object label |
| `versions[].compose.file` | Target file | Version's Compose file |
| `versions[].env` | Target environment | Variable overrides |

Compose file paths are relative to the manifest. Variable names match
`[A-Za-z_][A-Za-z0-9_]*`. The target's `versionEnv` name is reserved.
For an unreleased target, use the [candidate flags](cli.md#unreleased-candidates).

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: versioned-app
versions:
  - "1"
  - name: "2"
    compose:
      file: compose.yaml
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

Choose exactly one target block matching `target.type`. See the
[Compose](targets/compose.md) and [Helm](targets/helm.md) guides for setup.

### Compose

Compose uses a file and a variable that selects each application's image.
The file can reference other environment values in `target.compose.env`.

| Field | Required | Default |
|---|---|---|
| `target.type` | yes | — |
| `target.compose.file` | yes | — |
| `target.compose.versionEnv` | yes | — |
| `target.compose.env` | no | `{}` |

Compose file paths resolve from the manifest. Environment variable names
follow the rule in [Versions](#versions); do not set `versionEnv` in the map.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: compose-app
versions: ["1", "2"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
    env:
      DB_IMAGE_TAG: "16"
```

### Helm

Helm can use a local chart, a repository chart, or an OCI reference. A run
needs `kubeContext` here or `--kube-context` at invocation time; it never
uses the current context implicitly.

| Field | Required | Default |
|---|---|---|
| `target.helm.release` | yes | — |
| `target.helm.chart` | yes | — |
| `target.helm.kubeContext` | at run time | — |
| `target.helm.repo` | no | — |
| `target.helm.versionMode` | no | `chartVersion` |
| `target.helm.imageTagValue` | for `imageTag` | — |
| `target.helm.values` | no | `[]` |
| `target.helm.set` | no | `{}` |

`chartVersion` passes each version to Helm as the chart version. For
`imageTag`, the chart stays fixed and `imageTagValue` names the values key to
set. Local chart and values paths resolve from the manifest directory.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: helm-app
versions: ["1", "2"]
target:
  type: helm
  helm:
    chart: chart
    kubeContext: kind-rehearse
    release: demo
    versionMode: imageTag
    imageTagValue: image.tag
    values: [chart/values.yaml]
    set:
      replicaCount: "1"
```

## Paths

Choose a target version and source selector. `direct` visits only required
stops; `stepwise` visits every intermediate version. See [upgrade paths](concepts/paths.md)
for worked plans.

| Field | Default | Meaning |
|---|---|---|
| `paths.to` | Last version | Target |
| `paths.from.all` | `true` | All older sources |
| `paths.from.last` | — | Recent source count |
| `paths.from.versions` | — | Named sources |
| `paths.strategy` | `direct` | Hop selection |
| `paths.requiredStops` | `[]` | Ordered stops |

Use one `paths.from` selector. Every source must precede the target.
Required stops follow version order and cannot come after the target.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: paths-app
versions: ["1", "2", "3"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
paths:
  to: "3"
  from:
    all: true
  strategy: direct
  requiredStops: ["2"]
```

## Variants

Use variants to run the same paths with different Compose files or
environment values. Names are unique, lowercase path-safe labels. Each
variant's files follow the version's file in order; its environment values
override the selected version's values. Variants require a Compose target.

| Field | Default | Meaning |
|---|---|---|
| `variants[].name` | — | Matrix label |
| `variants[].compose.files` | `[]` | Additional files |
| `variants[].env` | `{}` | Variable overrides |
| `*.onlyVariants` | all variants | Step selection |

`onlyVariants` applies to seed, health, and assertion steps. It must name
existing variants and cannot be empty. Hooks run for all variants. `plan`
and `run` expand each path by variant; repeat `--variant NAME` to filter.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: matrix-app
versions: ["1", "2"]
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

## Staged seeding and history

History prepares data on older versions before a path begins. A seed with
`at` runs when its named version is reached. An untagged seed runs after the
initial installation. History failures are errors because the rehearsed path
has not started.

| Field | Default | Meaning |
|---|---|---|
| `paths.history` | `[]` | Older preparation versions |
| `seed` | `[]` | Data creation steps |
| `seed[].at` | Initial install | Seed version |

List history versions in order and before the target. A path starting at a
history version skips that version in preparation.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: history-app
versions: ["1", "2", "3"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
paths:
  to: "3"
  from:
    versions: ["2"]
  history: ["1"]
seed:
  - name: create old data
    at: "1"
    exec:
      command: ["true"]
  - name: add recent data
    at: "2"
    exec:
      command: ["true"]
```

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
