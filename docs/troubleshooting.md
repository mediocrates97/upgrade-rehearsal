# Troubleshooting Docker Compose rehearsals

Run `bin/rehearse doctor` first. It checks the Docker CLI, Compose plugin and
daemon. For a failing path, open `rehearsal-out/result.json` and its bundle;
the default output directory is `./rehearsal-out`.

## Docker is not running

**Symptom:** `rehearse doctor` prints `FAIL daemon: unavailable; start Docker
Desktop or the Docker daemon and check access`, or a run exits **3** with a
Docker connection error.

**Cause:** The CLI is installed, but the daemon is stopped or the current
user cannot access it.

**Fix:** Start Docker Desktop (or your Docker daemon), wait until `docker
info` succeeds, then rerun `bin/rehearse doctor`. If the daemon is running,
check the active Docker context and socket permissions.

## A port is already in use

**Symptom:** Install fails at `docker compose up` with a bind or `port is
already allocated` message. The demo uses host port `127.0.0.1:18080`.

**Cause:** Another process or container already owns the published host
port. Each rehearsal path runs sequentially, so the clash is external to
that run.

**Fix:** Find the listener with `lsof -nP -iTCP:18080 -sTCP:LISTEN` or
`docker ps`, then stop your own conflicting service. Alternatively change
the host port in `compose.yaml` and the matching URLs under `health.checks`
and `assertions` in `rehearsal.yaml`. Run `rehearse validate` before retrying.

## An image tag cannot be found

**Symptom:** A path exits **3** at `install image pull` or `upgrade image
pull` and names the version or image tag; Docker may say `pull access
denied` or `manifest unknown`.

**Cause:** The tag is absent locally and Docker cannot pull it from its
registry. A misspelled tag, private registry access, or an unbuilt local
image can all cause this.

**Fix:** Check the image name and `${APP_VERSION}` substitution in the
Compose file. For the demo, run `make demo-images` and confirm the tag with
`docker image inspect demo-app:2.0.0`. For a registry image, make sure the
tag exists and Docker has access, then rerun. Compose reuses local images
before trying a pull.

## A health check times out

**Symptom:** The failure says `health check "api is up" timed out after
1m:` followed by the last HTTP or command error.

**Cause:** The service did not answer the configured check before
`health.timeout`. The URL may point to the wrong port, the service may be
unhealthy, or startup may be slower than the limit.

**Fix:** Read the path's `logs.txt` and `compose-ps.txt` bundle files. Check
the URL and the Compose port mapping, then fix the service startup or
health response. Increase `health.timeout` only when the service is healthy
but legitimately needs more time. The gate retries checks until the limit.

If the application connects to PostgreSQL over TCP, use a TCP health probe
such as `pg_isready -h 127.0.0.1`. A socket probe can pass against PostgreSQL's
temporary initialization server before the application can connect.

## Resources remain after a killed run

**Symptom:** `docker ps -a`, `docker network ls`, or `docker volume ls`
still shows a `rehearse-...` Compose project after the process was forcibly
killed.

**Cause:** A normal interrupt gives the runner time to tear down. `SIGKILL`,
a machine shutdown, or a crashed Docker daemon can prevent cleanup.

**Fix:** Identify the exact project name from its Compose label:

```sh
docker ps -a --filter label=com.docker.compose.project \
  --format '{{.Label "com.docker.compose.project"}}'
docker volume ls --filter label=com.docker.compose.project \
  --format '{{.Label "com.docker.compose.project"}}'
```

For a project belonging to the demo, replace `PROJECT` below with that
name. `down --volumes` removes its rehearsal database too:

```sh
APP_VERSION=2.0.0 docker compose -p PROJECT \
  -f examples/demo-app/compose.yaml \
  --project-directory examples/demo-app \
  down --volumes --remove-orphans
```

For another manifest, use its Compose file and directory, and set its
`versionEnv` variable. Repeat only for the rehearsal projects you intend
to remove. Check containers, networks and volumes again afterward.

## Read a failure bundle

**Symptom:** The summary says `failed` or `error`, but the short line does
not explain the cause.

**Cause:** The summary is deliberately compact. Detailed diagnostics are
stored under `<out>/<path-id>/`, and `result.json` records the `bundle`
location for each path.

**Fix:** Open `result.json` for the `failedPhase`, `failedHop`, `failedStep`
and message. In the matching bundle, read `timeline.tsv` for phase order,
`logs.txt` for application and database errors, `compose-ps.txt` for
container state, `step-*.txt` for check output, and
`resolved-manifest.yaml` for the effective file paths and defaults. For the
demo's direct failure, `logs.txt` shows PostgreSQL rejecting null
`email_normalized` values during the `2.0.0` migration. The bundle is
collected before teardown, so logs remain even though Docker resources are
removed. See [reports](reports.md) for the four report formats.
