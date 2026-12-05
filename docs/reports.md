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
