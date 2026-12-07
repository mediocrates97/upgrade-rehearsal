# Miniflux wide-range rehearsal

This fixture covers 18 months of Miniflux 2.x releases, from 2.2.9 on 26 May 2025 to 2.3.6 on 29 November 2026. The recent release history has fixes on the current 2.3 line, through 2.3.6. We found no separate public maintenance calendar for older release lines. [Release history](https://miniflux.app/releases.html)

## Major-version limit

The archived PHP 1.2.4 image on Docker Hub has digest `sha256:c395f7f7c2d76803fa21144b2bde24c1a3579694abe8fb3f40abede3c86f4c39`. Docker Desktop 29.10.1 rejected the pull because that image uses Docker manifest schema 1. The other documented registries did not have either spelling of the 1.2.4 tag, and 3.0.0 has not been released. The supported v1-to-v2 procedure is a separate data import between different applications and databases. It migrates only bookmarked entries. The Compose image-swap scenario therefore stays in 2.x. [Legacy source](https://github.com/miniflux/v1/tree/v1.2.4) · [Miniflux registry guide](https://miniflux.app/docs/docker.html) · [Major migration guide](https://miniflux.app/docs/migration.html)

## Source of the Compose files

Each image tag resolved in `docker.io/miniflux/miniflux`. These are the tagged upstream `contrib/docker-compose/basic.yml` files used as the deployment reference:

| Release | Tagged source |
| --- | --- |
| 2.2.9 | [325c505](https://github.com/miniflux/v2/blob/325c505b880241d892660841795e1230171136fa/contrib/docker-compose/basic.yml) |
| 2.2.16 | [6439d35](https://github.com/miniflux/v2/blob/6439d352d29fb1b6a9543c2309a0cc25f57ac68d/contrib/docker-compose/basic.yml) |
| 2.2.18 | [c166f80](https://github.com/miniflux/v2/blob/c166f80b58a83c6e6e8b823fc9005ff9d9b64d51/contrib/docker-compose/basic.yml) |
| 2.2.19 | [26d9195](https://github.com/miniflux/v2/blob/26d9195d210410e9d3523316952f9a13ee5f4b1a/contrib/docker-compose/basic.yml) |
| 2.3.0 | [20545d2](https://github.com/miniflux/v2/blob/20545d28e987e858d4c1470c4839780c0ac93798/contrib/docker-compose/basic.yml) |
| 2.3.2 | [51f2e0d](https://github.com/miniflux/v2/blob/51f2e0d8199ea8fa305081f6e175bba64b0ef94b/contrib/docker-compose/basic.yml) |
| 2.3.3 | [c4d54f8](https://github.com/miniflux/v2/blob/c4d54f87a81b30aa173fddf05d7ff83ae7da5796/contrib/docker-compose/basic.yml) |
| 2.3.4 | [238c561](https://github.com/miniflux/v2/blob/238c5614e584ebc87894e7d9f10bc91373a0b2c2/contrib/docker-compose/basic.yml) |
| 2.3.6 | [a5ff7e7](https://github.com/miniflux/v2/blob/a5ff7e7430ac37b1586fc1497ce640cf74ac258c/contrib/docker-compose/basic.yml) |

The upstream examples advance the PostgreSQL image and change its volume mount for PostgreSQL 18. These adaptations hold PostgreSQL 17 and the same named volume throughout, so any data migration is performed by Miniflux. The newer Compose file starts at 2.2.18, which requires `FETCHER_ALLOW_PRIVATE_NETWORKS=1` for the local fixture server. 2.2.9 introduces API-key endpoints, 2.2.16 changes the upstream Compose format, and 2.3.6 migrates existing plaintext API keys to digests. No external feeds or proxies are used. [Local-feed change](https://miniflux.app/releases/2.2.18.html) · [API-key migration](https://miniflux.app/releases/2.3.6.html)

## Data and checks

Each start creates a second user, two categories, two subscriptions to static local RSS documents, twelve entries with Unicode and empty content, two read states, two stars and one API key. The upgraded service must refresh both local feeds, accept the original key and return the same account, category, feed and entry data. The fixture checks PostgreSQL row counts at both ends and uses Miniflux's built-in health check at the target. Token values stay outside the output directory.

```bash
source scripts/known-answer-env.sh
bin/rehearse run -f examples/real-world/miniflux/wide-range/direct.yaml --out rehearsal-out/miniflux/direct
bin/rehearse run -f examples/real-world/miniflux/wide-range/stepwise.yaml --out rehearsal-out/miniflux/stepwise
```

The fixture leaves OPML import, legacy PHP data import, WebAuthn, third-party integrations, production-scale subscriptions and PostgreSQL major upgrades outside the comparison.

## Notes

A preliminary direct probe from 2.2.9 stopped in `beforeUpgrade` because `GET categories/3` returned 404. That release exposes category details through the list. Selecting the original ID from that list let the same path pass. This was a scenario issue. [Correction and verification](https://github.com/mediocrates97/upgrade-rehearsal/pull/198)
