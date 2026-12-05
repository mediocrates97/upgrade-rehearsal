# Scenario template

Copy this folder to the application's name without a leading underscore.
Replace the placeholders with your scenario details. The BusyBox fixture
only demonstrates the structure. See [Writing scenarios](../../../docs/guides/writing-scenarios.md)
for guidance and a complete API comparison example.

## Source of the compose files

For each Compose file, record the upstream URL, release tag, and full commit
SHA. List local changes and any copied companion files or notices.

## Versions and why

List the versions oldest first. Explain the supported starting range, major
version boundary, and any versions mentioned in the upgrade notes. Link the
support policy and upgrade notes that informed the selection.

## Seed data

Name the old-version API or CLI used to create the data. Record the core
features, exceptional values, and number of records covered. Explain how to
recreate the fixture.

## Assertions

Explain what users can still do after the upgrade and which check proves
each claim. Identify any fields you normalize during comparisons and why.

## Not covered

List the versions, deployments, data types, and behaviors outside this
scenario. Record any limits of the test environment or tools.
