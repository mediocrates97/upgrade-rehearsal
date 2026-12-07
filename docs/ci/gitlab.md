# GitLab CI

Run a rehearsal in GitLab CI with the [example job](../../examples/ci/gitlab-ci.yml).
**Not yet verified on GitLab.com.** The template
has been syntax checked locally and walked through against the CLI and
GitLab's documentation, but this repository has no GitLab pipeline. Please
open an issue with a pipeline link or a redacted job log if you try it, so
we can confirm or correct the template.

The example uses a [Docker-in-Docker service](https://docs.gitlab.com/ci/docker/docker_in_docker/)
and needs a runner that permits a privileged DinD service. It downloads the
latest public Linux release and its checksums file, verifies the
selected archive, runs `rehearse doctor`, then runs the manifest. Pin a
reviewed release tag if you need repeatable builds. No GitHub
credential is needed for a public release.

Copy the job into your `.gitlab-ci.yml`, and ensure your project supplies
`rehearsal.yaml` and the application images it names. The template assumes
the Docker client image has Alpine's `apk` and installs the Compose plugin.
Its `DOCKER_HOST` and `DOCKER_TLS_CERTDIR` settings select the DinD daemon.
The job exits with the CLI's status; GitLab uploads `rehearsal-out/` even on
failure and displays `rehearsal-out/junit.xml` in the pipeline's Tests view.
If a failure occurs before `rehearse run` writes JUnit, GitLab may warn that
the report is missing.

DinD uses a separate daemon filesystem. Compose bind mounts of repository
files may need a runner-specific shared mount arrangement; validate your
manifest on that runner. See [GitLab's DinD limitations](https://docs.gitlab.com/ci/docker/docker_in_docker/)
and [JUnit report syntax](https://docs.gitlab.com/ci/testing/unit_test_reports/).
