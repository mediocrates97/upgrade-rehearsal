# GitLab CI

Run an upgrade rehearsal in GitLab CI and collect its report after the job.
You need a [scenario manifest](../guides/writing-scenarios.md), published
application images, and a Linux runner that permits a privileged
[Docker-in-Docker service](https://docs.gitlab.com/ci/docker/docker_in_docker/).
The job below uses Docker Compose and downloads the latest public `rehearse`
release. It requires no GitHub credential.

## Add a job

Suppose your notes service keeps `rehearsal.yaml` and `compose.yaml` at the
repository root. Save this job in `.gitlab-ci.yml`:

```yaml
upgrade_rehearsal:
  image: docker:27.4.1-cli
  services:
    - name: docker:27.4.1-dind
      alias: docker
      variables:
        HEALTHCHECK_TCP_PORT: '2375'
  variables:
    DOCKER_HOST: tcp://docker:2375
    DOCKER_TLS_CERTDIR: ''
  before_script:
    - apk add --no-cache curl docker-cli-compose coreutils
    - docker info
    - docker compose version
  script:
    - |
      set -eu
      release_url=$(curl -fsSL -o /dev/null -w '%{url_effective}' \
        https://github.com/mediocrates97/upgrade-rehearsal/releases/latest)
      REHEARSE_VERSION=${release_url##*/}
      case "$(uname -m)" in
        x86_64) architecture=amd64 ;;
        aarch64) architecture=arm64 ;;
        *) echo 'unsupported runner architecture' >&2; exit 1 ;;
      esac
      archive="rehearse_${REHEARSE_VERSION#v}_linux_${architecture}.tar.gz"
      base="https://github.com/mediocrates97/upgrade-rehearsal/releases/download/$REHEARSE_VERSION"
      curl -fsSL "$base/$archive" -o "$archive"
      curl -fsSL "$base/checksums.txt" -o checksums.txt
      checksum=$(awk -v name="$archive" '$2 == name { print }' checksums.txt)
      test -n "$checksum"
      test "$(printf '%s\n' "$checksum" | wc -l)" -eq 1
      printf '%s\n' "$checksum" | sha256sum -c -
      tar -xzf "$archive" -C /usr/local/bin rehearse
      rehearse doctor
      rehearse run -f rehearsal.yaml --out rehearsal-out \
        --format json,html,junit
  artifacts:
    when: always
    paths:
      - rehearsal-out/
    reports:
      junit: rehearsal-out/junit.xml
```

The job exits with the rehearsal's status. See the
[exit codes](../cli.md#exit-codes) to interpret it. GitLab keeps
`rehearsal-out/` after a failed path and shows `junit.xml` in the pipeline's Tests view.
If installation fails before the CLI writes a report, GitLab may say that the
JUnit file is missing. Use a reviewed release tag in place of the latest
release lookup when repeatable downloads matter.

To test a notes image tagged with `$CI_COMMIT_SHA`, publish that image before
the job and add `--candidate "$CI_COMMIT_SHA"` to the `rehearse run` command.
The Compose image must read `APP_VERSION` or use a candidate Compose file or
environment override. See the [candidate flags](../cli.md#unreleased-candidates).

## Limits

This job has not been run on GitLab.com. Docker-in-Docker has a separate
daemon filesystem; Compose bind mounts may need a runner-specific shared
mount. Check the manifest on your runner before trusting an application
result. The [example job](../../examples/ci/gitlab-ci.yml) keeps the same download and
checksum procedure.
