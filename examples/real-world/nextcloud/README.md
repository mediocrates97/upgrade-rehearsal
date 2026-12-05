# Nextcloud major-version rule

The [Nextcloud upgrade manual](https://docs.nextcloud.com/server/stable/admin_manual/maintenance/upgrade.html#approaching-upgrades) says, “You cannot skip major releases.” It also recommends the latest point release in each major line and several background-job passes after each major upgrade.

## Source of the Compose file

The service layout follows the [Nextcloud Docker PostgreSQL/Apache example at v2026.6.2](https://github.com/nextcloud/docker/blob/701b437d6796550d8efacd132dfcfd5b135ee914/.examples/docker-compose/insecure/postgres/apache/compose.yaml) ([upstream license](https://github.com/nextcloud/docker/blob/701b437d6796550d8efacd132dfcfd5b135ee914/LICENSE)). This scenario uses tagged PostgreSQL 16 and Redis 7, a loopback-only port, disposable installer credentials and explicit cron invocations in place of a continuous cron service. The upstream example file is identical at [v2026.5.1](https://github.com/nextcloud/docker/blob/3b012341ee36c61b2735e115404bfc3ebffb08fd/.examples/docker-compose/insecure/postgres/apache/compose.yaml), v2026.6.2 and the [current checked snapshot](https://github.com/nextcloud/docker/blob/18bc14cc9d4d8516fd8cd19034f9493ace636f13/.examples/docker-compose/insecure/postgres/apache/compose.yaml). The same deployment topology serves all three versions.

## Versions and why

The rehearsal starts on 32.0.15 and targets 34.0.6, using the Apache Docker Official Images. The documented route includes 33.0.11. `direct.yaml` deliberately skips major 33, while `rehearsal.yaml` includes it. See [expected.json](expected.json) for the prediction recorded before either run.

## Seed data and assertions

WebDAV creates a folder and uploads 27 synthetic files, covering Unicode content and filenames, an empty file and binary data. A hook saves a baseline of SHA-256 content hashes from WebDAV before the first upgrade. After the last hop, assertions read the files back over WebDAV, compare the hashes and check the running version. Run the two manifests serially because they share a loopback port:

```bash
source scripts/known-answer-env.sh
bin/rehearse run -f examples/real-world/nextcloud/direct.yaml --out rehearsal-out/nextcloud/direct
bin/rehearse run -f examples/real-world/nextcloud/rehearsal.yaml --out rehearsal-out/nextcloud/documented
```

## Not covered

Sharing, federation, external storage, encryption, third-party apps and production-scale migrations are outside this scenario.
