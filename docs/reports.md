# Reports

`rehearse run` writes a versioned `result.json` in `./rehearsal-out` by default.
It also writes `report.html` by default. Run all four formats with:

```sh
rehearse run -f rehearsal.yaml --out rehearsal-out --format json,junit,html,markdown
```

| File | Use |
|---|---|
| `result.json` | Source of truth for later rendering and comparisons. It is always written, even when `json` is omitted from `--format`. |
| `junit.xml` | One CI test case per upgrade path, with failures, errors and skipped paths distinguished. |
| `report.html` | Self-contained, accessible path matrix and phase details for maintainers. Open it directly from disk. |
| `supported-paths.md` | Paste the required-stops table into upgrade documentation. |

`--format` accepts a comma-separated list drawn from `json`, `junit`, `html`
and `markdown`. The default is `json,html`. Each run preserves `result.json`
so the other formats can be regenerated without Docker:

```sh
rehearse report --from rehearsal-out/result.json --format junit -o junit.xml
rehearse report --from rehearsal-out/result.json --format html -o report.html
rehearse report --from rehearsal-out/result.json --format markdown -o supported-paths.md
```

Without `-o`, `rehearse report` writes the rendered format to standard output.
It accepts only `reportVersion: 1`; an unsupported version is rejected with a
clear error. JSON durations are nanoseconds. Step outcomes can include
`attempts`, the number of times the action started. Reports describe the scenario
tested; dates are shown in UTC, and a passing path is not a guarantee for
other environments or data.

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
