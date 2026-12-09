# Classify a non-passing result

A path that does not pass has one of four causes: a requirement the application documents, a defect in the application, a limitation of rehearse, or a mistake in the scenario. This guide shows how to tell them apart.
Start with `result.json` and the failure bundle. Read the phase, step, and
container output. Record the source and target versions, observed images,
variant, and seed data. Repeat a surprising result with the same inputs.

## Documented requirement rediscovered

Link to the application's upgrade instructions for the exact versions and
preconditions. Reproduce the failure on a direct path. Then show that the
documented stop or required action passes with the same data.

## Suspected application defect

Reproduce from a clean environment with the application's release files and
supported commands. Check the seed and assertions independently. Repeat the
failing operation outside `rehearse`. Record expected and actual behavior,
logs, and the upgrade notes you checked.

## Limitation of this tool

Show that an equivalent manual upgrade succeeds with the same inputs, or
isolate the target, command, or reporting behavior that prevents a valid
result. Record a small reproduction and file it in this repository.

## Problem with the scenario

Identify the incorrect file, credential, seed record, assertion, or other
assumption. Explain how you isolated it and what changed after correction.

## Limits

If a runner or registry is unavailable, record the operational error and its
evidence. Leave the application outcome unclassified until the upgrade runs.
Any published conclusion covers only the versions, data, and environment
that were tested.
