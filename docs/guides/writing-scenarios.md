# Write an upgrade scenario

A scenario describes which releases to upgrade, how to give the starting
application realistic data, and what users should still be able to do after
the upgrade. Start with the behavior you know matters to your users.
Copy the [scenario template](../../examples/real-world/_template/README.md)
if you want a working starting point and a README outline.

## Choose versions from the support policy and upgrade notes

Cross at least one major-version boundary. Include the oldest release that
still receives fixes and every version called out in the project's upgrade
notes for the range you cover. List releases oldest first, using the exact
version labels your deployment uses. Check that the image tags exist before
adding them. Record the support policy and upgrade-note links in the scenario
README, along with why each version is in the list.

Run a direct path first where it is safe to do so in the disposable test
environment. Then compare the result with the documented stops or a stepwise
path. Keep the tested paths and the project's support policy distinct in your
findings.

## Start from the release Compose files

Use the Compose files from the application's repository at the corresponding
release tags. Keep a per-version file wherever the deployment changed. For
each file, record its source URL, tag, and full commit SHA. Include any
companion files it needs. Describe your local changes, such as using test
ports or making volume names project scoped. Follow the [Compose file guide](changing-compose-files.md)
for preserving volume identity and choosing per-version environment values.

## Seed old data through the application

Create data through the application's own API or CLI at the oldest version
under test. This gives objects the old shape and runs the old version's
validation, defaults, and side effects. The same seed should also work at
other selected starting versions. Cover every core feature in your scenario.
Include long strings, non-Latin text, empty and null fields where valid,
archived and deleted items, and small attachments. Check that those cases
are readable or stay deleted after the upgrade, as appropriate.

Use deterministic synthetic records and enough rows for migrations to take
measurable time. Record the count and how you chose it. Add only as much data
as you need to reproduce relevant behavior. For a manually produced fixture,
document the steps needed to recreate it. Keep credentials and customer data
out of the repository and report artifacts.

## Compare API results before and after

This complete example assumes an application with `/healthz`,
`GET /api/items` returning a list, `POST /api/items` accepting a slug and
title, and `/api/migrations` reporting a JSON `state`. Each item contains a
stable slug and an `updated_at` field that may legitimately change. Supply
the application's Compose files for the two releases and publish the API
on `127.0.0.1:18080` in both files. Keep the manifest and `snapshot.py` in
the same directory. The three `exec` steps run on the host because they omit
`service`.

```yaml
apiVersion: rehearsal/v1alpha1
kind: Rehearsal
metadata:
  name: item-upgrade
versions:
  - "1.9.0"
  - name: "2.0.0"
    compose:
      file: compose.v2.yaml
target:
  type: compose
  compose:
    file: compose.v1.yaml
    versionEnv: APP_VERSION
health:
  checks:
    - name: API is ready
      http:
        url: http://127.0.0.1:18080/healthz
        status: 200
seed:
  - name: create old items and reset snapshot
    exec:
      command: ["python3", "snapshot.py", "seed"]
hooks:
  beforeUpgrade:
    - name: save baseline before the first hop
      exec:
        command: ["python3", "snapshot.py", "save"]
  afterUpgrade:
    - name: wait for the background migration
      retry: {timeout: 5m, interval: 10s}
      http:
        url: http://127.0.0.1:18080/api/migrations
        status: 200
        bodyMatches: '"state"\s*:\s*"complete"'
assertions:
  - name: compare upgraded items with the baseline
    exec:
      command: ["python3", "snapshot.py", "compare"]
```

Save this as `snapshot.py`. Adapt the paths and fields to your API, including
pagination when needed:

```python
import json
import os
import sys
from pathlib import Path
from urllib.request import Request, urlopen

API = os.environ.get("SCENARIO_API", "http://127.0.0.1:18080")
BASELINE = Path(".rehearse-items.json")


def items(payload=None):
    data = None if payload is None else json.dumps(payload).encode("utf-8")
    request = Request(f"{API}/api/items", data=data,
                      headers={"Content-Type": "application/json"})
    with urlopen(request, timeout=5) as response:
        if payload is None:
            return json.load(response)


def normalised_items():
    rows = items()
    for row in rows:
        row.pop("updated_at", None)
    return sorted(rows, key=lambda row: row["slug"])


mode = sys.argv[1]
if mode == "seed":
    BASELINE.unlink(missing_ok=True)
    items({"slug": "first", "title": "東京"})
    items({"slug": "blank-title", "title": ""})
elif mode == "save":
    if not BASELINE.exists():
        BASELINE.write_text(json.dumps(normalised_items(), sort_keys=True), encoding="utf-8")
elif mode == "compare":
    if json.loads(BASELINE.read_text(encoding="utf-8")) != normalised_items():
        sys.exit("item data differs from the pre-upgrade baseline")
else:
    sys.exit("use seed, save, or compare")
```

The seed resets the baseline for each path. The hook runs before every hop
and saves only when the baseline is absent, so a later hop cannot overwrite
the original. Ignore `.rehearse-items.json` in version control and give each
concurrent rehearsal its own working directory. Remove only fields whose
changes you expect and can explain. An unexpected missing item or changed
stable ID should still fail.

## Wait for background migrations

Use a retrying step to check migration completion as shown above. Make the
step safe to repeat, choose a timeout based on observed migration time, and
choose an interval that keeps load modest. A serving API can still report an
incomplete migration. Check the migration state explicitly before advancing
to the next hop. If a particular release has no such endpoint, use a CLI or
SQL check that can distinguish completion from starting. See the
[retry fields](../manifest.md#health-steps-and-hooks).

## Classify a non-passing path using evidence

Begin with `result.json` and the failure bundle. Read the phase, step, and
container output. Record the source and destination versions, the observed
images, and the seed data used.

| Classification | Evidence needed |
|---|---|
| Documented requirement rediscovered | Link to upgrade instructions that cover the exact versions and preconditions. Reproduce the failure on the direct path and show that adding the documented stop or required action passes with the same data. |
| Suspected application defect | Reproduce from a clean environment using the upstream release files and supported commands. Check the seed and assertions independently and repeat the failing operation without `rehearse`. Record actual and expected behavior, logs, and which notes you checked. |
| Limitation of this tool | Show that the equivalent manual upgrade succeeds with the same inputs, or isolate which target, command, or reporting behavior prevents a valid result. Record a minimal reproduction and file it in this repository. |
| Problem with our scenario | Identify the wrong file, credential, seed record, assertion, or other test assumption. Explain how you isolated the mistake and what changed after correction. |

If a runner or registry is unavailable, record that operational error and
its evidence. Leave the application outcome unclassified until you can
exercise the upgrade. State the limits of any published result, including
the environment and data actually covered.

## Work respectfully with upstream projects

Pull only the images you need and reuse local images when possible. Respect
each project's licenses and trademarks. Attribute copied configuration and
keep any required notices. Write down suspected upstream defects in this
repository for a maintainer to review. This repository's automation must
never file issues, pull requests, discussions, or comments on other projects.

## Add a scenario to the scheduled workflow

Put the manifest in `examples/real-world/<name>/rehearsal.yaml`. Use a folder
name beginning with a lowercase letter or digit. The remaining characters
can also include dots, hyphens, and underscores. The workflow discovers
these directories automatically and skips names beginning with `_`.

Ordinary scenarios run on the weekly schedule and when manually dispatched.
If a scenario needs more than the regular 40-minute job budget, add a
`scenario.json` file beside the manifest:

```json
{"heavy": true}
```

Heavy scenarios run only on the weekly schedule and get a 90-minute budget
on the same standard runner. Each job uploads a separate report artifact,
including when the rehearsal fails and reports are available.
