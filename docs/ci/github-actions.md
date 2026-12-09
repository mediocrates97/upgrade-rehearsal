# GitHub Actions

The Upgrade Rehearsal action runs your scenario on every pull request and shows the result in the job summary. You need a [scenario manifest](../guides/writing-scenarios.md) in
your application repository, published application images, and a runner with
Docker Compose, Python 3, and the GitHub CLI. The example uses hosted Ubuntu;
start Docker on a self-hosted runner before using the action.

## Add a workflow

Suppose your notes service has `rehearsal.yaml` and `compose.yaml` at the
repository root. Its Compose file uses `APP_VERSION` to select the image tag.
Save this as `.github/workflows/rehearsal.yml`:

```yaml
name: Upgrade rehearsal
on: [pull_request]
permissions:
  contents: read
jobs:
  rehearsal:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
      - uses: mediocrates97/upgrade-rehearsal@v0.6.2
        with:
          version: latest
          manifest: rehearsal.yaml
```

The [Marketplace listing](https://github.com/marketplace/actions/upgrade-rehearsal)
links to the composite action. It downloads the selected `rehearse` release,
checks its checksum, runs the manifest, writes a path table to the job summary,
and uploads `rehearsal-*` with `result.json`, HTML, JUnit XML, and failure
bundles when available. The step fails when `rehearse run` exits nonzero.
See the [exit codes](../cli.md#exit-codes) to interpret that status.
Give the job enough time to pull images, seed data, and run every path.

For a stable workflow, replace the release tag with a reviewed full action commit SHA
and set `version` to the matching release tag. The action source and binary
are selected separately. Keep `contents: read`; no long-lived GitHub secret
is needed for public releases.

## Rehearse an unreleased image

If your pull request publishes a notes image tagged with its commit SHA, add
the action's `candidate` input. The manifest's last listed release remains
on disk; the candidate is appended for this run:

```yaml
      - uses: mediocrates97/upgrade-rehearsal@v0.6.2
        with:
          version: latest
          manifest: rehearsal.yaml
          candidate: ${{ github.sha }}
```

The notes Compose file must resolve `APP_VERSION` to that image tag. If the
candidate uses another Compose file or environment value, pass
`--candidate-compose-file` or `--candidate-env` through `args`. Build and
publish the image before this job starts. See the
[action reference](action-reference.md) for every input and output.

## Run fewer paths on pull requests

Use `rehearse plan -f rehearsal.yaml` on your machine to find the path IDs.
Set `args: --path path-1-2` on a pull request job to select one path from
your plan. A scheduled job can omit `args` to run the full matrix. Replace
that ID with one from your own manifest; it depends on the version list.

## Limits

The action runs only on Linux and macOS. It needs Docker Compose for a
Compose target and access to the images named by the manifest. A failed image
pull or runner setup is an environment error, not proof of an upgrade defect.
