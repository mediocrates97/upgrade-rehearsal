# Compare data before and after an upgrade

This example records an application's data before an upgrade and compares it afterwards, leaving out fields that are expected to change.

This example assumes an application with `/healthz`,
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

