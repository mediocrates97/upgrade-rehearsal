# Copyright The Upgrade Rehearsal Authors
# SPDX-License-Identifier: Apache-2.0
"""Seed and compare synthetic identity data over authentik's local API."""

import json
import os
from pathlib import Path
import sys
from urllib.error import HTTPError
from urllib.request import HTTPRedirectHandler, Request, build_opener

BASE = "http://127.0.0.1:18171/api/v3/"
FIELDS = {
    "groups": ("name", "attributes"),
    "users": ("username", "name", "is_active", "email", "attributes", "groups"),
    "applications": ("slug", "name", "meta_description", "meta_launch_url"),
}


class RejectRedirects(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def api(path, payload=None):
    data = json.dumps(payload).encode() if payload is not None else None
    request = Request(BASE + path, data=data, headers={
        "Authorization": f"Bearer {os.environ['REHEARSAL_API_TOKEN']}",
        "Content-Type": "application/json",
    })
    try:
        with build_opener(RejectRedirects()).open(request, timeout=15) as reply:
            return json.load(reply)
    except HTTPError as error:
        # The synthetic payload and status identify schema failures without dumping headers.
        detail = error.read(512).decode(errors="replace") if error.code == 400 else ""
        sys.exit(f"{request.get_method()} {path}: HTTP {error.code} {detail}".rstrip())


def seed():
    refs = {kind: [] for kind in FIELDS}
    for name in ("工程", "Support", "Operations"):
        group = api("core/groups/", {"name": name, "attributes": {"region": "東京"}})
        refs["groups"].append(group["pk"])
    for index in range(1, 16):
        user = api("core/users/", {
            "username": f"rehearsal-{index:02}",
            "name": f"山田 {index} " + "A" * (60 if index == 7 else 0),
            "is_active": index % 3 != 0,
            "email": "" if index == 5 else f"user-{index}@rehearsal.example",
            "groups": [refs["groups"][index % 3]],
            "attributes": {"notes": None if index == 9 else "مرحبا"},
            "type": "internal",
        })
        refs["users"].append(user["pk"])
    for slug in ("directory", "handbook", "status"):
        api("core/applications/", {
            "slug": f"rehearsal-{slug}", "name": f"Rehearsal {slug}",
            "meta_description": "Synthetic fixture — 東京",
            "meta_launch_url": f"https://rehearsal.example/{slug}",
        })
        refs["applications"].append(f"rehearsal-{slug}")
    return {"refs": refs}


def snapshot(refs):
    records = {}
    for kind, fields in FIELDS.items():
        for identifier in refs[kind]:
            path = f"core/{kind}/{identifier}/"
            row = api(path)
            values = {name: row[name] for name in fields}
            if kind == "users":
                values["groups"] = sorted(values["groups"])
            records[path] = values
    return records


def main():
    mode = sys.argv[1]
    if mode == "ready":
        api("core/users/?page_size=1")
        return
    if mode == "version":
        version = api("admin/version/")["version_current"]
        if version != sys.argv[2]:
            sys.exit(f"expected version {sys.argv[2]}, got {version}")
        return

    baseline = Path(os.environ["REHEARSAL_BASELINE_FILE"])
    if mode == "seed":
        baseline.write_text(json.dumps(seed()), encoding="utf-8")
        return
    record = json.loads(baseline.read_text(encoding="utf-8"))
    if mode == "save":
        if "snapshot" not in record:
            record["snapshot"] = snapshot(record["refs"])
            baseline.write_text(json.dumps(record, sort_keys=True), encoding="utf-8")
    elif mode == "compare":
        after = snapshot(record["refs"])
        changed = [path for path, fields in record["snapshot"].items() if after[path] != fields]
        if changed:
            sys.exit(f"API fields changed in {', '.join(changed)}")
        print(f"matched {len(after)} records against the before-upgrade snapshot")
    else:
        sys.exit("use ready, seed, save, compare, or version")


if __name__ == "__main__":
    main()
