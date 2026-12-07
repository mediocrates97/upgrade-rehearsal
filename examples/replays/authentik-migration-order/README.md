# authentik migration history replay

On an upgrade to authentik 2026.8.2, a previously applied username-index migration could acquire a prerequisite the database had never seen. Django stopped at its migration consistency check. The 2026.8.3 backport reconciles the migration graph. [Historical report](https://github.com/goauthentik/authentik/issues/25996) · [Upstream fix](https://github.com/goauthentik/authentik/pull/26209)

Both variants start on 2026.5.6, create synthetic data using the application API, then upgrade to 2026.5.7. This lets the application itself record the username-index migration. The final hop takes the same path to 2026.8.2 or 2026.8.3. The fixture checks 15 users, three groups, three applications and the running version. The Compose file adapts the upstream server, worker and PostgreSQL layout. [2026.5.7 Compose source](https://github.com/goauthentik/authentik/blob/71d3c21110023b914232d75b6c9089f472e2f73c/lifecycle/container/compose.yml) · [2026.8.3 Compose source](https://github.com/goauthentik/authentik/blob/e5a0d2f7572cb776eee7a3e9355937ce38973761/lifecycle/container/compose.yml)

From the repository root, after `make build`:

```bash
source scripts/known-answer-env.sh
trap 'rm -f "$REHEARSAL_BASELINE_FILE"' EXIT
bin/rehearse run -f examples/replays/authentik-migration-order/affected.yaml --out rehearsal-out/authentik-affected
bin/rehearse run -f examples/replays/authentik-migration-order/fixed.yaml --out rehearsal-out/authentik-fixed
```

The affected final hop reproduced the published Django error about `0064_user_authentik_c_usernam_2f0e4b_idx` and its dependency `0063_actor`. This path did not pass in this scenario. The fixed path passed all API comparisons.

The [prediction](expected.json) names the original upgrade step and exception. The [observations](observed.json) record the date, version hops, states and image digests from the local run. The synthetic install starts just before the migration that creates the relevant index. It does not replay the reporter's entire older release history, production outposts, or large event tables.

A pass covers that scenario only. Upgrade Rehearsal is not affiliated with authentik.

## Notes

An initial affected run timed out downloading the 2026.5.7 image before it exercised the reported failure. The observed affected run used staged images and reached the migration consistency check.
