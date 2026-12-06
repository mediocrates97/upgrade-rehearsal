# Copyright The Upgrade Rehearsal Authors
# SPDX-License-Identifier: Apache-2.0
"""Create a Gitea repository and emulate its historical nullable size row."""

import base64
import json
import re
import sqlite3
import sys
from urllib.request import Request, urlopen

BASE = "http://127.0.0.1:18181/api/v1/"
AUTH = "Basic " + base64.b64encode(b"maintainer:public-fixture-only").decode()


def request(path, payload=None):
    headers = {"Authorization": AUTH, "Content-Type": "application/json"}
    data = None if payload is None else json.dumps(payload).encode()
    with urlopen(Request(BASE + path, data=data, headers=headers), timeout=10) as response:
        return json.load(response)


def main():
    mode = sys.argv[1]
    if mode == "seed":
        repository = request("user/repos", {"name": "rehearsal-notes", "private": False})
        if repository["name"] != "rehearsal-notes":
            sys.exit("Gitea created an unexpected repository")
    elif mode == "inject":
        # Fresh 1.20.5 databases forbid NULL here. Historical databases kept
        # a nullable column, so emulate that schema before setting one row.
        with sqlite3.connect("/data/gitea/gitea.db") as database:
            original = database.execute(
                "SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = 'repository'"
            ).fetchone()[0]
            nullable, count = re.subn(
                r'(["`]?size["`]?\s+INTEGER\s+DEFAULT\s+0)\s+NOT NULL', r'\1', original,
                count=1, flags=re.IGNORECASE,
            )
            if count != 1:
                sys.exit("repository.size schema was not the expected NOT NULL form")
            version = database.execute("PRAGMA schema_version").fetchone()[0]
            database.execute("PRAGMA writable_schema = ON")
            database.execute(
                "UPDATE sqlite_schema SET sql = ? WHERE type = 'table' AND name = 'repository'",
                (nullable,),
            )
            database.execute("PRAGMA writable_schema = OFF")
            database.execute(f"PRAGMA schema_version = {version + 1}")
        with sqlite3.connect("/data/gitea/gitea.db") as database:
            changed = database.execute(
                "UPDATE repository SET size = NULL WHERE lower_name = 'rehearsal-notes'"
            ).rowcount
        if changed != 1:
            sys.exit(f"expected one historical repository row, changed {changed}")
    elif mode == "check":
        repository = request("repos/maintainer/rehearsal-notes")
        if repository["name"] != "rehearsal-notes":
            sys.exit("repository changed after migration")
    else:
        sys.exit("use seed, inject, or check")


if __name__ == "__main__":
    main()
