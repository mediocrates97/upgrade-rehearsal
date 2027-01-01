# Gitea wide-range rehearsal

This scenario crosses from Gitea 1.x into the 28.x line. Gitea [dropped the historical leading 1 at 28.0.0](https://blog.gitea.com/release-of-28.0.0/). The release also changed outbound network policy, which matters to the webhook configuration. The [upgrade guide](https://docs.gitea.com/installation/upgrade-from-gitea/) describes backing up data and starting the newer image. It does not name an intermediate release for this SQLite deployment.

## Source and version selection

Gitea's tagged source trees provide the Docker image build, while the Compose examples live in versioned installation documentation. The base fixture follows the official rootful, named-volume SQLite layout. PostgreSQL and MariaDB variants add the corresponding database service and switch Gitea's database settings; each has its own named database volume. The scenario binds HTTP to loopback, omits host SSH, and adds a fixture service that accepts local webhook traffic. That service reads SQLite without writing it. The version-28 file adds strict egress policy for the fixture host and port. All files retain Gitea's `data` volume, and every path uses an isolated Compose project.

| Release | Tagged image source | Compose reference |
| --- | --- | --- |
| 1.26.4 | [95ba37d](https://github.com/go-gitea/gitea/blob/95ba37d9af58db7d9163f9e92e07b5eb4f792bbc/Dockerfile) | [1.26 Docker guide](https://docs.gitea.com/1.26/installation/install-with-docker/) |
| 1.27.0 | [b969123](https://github.com/go-gitea/gitea/blob/b969123b7fac51c88daab5cb64e5b2f4abd53288/Dockerfile) | [1.27 Docker guide](https://docs.gitea.com/1.27/installation/install-with-docker/) |
| 1.27.3 | [146cc3e](https://github.com/go-gitea/gitea/blob/146cc3eec57174711eac0e0a0c7b38670c6e3922/Dockerfile) | [1.27 Docker guide](https://docs.gitea.com/1.27/installation/install-with-docker/) |
| 28.0.0 | [15b8a58](https://github.com/go-gitea/gitea/blob/15b8a5805adf57c5189602008d38cccfd3c795e0/Dockerfile) | [Docker guide](https://docs.gitea.com/installation/install-with-docker/) |
| 28.1.0 | [4ebd5e3](https://github.com/go-gitea/gitea/blob/4ebd5e319b6a9e629bfd7a04292a6fe85b08dee9/Dockerfile) | [Docker guide](https://docs.gitea.com/installation/install-with-docker/) |
| 28.2.0 | [829b49c](https://github.com/go-gitea/gitea/blob/829b49c1ae96015e345f9d2a0eb1ea7acd5f31e1/Dockerfile) | [Docker guide](https://docs.gitea.com/installation/install-with-docker/) |
| 28.3.0 | [4f5a3e1](https://github.com/go-gitea/gitea/blob/4f5a3e13e5f3aca85d830e3a9024c893b0bbf1e1/Dockerfile) | [Docker guide](https://docs.gitea.com/installation/install-with-docker/) |
| 28.4.0 | [0b5dfde](https://github.com/go-gitea/gitea/blob/0b5dfdeeeaadf6350314246c5936b53cce38170c/Dockerfile) | [Docker guide](https://docs.gitea.com/installation/install-with-docker/) |

The earlier releases cover the final 1.26 patch and the first and last 1.27 releases. We include every tagged 28.x release through 28.4.0, the newest maintenance release at the time of the run. The release history shows those fixes landing on the 28 series. We found no public maintenance calendar for older open-source release lines. All eight tags resolved in the official `docker.gitea.com/gitea` registry. [Gitea releases](https://github.com/go-gitea/gitea/releases)

## Data and checks

Every path creates its maintainer, organisation, public and private repositories with HTTP-pushed commits, three labelled issues with comments, a pull request, a release with an attachment, a webhook, and an SSH public key at **1.26.4**. `paths.history` carries that data to later `from` versions before the rehearsed upgrade starts. The scenario snapshots the objects through the API, then checks their fields, commit history and the attachment hash at the target. It checks SQLite row counts or database repository counts at both ends and runs Gitea's default doctor checks. It covers webhook configuration and key registration. Webhook delivery and SSH login are outside the assertions.

Run the routes serially because they share a local port.

```bash
source scripts/known-answer-env.sh
bin/rehearse run -f examples/real-world/gitea/wide-range/direct.yaml --out rehearsal-out/gitea/direct
bin/rehearse run -f examples/real-world/gitea/wide-range/stepwise.yaml --out rehearsal-out/gitea/stepwise
```

Each strategy has 21 paths: seven start versions across SQLite, PostgreSQL and MariaDB. Repeat `--variant sqlite`, `--variant postgres` or `--variant mariadb` to run one backend. The data is synthetic and deliberately small. External database hosts, LFS, package registries, mirrors, Actions runners and large repository migrations are outside this fixture.

## Notes

The scheduled workflow pulls the MariaDB image before starting the matrix and retries a failed pull up to twice. Both strategies then use the locally available image and record the digest they ran.

Two preliminary direct paths from 1.26.4 and 1.27.3 stopped while seeding a pull request. Git receive-pack returned 200, but `POST /api/v1/repos/field-operations/field-guide/pulls` returned 404 from `mustAllowPulls` because the repository was still marked empty. This was a scenario issue before any upgrade. The seed now polls the read endpoint before creating the pull request; both clean reruns passed. [Correction and verification](https://github.com/mediocrates97/upgrade-rehearsal/pull/197) · [Tagged repository gate](https://github.com/go-gitea/gitea/blob/95ba37d9af58db7d9163f9e92e07b5eb4f792bbc/models/repo/repo.go)
