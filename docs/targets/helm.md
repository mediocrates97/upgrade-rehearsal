# Helm target

The Helm target rehearses one path in a new Kubernetes namespace. It works with
a local chart, a chart from a repository, or an OCI chart. The
[demo chart](../../examples/demo-app/chart/) and its
[manifest](../../examples/demo-app/helm-rehearsal.yaml) are runnable examples.
Helm support is on `main`. Check the latest release notes to see whether a
downloaded binary includes it; build from source for the newest changes.

## Prerequisites and safety

Install `helm`, `kubectl`, a reachable local Kubernetes cluster and the chart's
images. The [kind integration test](../../test/helm/helm_test.go) creates and
deletes its own cluster and loads the four demo app images. Run it with
`make test-helm-integration`; it also needs Docker. For a manual demo, create a
disposable kind cluster and load the images into it before running the manifest.

Name the kube context in `target.helm.kubeContext` or pass `--kube-context` to
`rehearse run`. The flag overrides the manifest value. Without either,
`rehearse run` exits 2 before touching a cluster. It never falls back to the
current context. Check access first:

```sh
bin/rehearse doctor -f examples/demo-app/helm-rehearsal.yaml \
  --kube-context kind-my-disposable-cluster
```

For each path, `rehearse` atomically creates a new namespace with a random
name and a unique ownership label. A name collision fails the path; it never
installs into an existing namespace. Every Helm and kubectl command carries the
selected context and generated namespace. Teardown checks the exact ownership
label before uninstalling the release and deleting the namespace. It does
nothing to a namespace it did not create or whose label changed. Teardown also
runs after an install or upgrade failure. `--keep-on-failure` intentionally
leaves a failed path for inspection; remove it yourself after checking its
namespace and ownership label. Use a disposable cluster for CI and for charts
you do not trust.

## Complete example

This manifest uses the demo chart and PostgreSQL. Save it beside `chart/` and
`seed/customers.sql`. Supply your disposable context on the command line.

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/mediocrates97/upgrade-rehearsal/main/schemas/rehearsal.v1alpha1.schema.json
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: demo-app-helm
versions: ["1.0.0", "1.1.0", "1.2.0", "2.0.0"]
target:
  type: helm
  helm:
    release: demo
    chart: ./chart
    versionMode: imageTag
    imageTagValue: app.image.tag
paths:
  to: "2.0.0"
  from:
    last: 3
  strategy: direct
  requiredStops: []
health:
  timeout: 1m
  checks:
    - name: api is up
      http:
        url: http://app.internal/healthz
        via:
          service: app
          port: 8080
        status: 200
seed:
  - name: create customers
    sql:
      service: db
      user: demo
      database: demo
      file: seed/customers.sql
assertions:
  - name: customer emails are normalized
    sql:
      service: db
      user: demo
      database: demo
      query: select count(*) from customers where email_normalized is distinct from lower(email)
      expect: "0"
  - name: api lists customers
    http:
      url: http://app.internal/customers
      via:
        service: app
        port: 8080
      status: 200
  - name: schema version is current
    exec:
      service: app
      command: ["/app/demo", "schema-version"]
      stdoutEquals: "2.0.0"
timeouts:
  install: 1m
  upgrade: 30s
  path: 5m
```

Run `bin/rehearse validate -f examples/demo-app/helm-rehearsal.yaml`, then
`bin/rehearse plan -f examples/demo-app/helm-rehearsal.yaml` before running.
The same seeded direct matrix as Compose has two failed upgrades and one pass.
Add `requiredStops: ["1.2.0"]` to make all paths pass. The
[main branch kind run](https://github.com/mediocrates97/upgrade-rehearsal/actions/runs/47529922241)
passed all four demo scenarios and uploaded the reports.

## Version modes and chart inputs

`chartVersion` is the default. Each version from `versions` becomes Helm's
`--version` for a repository or OCI chart. For example:

```yaml
target:
  type: helm
  helm:
    kubeContext: kind-my-disposable-cluster
    release: my-app
    chart: my-app
    repo: https://charts.example.org
    versionMode: chartVersion
    values: [values.yaml]
    set:
      replicaCount: "1"
```

`repo` passes the repository URL to Helm. An OCI reference can instead use
`chart: oci://registry.example.org/charts/my-app` without `repo`. A local
chart directory or archive is resolved relative to the manifest directory;
Helm's `--version` does not switch a local chart's source files, so use a
repository/OCI chart for chart-version comparisons.

`imageTag` keeps the chart fixed and sets one values key to each version with
Helm `--set-literal`. The complete demo uses `app.image.tag`. `values` files
resolve relative to the manifest; `set` pairs are additional literal values.
The cluster must be able to fetch each image, or you must load it into kind.
Image pull failures are environment errors. A readiness deadline is classified
from pod state: a crash loop is an application failure, while image pull and
scheduling failures are environment errors.

An HTTP step's `via` block opens a localhost `kubectl port-forward` to the
named Service for that step only. The URL path and query remain unchanged; the
forward closes after success, failure, timeout or interrupt. `exec` and `sql`
steps run with `kubectl exec` in the named workload. A plain name such as `db`
means `deployment/db`; use a resource-qualified name for another workload.
Failure bundles include pod logs and `pods.txt`.

## CI with a disposable cluster

The [Helm integration workflow](../../.github/workflows/helm-integration.yml)
creates a kind cluster inside its test job, loads local demo images, runs the
four matrices, uploads reports and deletes the cluster. It runs on pushes to
`main` and nightly; pull requests run it when the Helm target or demo chart
changes. It is intentionally separate from `ci-ok` because it is slower.
Use the same pattern for your project: build or pull test images, create a
fresh cluster, pass its named context explicitly, and remove the cluster even
when the rehearsal fails.
