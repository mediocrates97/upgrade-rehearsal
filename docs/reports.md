# Reports

A run reports which upgrade paths passed, which did not, and the step where each one stopped.
`rehearse run` writes `result.json` and `report.html` to `./rehearsal-out`
by default. To write all four formats, run:

```sh
rehearse run -f rehearsal.yaml --out rehearsal-out --format json,junit,html,markdown
```

| File | Contents |
|---|---|
| `result.json` | Versioned path results |
| `junit.xml` | CI test cases by path |
| `report.html` | Path matrix and phase details |
| `supported-paths.md` | Upgrade path table |

`result.json` is always written, even when `json` is absent from `--format`.
JUnit distinguishes failed, errored, and skipped paths. Open the self-contained
HTML report from disk. You can paste the Markdown table into upgrade instructions.

## Regenerate a report

`--format` accepts a comma-separated list drawn from `json`, `junit`, `html`
and `markdown`. The default is `json,html`. Each run preserves `result.json`
so the other formats can be regenerated without Docker:

```sh
rehearse report --from rehearsal-out/result.json --format junit -o junit.xml
rehearse report --from rehearsal-out/result.json --format html -o report.html
rehearse report --from rehearsal-out/result.json --format markdown -o supported-paths.md
```

Without `-o`, `rehearse report` writes the rendered format to standard output.
JSON durations are nanoseconds. A step's `attempts` field counts how many
times the action started. Report dates use UTC.

## Downtime

The Markdown upgrade-path table includes downtime for each measured hop.
The HTML path timeline shows it beside the health phase. It is measured on
the run's data set and machine, from completion of the old Compose stop to
the new health gate passing. `n/a` means the interval was unavailable, such
as a failed health gate or a Helm upgrade without an explicit stop event.

## Which images ran

A tag can be moved to a different image, so a report also records the images observed on each path. In `result.json`, install and upgrade phases list observed containers under `images` when that evidence is available.

| Recorded | Meaning |
|---|---|
| `service` | The Compose service or Helm pod the container belongs to |
| `container` | The name of the container |
| `name` and `tag` | The requested image name and, when available, its tag |
| `imageID` | The identifier the container runtime reports for the image it ran |
| `digest` | The registry digest of that image, when the runtime can identify one |

A local build without a registry digest still records `imageID` and the other available fields. If image inspection reports an error, the phase keeps its result and records the reason in `imageError`. The HTML report shows the same details for each path.

## Limits

`rehearse report` accepts `reportVersion: 1`. It rejects other versions.
A passing path applies to the scenario's versions, data, and environment.
It does not guarantee other upgrades will pass. Downtime may be `n/a` when
the interval cannot be measured.
