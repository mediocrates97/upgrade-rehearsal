# Publishing rehearsal reports

The [public matrices](https://mediocrates97.github.io/upgrade-rehearsal/) use the latest completed scheduled runs on `main`. Until each schedule has run, the page identifies its source as a manual run. The workflow refreshes after a source run completes and can also be dispatched manually.

The publisher links each report to the scenario at the run's commit. It regenerates the tool's HTML without command output, diagnostic text or failure bundles. A run with missing image evidence or an unclassified non-passing path stops publication. Check that run's artifacts and record the evidence before adding a classification. The two known-answer rejections require the corresponding application's startup guard in the source bundle.

A pass covers that scenario only. Upgrade Rehearsal is not affiliated with the projects rehearsed.

The [historical replay evidence](../findings/replays.md) adds affected and corrected runs for authentik, Gitea and Miniflux. The replay workflow accepts an expected nonzero exit only when the reviewed failure phase, hop, exit code and migration signature match. Each report publishes one path execution and the GitHub workflow attempt number. The complete artifacts remain linked from the source run.
