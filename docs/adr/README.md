# Architecture decision records

All accepted decisions are listed in number order. New decisions use
[the template](template.md), receive the next number, and update this index.

1. [Record architecture decisions as ADRs](0001-record-architecture-decisions.md)
2. [Ship Go as a single static binary](0002-ship-go-static-binary.md)
3. [Drive deployment tools through their CLIs](0003-use-deployment-clis.md)
4. [Use a strict, versioned YAML manifest](0004-use-strict-versioned-yaml.md)
5. [Isolate paths and run sequentially](0005-isolate-paths-sequentially.md)
6. [Make result.json the source of truth](0006-use-result-json.md)
7. [Run SQL through the database CLI](0007-use-database-cli.md)
8. [Make no unrequested network calls](0008-avoid-unrequested-network-calls.md)
9. [Use YAML organization Go YAML v4](0009-use-go-yaml-v4.md)
10. [Use jsonschema v6 in schema tests](0010-use-jsonschema-v6-in-tests.md)
11. [Always write result.json for a run](0011-always-write-result-json.md)
12. [Use pgx in the standalone demo module](0012-use-pgx-in-demo.md)
13. [Reuse local Compose images before pulling](0013-reuse-local-compose-images.md)
14. [Use a kubectl port-forward for each Helm HTTP step](0014-use-kubectl-port-forward-per-http-step.md)
15. [Scope per-version overrides to Compose deployment settings](0015-scope-per-version-overrides-to-compose.md)
16. [Append candidate versions at invocation time](0016-append-candidate-versions.md)
17. [Represent variants as Compose layers](0017-compose-variants.md)
18. [Seed at visited versions and separate history](0018-stage-seeds-and-history.md)
19. [Measure Compose downtime from stop to health](0019-compose-downtime.md)
20. [Rehearse with copies of Compose volumes](0020-clone-compose-volumes.md)
