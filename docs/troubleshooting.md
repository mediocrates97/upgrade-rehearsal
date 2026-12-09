# Troubleshooting

When a path does not pass, this page helps you find out why and what to change before you run it again.
You need [`rehearse` installed](install.md), your manifest, and
access to the Docker daemon or Kubernetes context used by the run. Start with
`rehearse doctor -f rehearsal.yaml`, then read `rehearsal-out/result.json`
and the path's failure bundle. Use your actual output directory if you set
`--out`.

The [exit codes](cli.md#exit-codes) distinguish failed application checks from
invalid input and execution errors.

## Docker Compose

### Docker is unavailable

If `doctor` reports that the daemon is unavailable, start Docker and wait for
`docker info` to succeed. Check the selected Docker context and your access
to its socket. Then rerun `rehearse doctor -f rehearsal.yaml`. A stopped
daemon prevents the path from exercising the application.

### A port is already in use

If Compose reports `port is already allocated`, another process owns a host
port in your Compose file. For a notes service published on `127.0.0.1:18080`,
inspect the listener with `lsof -nP -iTCP:18080 -sTCP:LISTEN` and `docker ps`.
Stop your own conflicting service or change the published port. Update the
manifest's HTTP URLs to match, then run `rehearse validate -f rehearsal.yaml`.
Paths run sequentially, so they can reuse one host port.

### An image tag cannot be pulled

If `install image pull` or `upgrade image pull` fails, check the image name
and the variable that selects its tag. For a notes image selected by
`APP_VERSION`, run `docker image inspect registry.example.org/notes:1.9`
with your real registry and version. Confirm that Docker can access a private
registry before rerunning. An absent tag or denied pull is an environment
error; the upgrade has not been tested.

### A health check times out

Read the path bundle's `logs.txt` and `compose-ps.txt`. Compare the health URL
with the Compose port mapping and check whether the service starts. Fix an
incorrect endpoint or a startup failure. Increase `health.timeout` only if
the service is healthy but needs more time. The health gate retries its
checks until that deadline.

If the application connects to PostgreSQL over TCP, probe its TCP address.
A local socket check can pass while PostgreSQL's temporary initialization
server is running, before the application can connect.

### Resources remain after an interrupted run

A forced kill or daemon crash can leave a rehearsal project behind. Find its
exact Compose project name before removing anything:

```sh
docker ps -a --filter label=com.docker.compose.project \
  --format '{{.Label "com.docker.compose.project"}}'
docker volume ls --filter label=com.docker.compose.project \
  --format '{{.Label "com.docker.compose.project"}}'
```

For a project that belongs to your notes rehearsal, set `PROJECT` to that
name and run the command from the directory containing its Compose file:

```sh
APP_VERSION=1.9 docker compose -p PROJECT -f compose.yaml \
  down --volumes --remove-orphans
```

Include any version or variant override files used by the run. `down
--volumes` deletes that project's rehearsal data. Check its containers,
networks, and volumes again afterward.

## Helm

### The context or cluster is unavailable

`rehearse` needs an explicit context in `target.helm.kubeContext` or
`--kube-context`. Check the name with `kubectl config get-contexts` and test
access with `kubectl --context CONTEXT cluster-info`. Run
`rehearse doctor -f rehearsal.yaml --kube-context CONTEXT` before retrying.
The runner does not silently use your current context.

### A chart or image cannot be fetched

Check the chart name and repository or OCI reference in the manifest. For a
published chart, use `helm show chart CHART --version VERSION` with the chart
and version you intend to run; add `--repo URL` for a chart repository. For
a private registry, verify that both Helm and the cluster can authenticate.
A chart fetch or pod image pull error means the deployment environment could
not reach the requested artifact.

### Pods do not become ready

Open the bundle's `pods.txt` and pod logs, then inspect the named rehearsal
namespace with `kubectl --context CONTEXT -n NAMESPACE get pods`. Look for
image pull, scheduling, storage, and crash-loop messages. Fix the cluster or
chart condition before increasing a timeout. An application crash may be an
application failure; a scheduling or pull problem is an environment error.

### A service check cannot connect

For an HTTP step with `via`, confirm that its Service name and port match
the chart. The runner opens a port-forward for that step and closes it
afterward. Check the Service and endpoints in the rehearsal namespace with
`kubectl --context CONTEXT -n NAMESPACE get services,endpoints`. If you used
`--keep-on-failure`, inspect the namespace and its ownership label before
removing it manually. See the [Helm guide](targets/helm.md#safety-and-limits).

## Read a failure bundle

The short summary says whether a path passed, failed, or ended in error.
`result.json` names its `failedPhase`, `failedHop`, `failedStep`, and `bundle`.
In that bundle, read `timeline.tsv` for phase order, `step-*.txt` for check
output, `logs.txt` for application logs, and `resolved-manifest.yaml` for
effective file paths. Compose adds `compose-ps.txt`; Helm adds `pods.txt`.
The bundle is collected before teardown, so logs remain after the target is
removed. See [reports](reports.md) for the report formats.

## Limits

A failed assertion describes the behavior checked by that scenario. An
environment error may stop the upgrade before the application can be judged.
Use the path's versions, target, variant, and seed data when reproducing a
result; a different deployment can behave differently.
