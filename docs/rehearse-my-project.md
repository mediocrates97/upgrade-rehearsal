# Request an upgrade rehearsal

If you maintain or use a self-hosted application, you can ask for its upgrades to be rehearsed in public. A request needs links to the application's public release images or charts, its deployment instructions, and a way to create synthetic data. See the
[public path matrices](https://mediocrates97.github.io/upgrade-rehearsal/)
for the kind of report a scenario produces.

## Describe the application and paths

Name the application and link its repository and upgrade instructions. List
the source and target versions you care about, plus any documented required
stops. Link the Compose files or chart versions for those releases. Mention
changes in services, environment values, or persistent storage.

For example, a notes service request might ask whether notes created on
`1.9` remain readable after a direct upgrade to `2.0`, using its published
Compose files and image tags. Add a link to the API or CLI that creates a
note, and describe the response or command that proves it survived.

## Describe the data and checks

List the objects and behaviors that matter to users. Include a safe way to
create synthetic records, and explain how to tell when background migrations
finish. State the expected outcome for each path. The
[scenario guide](guides/writing-scenarios.md) shows variants, staged seeding,
history, and unreleased candidates if your case needs them.

## Send the request

Open a discussion in
[Rehearsal requests](https://github.com/mediocrates97/upgrade-rehearsal/discussions/categories/rehearsal-requests)
with those links and checks. Use public images and synthetic data. Keep
credentials and customer records out of the discussion.

## Limits

The project is independent of the applications it rehearses. A report
describes only the versions, data, and checks in its scenario.
