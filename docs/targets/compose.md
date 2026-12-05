# Docker Compose target

The Compose target runs each path as a separate project, preserving its named
volumes through upgrades and removing them after the path. Start with the
[demo manifest](../../examples/demo-app/rehearsal.yaml) and
[Compose file](../../examples/demo-app/compose.yaml).

Install Docker with Compose and start its daemon. Check it with
`bin/rehearse doctor`, or pass `-f rehearsal.yaml` for a Compose manifest.
Build the tool and demo images, then run:

```sh
make build
make demo-images
bin/rehearse plan -f examples/demo-app/rehearsal.yaml
bin/rehearse run -f examples/demo-app/rehearsal.yaml --out rehearsal-out/demo
```

A minimal target block is:

```yaml
target:
  type: compose
  compose:
    file: compose.yaml
    versionEnv: APP_VERSION
```

The Compose file is resolved against the manifest directory. The selected
version is passed in the named environment variable for `docker compose pull`
and `up -d --wait --remove-orphans`. An existing local image is reused. A missing image tag or
pull failure is an environment error. On upgrade, Compose recreates changed
containers and keeps named volumes shared by the old and new definitions.
Use [per-version Compose files and environment](../guides/changing-compose-files.md)
when releases need different service definitions. `exec` and `sql` steps run inside
a named Compose service; an HTTP step can use a host port published by the
Compose file.

Each path gets a random `rehearse-...` Compose project name. Teardown runs
`down --volumes --remove-orphans` with the files and environment used during
deployment, including after failures. Paths run one
after another, so a Compose file may use a fixed host port. Use
`--keep-on-failure` only when you intend to inspect and remove a failed
project yourself. The [quickstart](../quickstart.md) walks through the demo's
skipped-release failure and its required stop.

See the [manifest reference](../manifest.md) for steps and timeouts, and the
[Helm guide](helm.md) for rehearsing a chart in a disposable cluster.
