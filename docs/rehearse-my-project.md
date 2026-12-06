# Request an upgrade rehearsal

If you maintain or publish a self-hosted application, tell us which upgrade paths you want to exercise. A rehearsal report records the releases and image digests exercised, the seeded data and checks, and the outcome of each path. It links to the scenario so you can run the same checks yourself. If a path does not pass in the scenario, the report records the phase and how the result was classified. See the [existing public matrices](https://mediocrates97.github.io/upgrade-rehearsal/) for examples.

A pass covers that scenario only. Upgrade Rehearsal is an independent project and is not affiliated with the applications it rehearses.

## What to provide

- **Versions and upgrade rules.** Give the starting and target releases, public image tags, and links to any documented intermediate stops.
- **Compose files.** Link to the files at each relevant release tag. Call out changes in services, environment, persistence or startup requirements.
- **A way to create realistic data.** Share a documented API, CLI or synthetic fixture and say which objects and behaviours to compare after upgrading. Include steps for determining when background migrations finish.
- **Expected outcomes.** Say what must survive the upgrade and what a failed or incomplete path looks like. Link to any existing procedure for reproducing it.

The [scenario authoring guide](guides/writing-scenarios.md) has a complete example. Use public images and synthetic data in your request. Keep credentials and private customer data out of the discussion.

## How to ask

Open a discussion in [Rehearsal requests](https://github.com/mediocrates97/upgrade-rehearsal/discussions/categories/rehearsal-requests). Give the project name, link to its repository and tell us which versions and data matter to your users. Use the discussion to agree on the scope and evidence before a scenario is published.
