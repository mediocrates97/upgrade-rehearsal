# Copyright The Upgrade Rehearsal Authors
# SPDX-License-Identifier: Apache-2.0
"""Create one local Miniflux feed and confirm its entry."""

import base64
import json
import os
import sys
from urllib.request import Request, urlopen

BASE = "http://127.0.0.1:18183/v1/"


def request(path, payload=None):
    auth = base64.b64encode(f"admin:{os.environ['REHEARSAL_ADMIN_PASSWORD']}".encode()).decode()
    headers = {"Authorization": f"Basic {auth}", "Content-Type": "application/json"}
    data = None if payload is None else json.dumps(payload).encode()
    with urlopen(Request(BASE + path, data=data, headers=headers), timeout=25) as response:
        return json.load(response)


def main():
    if sys.argv[1] == "seed":
        feed = request("feeds", {"feed_url": "http://fixture:8000/orphan.rss"})
        entries = request(f"feeds/{feed['feed_id']}/entries?limit=10")["entries"]
        if len(entries) != 1 or entries[0]["title"] != "Entry to orphan":
            sys.exit("expected one seeded fixture entry")
    elif sys.argv[1] == "version":
        actual = request("version")["version"]
        if actual != sys.argv[2]:
            sys.exit(f"expected version {sys.argv[2]}, got {actual}")
    else:
        sys.exit("use seed or version")


if __name__ == "__main__":
    main()
