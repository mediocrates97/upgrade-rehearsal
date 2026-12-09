# Change Compose files across releases

Some releases ship a different Compose file, not only a new image. This guide shows how to use each release's own file while the application's data carries over from one release to the next. You need [`rehearse` installed](../install.md),
Docker with Compose, and the files and images for both application releases.
Keep the manifest and copied Compose files together in one scenario directory.

## Copy each release's definition

Use the Compose files shipped with your application. Copy any local files
they reference and record the source tags in your scenario notes. This
example uses a notes service that renamed `STORE_MODE` to `STORAGE_MODE`.
Save the older definition as `compose.old.yaml`:

```yaml
services:
  notes:
    image: registry.example.org/notes:${APP_VERSION}
    environment:
      STORE_MODE: ${STORE_MODE}
    ports: ["127.0.0.1:18080:8080"]
    volumes: [notes-data:/data]
volumes:
  notes-data: {}
```

Save the newer definition as `compose.new.yaml`:

```yaml
services:
  notes:
    image: registry.example.org/notes:${APP_VERSION}
    environment:
      STORAGE_MODE: ${STORAGE_MODE}
    ports: ["127.0.0.1:18080:8080"]
    volumes: [notes-data:/data]
volumes:
  notes-data: {}
```

Both files use `notes-data` and mount it at `/data`. Keep the service name
stable when possible. The same Compose project name applies across hops, so
both versions address the same project-scoped named volume.

## Select the file by version

Save this as `rehearsal.yaml` in the same directory. Replace the illustrative
image and endpoints with your application's own:

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: notes-file-change
versions:
  - "1.9.0"
  - name: "2.0.0"
    compose:
      file: compose.new.yaml
    env:
      STORAGE_MODE: local
target:
  type: compose
  compose:
    file: compose.old.yaml
    versionEnv: APP_VERSION
    env:
      STORE_MODE: local
health:
  checks:
    - name: notes API is ready
      http:
        url: http://127.0.0.1:18080/healthz
        status: 200
hooks:
  afterUpgrade:
    - name: background migration completed
      http:
        url: http://127.0.0.1:18080/migrations/status
        status: 200
        bodyContains: complete
      retry: {timeout: 5m, interval: 10s}
```

The first version uses `compose.old.yaml` and `STORE_MODE`. The second uses
`compose.new.yaml` and adds `STORAGE_MODE`. `rehearse` sets `APP_VERSION` from
the version name, so leave it out of both environment maps. Version values
override matching target values. The `afterUpgrade` hook waits for background
work after the new version's health check and before another hop.

## Check the change

Validate the manifest and inspect its path before running:

```sh
rehearse validate -f rehearsal.yaml
rehearse plan -f rehearsal.yaml
rehearse run -f rehearsal.yaml --out rehearsal-out
```

Open `rehearsal-out/report.html` and expand **Image evidence** to compare the
installed and upgraded containers. The [reports reference](../reports.md)
explains image identities, while the [manifest reference](../manifest.md#versions)
lists the per-version fields.

## Limits

A named volume only preserves data when both definitions resolve to the same
project volume and the new service mounts it where the application expects
it. Copy referenced bind-mount files into the scenario directory and adjust
the paths there. A background-work check must be safe to retry and available
on the release where it runs.
