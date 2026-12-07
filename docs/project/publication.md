# Publishing rehearsal reports

The [public matrices](https://mediocrates97.github.io/upgrade-rehearsal/) use the latest completed scheduled runs on `main`. Until each schedule has run, the page identifies its source as a manual run. The workflow refreshes after a source run completes and can also be dispatched manually.

The wide-range matrix uses its latest completed scheduled or manual run. Other matrices prefer scheduled runs when available; manual runs are labelled in the table. Known-answer results use a paired run.

The publisher links each report to the scenario at the run's commit. It regenerates the tool's HTML without command output, diagnostic text or failure bundles. A run with missing image evidence or an unclassified non-passing path stops publication. Check that run's artifacts and record the evidence before adding a classification. The two known-answer rejections require the corresponding application's startup guard in the source bundle.

A pass covers that scenario only. Upgrade Rehearsal is not affiliated with the projects rehearsed.

The [historical replay evidence](../findings/reproduced-failures.md) adds affected and corrected runs for authentik, Gitea and Miniflux. The replay workflow accepts an expected nonzero exit only when the reviewed failure phase, hop, exit code and migration signature match. Each source report records one path execution and the GitHub workflow attempt number. The complete artifacts remain linked from the source run.

The first direct application run used image tags checked in their official registries before local execution. Its manually dispatched Actions run published separate JSON, JUnit, HTML and Markdown artifacts for each application.

The [weekly application workflow](../../.github/workflows/real-world.yml) repeats the fixed versions in the smaller direct scenarios. Registry rate limits or missing images are environment errors that require separate report review. Seven preliminary wide-range paths did not pass because of scenario mistakes. Their corrections are recorded in the relevant scenario README files; all final paths passed.

The Nextcloud and authentik documented-rule variants ran through a manually dispatched known-answer workflow. The weekly real-world workflow also runs the documented authentik route as a heavy scenario.

Each replay's affected and corrected variant has one recorded final local execution; preparatory fixture and image-pull attempts are documented in the scenario notes. The scheduled workflow runs both variants monthly on the second day at 06:13 UTC and accepts manual dispatch. It retains full `result.json` reports and failure bundles. Source runs record dates, while the site shows exact migration signatures and resolved image digests. The site removes command output and diagnostics from rendered reports. Publication stops if a required result, matching log signature or image digest is missing.
