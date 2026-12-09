# How a rehearsal works

A rehearsal installs an older release of your application, loads data into it, upgrades it the way a user would, and checks that the data survived. This page defines the terms the rest of the documentation uses. To see them applied to your own manifest, run rehearse plan -f rehearsal.yaml.

A **version** labels an application release or image. List versions oldest
first; their order matters more than the labels. A **path** begins at one
source version and ends at a target. The plan shows its ID and visited
versions. A **hop** is one upgrade within a path. A direct path may have one
hop; required stops or a stepwise strategy add more. See [path strategies](paths.md).

```mermaid
flowchart LR
  A[Plan: source → stops → target] --> B[Install source]
  B --> C[Seed old data]
  C --> D[Upgrade one hop]
  D --> E[Check health]
  E -->|More hops| D
  E -->|At target| F[Check data and behavior]
  F --> H[Remove test environment]
  H --> G[Path result and report]
```

The result names **phases** such as
`install`, `health`, `seed`, `upgrade`, `assertions`, and `teardown`. Hooks
appear as `beforeUpgrade` and `afterUpgrade`. A **step** is one check or
action inside a phase: an HTTP request, an `exec` command, or a SQL
statement. A failed step identifies where the path stopped.

The **target** is the deployment method. Compose creates a separate project
per path; Helm creates a namespace in the selected cluster. Both retain data
across hops and attempt teardown afterward. Paths run one after another.
A **variant** is a named Compose configuration, such as SQLite or PostgreSQL.
It runs the same source paths with different files or environment values.

For one path, `rehearse` installs the starting version, checks health, and
runs seed steps. It runs hooks around each hop and checks health again. At
the target, it runs assertions, tears down the environment, and writes
`result.json` and the requested reports. With history, it prepares data on
older releases before reaching the path's source. A seed can name its version.

## Reading the result

**Passed** means the path completed its configured phases and checks.
**Failed** means the application, upgrade, or assertion did not meet the
scenario's expectations. **Error** means the tool could not evaluate the
path, such as when an image or deployment prerequisite was unavailable.
`skipped` means the path was not run, for example after `--fail-fast`.
Inspect the [reports](../reports.md) and failure bundle for the phase, hop,
step, and logs behind a non-passing result.
Then use the [classification guide](../guides/classifying-results.md) to
decide what the evidence supports.

A pass applies to the versions, data, environment, and checks in that run.
It does not establish that every customer upgrade will pass.
