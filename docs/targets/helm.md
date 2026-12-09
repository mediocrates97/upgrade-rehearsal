# Helm target

For an application deployed with a Helm chart, each upgrade path runs in its own Kubernetes namespace. You
need an [`rehearse` installed](../install.md), `helm`, `kubectl`, a
reachable cluster, a chart, and images the cluster can pull. Choose a named
Kubernetes context before running anything.

## Describe a small application

Suppose your notes chart creates a Service named `notes` on port 8080 and
uses `image.tag` to select an application image. Its persistent volume claim
must keep the same data across chart upgrades. Adapt the chart, values key,
Service, and API paths below to your application. Save this manifest beside
`chart/` as `rehearsal.yaml`:

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: notes-helm-upgrade
versions: ["1.9.0", "2.0.0"]
target:
  type: helm
  helm:
    kubeContext: kind-notes-test
    release: notes
    chart: ./chart
    versionMode: imageTag
    imageTagValue: image.tag
health:
  checks:
    - name: notes API is ready
      http:
        url: http://notes.internal/healthz
        via: {service: notes, port: 8080}
        status: 200
seed:
  - name: create an old note
    http:
      url: http://notes.internal/api/notes
      via: {service: notes, port: 8080}
      method: POST
      headers: {Content-Type: application/json}
      body: '{"title":"first"}'
      status: 201
assertions:
  - name: old note remains
    http:
      url: http://notes.internal/api/notes/first
      via: {service: notes, port: 8080}
      status: 200
      bodyContains: first
```

`imageTag` keeps the local chart fixed and sets `image.tag` to each listed
version with Helm `--set-literal`. The `via` block opens a localhost
port-forward to the named Service for one HTTP step, then closes it. The URL
path and query stay the same. `exec` and `sql` steps can run inside a named
workload through `kubectl exec`.

## Check and run

Replace `kind-notes-test` with a context for a disposable test cluster, and
adapt the illustrative API calls. Check prerequisites and the path first:

```sh
rehearse doctor -f rehearsal.yaml
rehearse validate -f rehearsal.yaml
rehearse plan -f rehearsal.yaml
rehearse run -f rehearsal.yaml --out rehearsal-out --format json,html
```

You can pass `--kube-context NAME` to `doctor` or `run` to override the
manifest's context. Without a context from either place, `run` stops before
touching a cluster. It does not silently use the current context. Read
`rehearsal-out/report.html` after the run. A failure bundle includes pod logs
and `pods.txt`.

## Choose chart versions instead

For a chart published to a repository or OCI registry, use `chartVersion`.
The labels in `versions` become Helm's `--version` values. For example, a
repository chart can use:

```yaml
target:
  type: helm
  helm:
    kubeContext: kind-notes-test
    release: notes
    chart: notes
    repo: https://charts.example.org
    versionMode: chartVersion
    values: [values.yaml]
    set: {replicaCount: "1"}
```

An OCI chart can use `chart: oci://registry.example.org/charts/notes` without
`repo`. Local chart and values paths resolve from the manifest directory.
Helm's `--version` does not switch the source of a local chart, so use a
repository or OCI chart to compare published chart versions.

## Safety and limits

Each path creates a new randomly named namespace with an ownership label.
The runner sends the chosen context and namespace to every Helm and kubectl
command. Before teardown, it checks that the namespace still has its exact
ownership label; a changed label prevents deletion. Teardown also runs after
an install or upgrade failure. `--keep-on-failure` leaves a failed path for
inspection and requires you to remove it afterward.

Use a disposable cluster for CI or untrusted charts. Image pull and
scheduling failures are environment errors; an application crash loop can
be an application failure. A pass covers only this chart, cluster, images,
data, and checks. See the [manifest reference](../manifest.md#target) for
fields and the [reports reference](../reports.md) for image evidence.
