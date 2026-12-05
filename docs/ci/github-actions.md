# GitHub Actions

Run upgrade rehearsals on a runner with Docker Compose. The [composite action](action-reference.md)
downloads a checksummed release, runs the manifest, writes a Markdown path table
to the job summary, and uploads the result directory even when a path fails.
It supports Linux and macOS runners with Docker available. Use
`permissions: contents: read`; no write permission or long-lived secret is
needed.

## Minimal workflow

Save this as `.github/workflows/rehearsal.yml` in your application repository.
Replace the action SHA when adopting a newer release. The SHA below is the
commit that introduced the action; `version` pins the CLI binary separately.
Your manifest and application images must already be available to the job.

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
      - uses: mediocrates97/upgrade-rehearsal@6496c798b3bb0add0c04724c1606781d2171bb69
        with:
          version: v0.1.0
          manifest: rehearsal.yaml
```

The action's status is the `rehearse run` exit code. A failing path makes the
step fail. Open the job summary for the path table; open its `rehearsal-*`
artifact for `result.json`, JUnit XML, HTML and any failure bundles. Use the
JUnit file in another reporting step if your CI tooling needs it.

## Short pull request check and nightly full matrix

Use `rehearse plan -f rehearsal.yaml` to find stable path IDs. This example
uses the demo's `path-2-3` on pull requests. A scheduled run omits the filter
and exercises every path. Replace the example ID with a path from your own
manifest. The schedule runs on the repository's default branch.

```yaml
name: Upgrade rehearsal
on:
  pull_request:
  schedule:
    - cron: '17 2 * * *'
permissions:
  contents: read
jobs:
  rehearsal:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
      - uses: mediocrates97/upgrade-rehearsal@6496c798b3bb0add0c04724c1606781d2171bb69
        with:
          version: v0.1.0
          args: ${{ github.event_name == 'pull_request' && '--path path-2-3' || '' }}
```

Pin third-party actions to a full commit SHA after reviewing the tag it
represents. Update `version` and the action SHA together when adopting a new
release. The action needs the built-in token only to read its public release;
the workflow's `contents: read` permission is sufficient. For an expected
failure, use `continue-on-error: true` and inspect the action's `exit-code`,
`passed`, `failed` and `errored` outputs as the [dogfood job](../../.github/workflows/ci.yml)
does.
