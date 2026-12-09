# Manifest reference

A rehearsal is described in one file, rehearsal.yaml. This page documents every field.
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

## Health

The health gate runs after installation and each upgrade hop. It checks the
listed steps in order. On failure, it starts again with capped backoff until
all pass or `health.timeout` expires. The result names the last failing check.

| Field | Default | Meaning |
|---|---|---|
| `health.checks` | `[]` | Ordered readiness steps |
| `health.timeout` | `2m` | Gate deadline |

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata: {name: healthy-app}
versions: ["1", "2"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
health:
  timeout: 90s
  checks:
    - name: API is ready
      http:
        url: http://127.0.0.1:8080/healthz
        status: 200
```

## Steps

A step needs a `name` and exactly one action: `http`, `exec`, or `sql`.
Steps run in `seed`, `health.checks`, either hook list, or `assertions`.
Assertions check data and behavior at the target version. See
[staged seeding](#staged-seeding-and-history) for `seed[].at` and
[variants](#variants) for `onlyVariants`.

| Field | Default | Meaning |
|---|---|---|
| `*.name` | — | Step label |
| `seed` | `[]` | Data creation |
| `assertions` | `[]` | Target checks |

Here `*` means one item in any step list. The HTTP assertion below is a
complete step example; the following subsections show its fields and other
actions.

### HTTP

HTTP steps send a request to an absolute HTTP or HTTPS URL. Redirects to a
different host are blocked. For Helm, `via` forwards a Service port in the
path's namespace to localhost for that step. HTTPS needs a certificate valid
for localhost when using `via`.

| Field | Default | Meaning |
|---|---|---|
| `*.http.url` | — | Absolute URL |
| `*.http.method` | `GET` | Request method |
| `*.http.headers` | `{}` | Request headers |
| `*.http.body` | empty | Request body |
| `*.http.status` | `0` | Expected status |
| `*.http.bodyContains` | empty | Required text |
| `*.http.bodyMatches` | empty | Required regex |
| `*.http.timeout` | Parent deadline | Request limit |
| `*.http.via.service` | — | Helm Service |
| `*.http.via.port` | — | Service port |

`via` requires both a Service name and a port from 1 to 65535. The forward
closes after success, failure, timeout, or interrupt.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata: {name: http-app}
versions: ["1", "2"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
assertions:
  - name: API serves the new version
    http:
      url: http://127.0.0.1:8080/version
      status: 200
      bodyContains: "2"
```

### Exec

An exec step runs an argument list, without a shell. Set `service` to run
inside a Compose service or Helm workload; omit it to run on the host.
Environment additions use `env`. A file in `stdinFile` resolves from the
manifest directory.

| Field | Default | Meaning |
|---|---|---|
| `*.exec.command` | — | Argument list |
| `*.exec.service` | Host | Target service |
| `*.exec.exitCode` | `0` | Expected exit |
| `*.exec.stdoutContains` | empty | Required text |
| `*.exec.stdoutEquals` | empty | Exact trimmed text |
| `*.exec.stdoutMatches` | empty | Required regex |
| `*.exec.stdinFile` | — | Standard input file |
| `*.exec.env` | `{}` | Environment additions |

Exec captures up to 1 MiB per output stream. Truncation is an error before
expectations run. For Compose, exit-code comparison starts only after Docker
confirms the command finished. Missing services and daemon failures are errors.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata: {name: exec-app}
versions: ["1", "2"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
assertions:
  - name: schema is current
    exec:
      service: app
      command: ["/app/check-schema"]
      stdoutEquals: ready
```

### SQL

A SQL step runs `psql`, `mysql`, or `mariadb` inside its named service. Give
exactly one of `file` or `query`; the client reads it on standard input.
`expect` compares the client's trimmed output. SQL captures up to 1 MiB per
stream and reports truncation as an error.

| Field | Default | Meaning |
|---|---|---|
| `*.sql.engine` | `postgres` | Database client |
| `*.sql.service` | — | Target service |
| `*.sql.user` | empty | Database user |
| `*.sql.database` | empty | Database name |
| `*.sql.file` | — | SQL file |
| `*.sql.query` | — | SQL text |
| `*.sql.expect` | empty | Expected output |
| `*.sql.env` | `{}` | Client environment |

Use `PGPASSWORD` for PostgreSQL or `MYSQL_PWD` with a supporting MySQL or
MariaDB client. [MySQL deprecates `MYSQL_PWD`](https://dev.mysql.com/doc/refman/8.4/en/environment-variables.html).
`sql.env` requires `sh` in the container and reserves names beginning with
`rehearse_sql_`. It keeps passwords out of command arguments, but a process
with container access may still read its environment. Use disposable credentials.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata: {name: sql-app}
versions: ["1", "2"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
assertions:
  - name: records survived
    sql:
      service: db
      user: app
      database: app
      query: select count(*) from records
      expect: "3"
```

## Hooks

Hooks run around every upgrade hop. `beforeUpgrade` runs before the target
changes; `afterUpgrade` runs after its health gate passes. Use them for work
such as snapshots or background-migration checks.

| Field | Default | Meaning |
|---|---|---|
| `hooks.beforeUpgrade` | `[]` | Before each hop |
| `hooks.afterUpgrade` | `[]` | After each health gate |

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata: {name: hooked-app}
versions: ["1", "2"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
hooks:
  beforeUpgrade:
    - name: save baseline
      exec:
        command: ["true"]
  afterUpgrade:
    - name: migration complete
      exec:
        command: ["true"]
```

## Retry

Use `retry` for a seed, hook, or assertion action that is safe to repeat.
It waits a fixed interval between attempts until success or timeout; the
parent phase or path can end it sooner. Results record attempts and the last
outcome. Health checks use the health gate's deadline and backoff instead.

| Field | Required | Meaning |
|---|---|---|
| `*.retry.timeout` | with `retry` | Total deadline |
| `*.retry.interval` | with `retry` | Delay between tries |

Both values must be positive Go durations.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata: {name: retry-app}
versions: ["1", "2"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
assertions:
  - name: migration completed
    retry: {timeout: 5m, interval: 10s}
    http:
      url: http://127.0.0.1:8080/migrations
      status: 200
      bodyContains: complete
```

## Timeouts

These limits bound deployment stages and a whole path. The parent path
limit can stop a step sooner than its own timeout. All durations must be
positive Go durations.

| Field | Default | Meaning |
|---|---|---|
| `timeouts.install` | `5m` | Initial deployment |
| `timeouts.upgrade` | `10m` | Each upgrade |
| `timeouts.path` | `30m` | Whole path |

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata: {name: timed-app}
versions: ["1", "2"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
timeouts:
  install: 8m
  upgrade: 12m
  path: 45m
```

## Redaction

Add environment variable names to `redact` to mask their values in progress
messages, reports, logs, and failure bundles. The runner also masks values
whose names contain `PASSWORD`, `SECRET`, `TOKEN`, or `KEY`. It checks step
and Compose environment maps for those names and masks URL user information.

| Field | Default | Meaning |
|---|---|---|
| `redact` | `[]` | Variable names to mask |

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata: {name: redacted-app}
versions: ["1", "2"]
target: {type: compose, compose: {file: compose.yaml, versionEnv: APP_VERSION}}
redact: [APP_CREDENTIAL]
```

### Limits

Redaction is best effort. Encoded, transformed, or unknown secrets may
remain. Avoid putting credentials in commands and SQL text.
