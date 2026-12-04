# Upgrade paths

`rehearse plan -f rehearsal.yaml` shows the paths a rehearsal will run. Each
row starts at `FROM` and visits the versions in `HOPS` in order, ending at
`TO`. The ID comes from the source and target positions in `versions`; it is
stable for the same manifest and safe to use in a URL or directory name.

The examples below use the architecture's version list, with every older
version selected:

```yaml
versions: ["1.0.0", "1.1.0", "1.2.0", "2.0.0"]
paths:
  to: "2.0.0"
  from:
    all: true
```

Version labels are never parsed. Their order in `versions` determines the
upgrade order, so non-semantic tags work too. Use `paths.from.last` to select
only the most recent older versions, or `paths.from.versions` to name specific
sources. The planner always prints paths in version-list order.

## Direct

Use `strategy: direct` when users may upgrade straight to the target. This is
the default. With no required stops, each source takes one hop to `2.0.0`:

```text
ID        FROM   TO     HOPS
path-0-3  1.0.0  2.0.0  2.0.0
path-1-3  1.1.0  2.0.0  2.0.0
path-2-3  1.2.0  2.0.0  2.0.0
```

## Direct with a required stop

Use `requiredStops: ["1.2.0"]` when every path needs to pass through release
`1.2.0`, perhaps because that release contains a necessary migration. The
stop is inserted only when it lies between the source and target:

```text
ID        FROM   TO     HOPS
path-0-3  1.0.0  2.0.0  1.2.0 -> 2.0.0
path-1-3  1.1.0  2.0.0  1.2.0 -> 2.0.0
path-2-3  1.2.0  2.0.0  2.0.0
```

A stop equal to the source or target adds no duplicate hop. List multiple
stops in version order; a stop newer than the target is invalid.

## Stepwise

Use `strategy: stepwise` when upgrades must visit every release in order.
Every intermediate version becomes a hop:

```text
ID        FROM   TO     HOPS
path-0-3  1.0.0  2.0.0  1.1.0 -> 1.2.0 -> 2.0.0
path-1-3  1.1.0  2.0.0  1.2.0 -> 2.0.0
path-2-3  1.2.0  2.0.0  2.0.0
```

`requiredStops` need no special handling with stepwise because every
intermediate version is already visited.

## Discover required stops

Start with `direct` and inspect the [planned paths](../manifest.md#upgrade-paths).
Run the rehearsal when execution is available. If a direct upgrade fails
because an intermediate release must run a migration, add that release to
`requiredStops` and plan and run again. Keep the stop only when the new path
passes and it represents a real upgrade requirement. Use `stepwise` when the
product requires every release, rather than adding every version as a stop.

Use `rehearse plan -o json` for scripts that need the same IDs and hop lists.
