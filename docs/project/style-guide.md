# Writing documentation

These rules apply to every page a user reads: the README, `docs/` outside `docs/project/` and `docs/adr/`, and the results site.

## Rules

1. **Open with the subject.** The first sentence says what the thing is or what the page covers, as a plain statement. Do not open with an instruction to the reader ("Find", "Use", "Learn"), and do not open two pages the same way.
2. **Assume a released binary.** Commands use `rehearse`, not `bin/rehearse`. Building from source belongs in the development guide.
3. **Write this project's release number only where a reader copies it.** The action examples name the latest release tag and are updated at each release. Everywhere else, use the snippet that resolves the latest release. A check in `make verify` enforces this.
4. **Describe the tool as it is today.** No "will", no "for now", no "when this is available", no account of how a feature came about.
5. **Keep project management out.** No segment, phase, milestone, task number, owner, or names of our CI jobs and test fixtures.
6. **No lab notes in prose.** No timestamps, run identifiers or "captured on". Show the output and say what it means.
7. **State limits once per page,** in one clearly titled place.
8. **Tables are for lookup.** A cell holds a few words. If a cell needs a sentence, the content is a section, not a table.
9. **One idea per sentence, in varied lengths.** Prefer the plain verb: "checks", not "performs verification of".
10. **Results about other projects stay precise and neutral.** Say what was run and what happened. Link the project's own report or documentation.

## Before and after

| Before | After |
|---|---|
| Find the commands and flags for an installed rehearse binary | This page lists every rehearse command and its flags |
| Build `rehearse` from source with Go 1.27.4 and run it with Docker and Compose available | Install `rehearse`, start Docker, then run: |
| This output was captured from the demo on 2026-12-05 | The plan lists three paths: |
| Run the rehearsal when execution is available | Run the rehearsal |
| Helm support is on `main`. Check the latest release notes to see whether a downloaded binary includes it | (delete) |
| It is intentionally separate from `ci-ok` because it is slower | (delete, or move to the development guide) |
| For each direct known-answer route, this path did not pass in this scenario | Skipping the major version failed, as the project's documentation says it will |
| Recorded final executions: 2 (one per variant) | (delete) |
| What the exercise taught us | What this shows |
