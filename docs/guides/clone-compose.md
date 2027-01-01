# Rehearse a running Compose project

Clone mode copies a running Docker Compose project's named volumes into a
separate rehearsal project. The upgrade and its checks run on that copy.
The original containers keep running.

## Prepare the rehearsal

Use the Docker context that hosts the source, with Linux containers and
support for [isolated bridge gateways](https://docs.docker.com/engine/network/port-publishing/#gateway-modes).
Find the source's project name with `docker compose ls`.

Write a separate Compose file for the rehearsal. Use the same logical volume
keys as the running project, and keep those mounts across the versions on
the path. For example, the logical key of `notes_data` is `data` when it
was created by project `notes` from a Compose volume declared as `data`.
Use project-scoped named volumes and ordinary bridge networks. Leave out
published ports, bind mounts, and connections to external networks. The
runner places the clone on internal bridge networks with isolated gateways.

In the rehearsal manifest, choose the deployed version as the path's source.
The manifest supplies the images and Compose configuration for source and
upgrade versions. Use in-service `exec` or SQL health checks and assertions,
and omit seed and history steps. The
[example manifest](../../test/e2e/testdata/clone/rehearsal.yaml) checks a copied
file across two BusyBox image tags using its
[Compose file](../../test/e2e/testdata/clone/compose.yaml).

## Run and read the result

```sh
rehearse plan -f clone-rehearsal.yaml
rehearse run -f clone-rehearsal.yaml --clone-from notes --path path-0-1 --out clone-results
```

Replace `notes` with the source project name and `path-0-1` with the
single path from the deployed version. You can omit `--path` if the plan
already contains one path.

The source volumes are mounted read-only by the copy helpers. The clone uses
separate volumes, containers, and networks. Rehearse writes
`clone-results/result.json` and `clone-results/report.html` and removes its
temporary resources after success or failure. A failed path also gets a
failure bundle. See [reports](../reports.md) for the result formats.

## Limits

Copying a volume while an application writes to it does not produce an
atomic snapshot. Arrange a consistent copy window for the workload. If it
requires a database-native backup, restore that backup into a separate
disposable instance before using it as the source.

Clone mode supports Docker Compose with Compose-owned named volumes on the
local driver without driver options. It skips one-off containers and tmpfs
data. Use in-service checks for the clone instead of host commands or HTTP
checks from the host. The clone is removed after the run, so
`--keep-on-failure` is unavailable. Keep the result files and failure
bundles private when they can contain data from the source.
