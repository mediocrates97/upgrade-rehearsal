# Listmonk wide-range rehearsal

This scenario upgrades Listmonk from the v4 and v5 series through v6.2.0 with the same PostgreSQL data. It covers the last v4 tag and all stable v5 and v6 tags through v6.2.0. v7 was still marked beta, and we found no separate public lifecycle calendar for the open-source releases. The upgrade guide calls for the application migration and recommends starting the tagged Compose deployment with its configured migration command. [Release notes](https://github.com/knadh/listmonk/releases) · [Upgrade instructions](https://listmonk.app/docs/upgrade/)

## Source of the Compose files

Both variants use the official rootful application image and PostgreSQL 17. The tagged v4 and v5 files use the `listmonk_db` hostname. The v6 files use `db`. The fixture keeps the `db` service and named volume across all versions, adds the old hostname as a network alias for v4 and v5, and stops publishing the PostgreSQL port. It adds Mailpit as a local SMTP sink. All nine app images resolved in the official Docker Hub repository. [Upstream license](https://github.com/knadh/listmonk/blob/ef0a75872463f10a4848af6c547d1c057405453a/LICENSE)

| Release | Tagged Compose source |
| --- | --- |
| v4.1.0 | [0a27de1](https://github.com/knadh/listmonk/blob/0a27de16c6e23b7d4b84d4d91fe59bea10877ad1/docker-compose.yml) |
| v5.0.0 | [3b8a8c2](https://github.com/knadh/listmonk/blob/3b8a8c23c586dd7b7851844aae91a370e21ecf35/docker-compose.yml) |
| v5.0.1 | [dc466fc](https://github.com/knadh/listmonk/blob/dc466fc76bde033d48af5fe89ffbd84bb7e194d3/docker-compose.yml) |
| v5.0.2 | [d27d2c3](https://github.com/knadh/listmonk/blob/d27d2c32cf3af2d0b24e29ea5a686ba149b49b3e/docker-compose.yml) |
| v5.0.3 | [48643aa](https://github.com/knadh/listmonk/blob/48643aa93ef6d70afe550d8f526546a4931bf695/docker-compose.yml) |
| v5.1.0 | [30846f8](https://github.com/knadh/listmonk/blob/30846f84154659ad0b365a3d7c9fe2231dd0d3c2/docker-compose.yml) |
| v6.0.0 | [00f303c](https://github.com/knadh/listmonk/blob/00f303c25b925e2e2b33f515f53a704c8d1e1645/docker-compose.yml) |
| v6.1.0 | [1b5e8d3](https://github.com/knadh/listmonk/blob/1b5e8d38c778e869003486d3c38bc7a964661e91/docker-compose.yml) |
| v6.2.0 | [ef0a758](https://github.com/knadh/listmonk/blob/ef0a75872463f10a4848af6c547d1c057405453a/docker-compose.yml) |

## Data and checks

Through Listmonk's admin session and API, each path creates two lists, 24 subscribers with membership and attributes, two templates, and one campaign each in draft, scheduled and finished states. The seed exercises Unicode, an empty subscriber name, null attributes and a blocklisted subscriber. After the campaign finishes, the fixture checks Mailpit for one message per expected recipient across twelve reserved synthetic addresses. The scheduled campaign is set for a week after the run starts.

Start-up applies Listmonk's idempotent database upgrade command. Assertions compare the 31 API records, membership and delivery metadata, SQL row counts and the target CLI version. The public lists endpoint gates HTTP readiness. The CLI has no separate doctor command. [Command usage](https://listmonk.app/docs/upgrade/) · [Campaign API](https://listmonk.app/docs/apis/campaigns/)

```bash
source scripts/known-answer-env.sh
bin/rehearse run -f examples/real-world/listmonk/wide-range/direct.yaml --out rehearsal-out/listmonk/direct
bin/rehearse run -f examples/real-world/listmonk/wide-range/stepwise.yaml --out rehearsal-out/listmonk/stepwise
```

This fixture leaves external mail delivery, editing custom static subscription forms, SSO, custom user roles, production-scale campaigns, and PostgreSQL major upgrades outside the comparison.

## Notes

Two preliminary direct probes from v4.1.0 reached API writes while an asynchronous SMTP-settings reload was still running. One `POST /api/subscribers` ended with `Remote end closed connection without response`. The seed now waits for the local SMTP messenger before creating subscribers or campaigns. Preliminary v5.0.0 and v5.0.1 paths stopped at SMTP readiness because those versions logged `initialized email (SMTP) messenger: @mail` where the fixture expected the v4 verb `loaded`. Matching the messenger address fixed both paths, which passed on clean reruns. These were scenario issues. [Readiness correction and verification](https://github.com/mediocrates97/upgrade-rehearsal/pull/199)
