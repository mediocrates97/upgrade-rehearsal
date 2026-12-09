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

The Markdown upgrade-path table includes downtime for each measured hop.
The HTML path timeline shows it beside the health phase. It is measured on
the run's data set and machine, from completion of the old Compose stop to
the new health gate passing. `n/a` means the interval was unavailable, such
as a failed health gate or a Helm upgrade without an explicit stop event.

Install and upgrade phases include `images` when the target observes running
or previously started containers. Entries record the Compose service or Helm
pod, the container, the image name and tag, its runtime `imageID`, and the
manifest `digest` when the runtime identifies one. On Docker, a unique
repository digest is used if the container has no manifest descriptor.
A local build or ambiguous reference may have only a runtime ID. The
HTML path details show the same evidence. If inspection fails, the phase
keeps its outcome and records `imageError` so readers can see the gap.

## Limits

`rehearse report` accepts `reportVersion: 1`. It rejects other versions.
A passing path applies to the scenario's versions, data, and environment.
It does not guarantee other upgrades will pass. Downtime may be `n/a` when
the interval cannot be measured.
