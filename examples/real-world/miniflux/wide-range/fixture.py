# Copyright The Upgrade Rehearsal Authors
# SPDX-License-Identifier: Apache-2.0
"""Seed and compare local Miniflux subscriptions, entries and access."""

import base64
import json
import os
from pathlib import Path
import sys
from urllib.error import HTTPError
from urllib.request import HTTPRedirectHandler, Request, build_opener

BASE = "http://127.0.0.1:18182/v1/"
FIELDS = {
    "user": ("id", "username", "is_admin"),
    "category": ("id", "title", "user_id"),
    "feed": ("id", "title", "feed_url", "site_url", "user_id"),
    "entry": ("id", "feed_id", "title", "url", "content", "status", "starred"),
}


class NoRedirects(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


def request(resource, method="GET", payload=None, user="admin", token=None):
    headers = {"Content-Type": "application/json"}
    if token is None:
        variable = "REHEARSAL_ADMIN_PASSWORD" if user == "admin" else "REHEARSAL_API_TOKEN"
        encoded = base64.b64encode(f"{user}:{os.environ[variable]}".encode()).decode()
        headers["Authorization"] = f"Basic {encoded}"
    else:
        headers["X-Auth-Token"] = token
    data = json.dumps(payload).encode() if payload is not None else None
    req = Request(BASE + resource, headers=headers, data=data, method=method)
    try:
        with build_opener(NoRedirects()).open(req, timeout=25) as response:
            body = response.read()
            return json.loads(body) if body else None
    except HTTPError as error:
        sys.exit(f"{method} {resource}: HTTP {error.code}")


def seed():
    request("users", "POST", {"username": "reader", "password": os.environ["REHEARSAL_API_TOKEN"],
                              "is_admin": False})
    key = request("api-keys", "POST", {"description": "editorial desktop"})
    result = {"token": key["token"], "users": {}}
    for user, feed in (("admin", "engineering"), ("reader", "culture")):
        category = request("categories", "POST", {"title": f"Desk-{feed}"}, user=user)
        subscription = request("feeds", "POST", {
            "feed_url": f"http://fixture:8000/{feed}.rss", "category_id": category["id"],
        }, user=user)
        feed_id = subscription["feed_id"]
        entries = request(f"feeds/{feed_id}/entries?limit=20", user=user)["entries"]
        if len(entries) != 6:
            sys.exit(f"{feed}: expected six local entries, received {len(entries)}")
        ordered = sorted(entries, key=lambda entry: entry["url"])
        request("entries", "PUT", {"entry_ids": [ordered[0]["id"]], "status": "read"}, user=user)
        request(f"entries/{ordered[1]['id']}/bookmark", "PUT", user=user)
        result["users"][user] = {"feed": feed_id, "category": category["id"]}
    return result


def selected(record, kind):
    return {key: record[key] for key in FIELDS[kind]}


def snapshot(baseline):
    records = {}
    for user, refs in baseline["users"].items():
        auth = {"token": baseline["token"]} if user == "admin" else {"user": user}
        root = f"feeds/{refs['feed']}"
        feed = request(root, **auth)
        category = next((item for item in request("categories", **auth)
                         if item["id"] == refs["category"]), None)
        if category is None:
            sys.exit(f"{user}: original category is missing")
        if feed["category"]["id"] != category["id"]:
            sys.exit(f"{user}: feed was moved to another category")
        entries = request(f"{root}/entries?limit=20", **auth)["entries"]
        records[user] = {
            "me": selected(request("me", **auth), "user"),
            "category": selected(category, "category"),
            "feed": selected(feed, "feed"),
            "entries": sorted((selected(entry, "entry") for entry in entries), key=lambda entry: entry["id"]),
        }
    keys = request("api-keys")
    # The target intentionally stops returning the plaintext token when listing keys.
    records["key metadata"] = sorted((key["id"], key["description"]) for key in keys)
    return json.loads(json.dumps(records))


def main():
    mode = sys.argv[1]
    if mode == "version":
        actual = request("version")["version"]
        if actual != sys.argv[2]:
            sys.exit(f"expected version {sys.argv[2]}, got {actual}")
        return
    snapshot_file = Path(os.environ["REHEARSAL_BASELINE_FILE"])
    if mode == "seed":
        snapshot_file.write_text(json.dumps(seed()), encoding="utf-8")
        return
    baseline = json.loads(snapshot_file.read_text(encoding="utf-8"))
    if mode == "save":
        if "before" not in baseline:
            baseline["before"] = snapshot(baseline)
            snapshot_file.write_text(json.dumps(baseline, sort_keys=True), encoding="utf-8")
    elif mode == "compare":
        for user, refs in baseline["users"].items():
            request(f"feeds/{refs['feed']}/refresh", "PUT", user=user)
        after = snapshot(baseline)
        changed = [label for label, value in baseline["before"].items() if after.get(label) != value]
        if changed:
            sys.exit(f"Miniflux snapshot changed for {', '.join(changed)}")
        print("matched both user profiles, categories, feeds, 12 entry states and the existing API key")
    else:
        sys.exit("use seed, save, compare, or version")


if __name__ == "__main__":
    main()
