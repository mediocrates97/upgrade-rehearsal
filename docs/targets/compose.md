# Docker Compose target

For an application deployed with Docker Compose, each upgrade path runs in its own Compose project and keeps its data from one hop to the next. You need an
[`rehearse` installed](../install.md), Docker with Compose and a running
daemon, a Compose file, and images for the versions you want to test.

## Describe a small application

Suppose a notes service stores its records in `/data`, serves HTTP on port
8080, and has image tags matching its release labels. Adapt the image, port,
volume, and endpoints below to your application. Save this as `compose.yaml`:

```yaml
services:
  notes:
    image: registry.example.org/notes:${APP_VERSION}
    ports:
      - "127.0.0.1:18080:8080"
    volumes:
      - notes-data:/data
volumes:
  notes-data: {}
```

The named volume keeps the records when Compose replaces the container.
Save this manifest beside the Compose file as `rehearsal.yaml`:

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: notes-upgrade
versions: ["1.9.0", "2.0.0"]
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
health:
  checks:
    - name: notes API is ready
      http:
        url: http://127.0.0.1:18080/healthz
        status: 200
seed:
  - name: create an old note
    http:
      url: http://127.0.0.1:18080/api/notes
      method: POST
      headers: {Content-Type: application/json}
      body: '{"title":"first"}'
      status: 201
assertions:
  - name: old note remains
    http:
      url: http://127.0.0.1:18080/api/notes/first
      status: 200
      bodyContains: first
```

`versionEnv` supplies `APP_VERSION` to Compose at each version. The Compose
file resolves from the manifest's directory. `rehearse` reuses local images
and pulls missing tags. A missing image or failed pull is an environment
error; it does not prove an application upgrade failed.

## Plan and run

After replacing the illustrative image and API calls with your application's
own, run:

```sh
rehearse doctor -f rehearsal.yaml
rehearse validate -f rehearsal.yaml
rehearse plan -f rehearsal.yaml
rehearse run -f rehearsal.yaml --out rehearsal-out --format json,html
```

The plan shows the source and target before any deployment. Each path gets a
unique Compose project. The runner pulls the selected image, starts services,
checks health, seeds data, upgrades, and checks the result. It runs paths one
after another, so a fixed local host port can work. On completion or failure,
it removes the project's containers, networks, and volumes. Read
`rehearsal-out/report.html` and any failure bundle for the outcome.

Use [per-version Compose files](../guides/changing-compose-files.md) when
service definitions change. See the [manifest reference](../manifest.md) for
steps, timeouts, and variants.

[Clone mode](../guides/clone-compose.md) uses copies of a running Compose
project's named volumes as the starting data for an upgrade path.

## Limits

The example image and API are placeholders for your application. Bind-mounted
host data needs separate care because Compose cannot remove it as a named
volume. `--keep-on-failure` leaves a failed project for inspection; remove it
when you finish.
