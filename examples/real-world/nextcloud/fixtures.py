# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
"""Write and compare synthetic Nextcloud WebDAV file content."""

from base64 import b64encode
from hashlib import sha256
import json
import os
from pathlib import Path
import sys
from urllib.parse import quote
from urllib.request import Request, urlopen

BASE = "http://127.0.0.1:18170/remote.php/dav/files/rehearsal/known-answer"
FILES = {f"record-{n:02}.txt": (f"Synthetic record {n} — 東京\n" * 24).encode() for n in range(24)}
FILES.update({"empty.txt": b"", "東京.txt": "会議ノート\n".encode(), "attachment.bin": bytes(range(256)) * 8})


def request(method, url, data=None):
    credential = f"rehearsal:{os.environ['REHEARSAL_ADMIN_PASSWORD']}"
    auth = b64encode(credential.encode()).decode()
    req = Request(url, data=data, headers={"Authorization": f"Basic {auth}"}, method=method)
    with urlopen(req, timeout=15) as reply:
        return reply.read()


def hashes():
    return {name: sha256(request("GET", f"{BASE}/{quote(name)}")).hexdigest() for name in FILES}


def main():
    baseline = Path(os.environ["REHEARSAL_BASELINE_FILE"])
    mode = sys.argv[1]
    if mode == "seed":
        baseline.unlink(missing_ok=True)
        request("MKCOL", BASE)
        for name, contents in FILES.items():
            request("PUT", f"{BASE}/{quote(name)}", contents)
    elif mode == "save":
        if not baseline.exists():
            baseline.write_text(json.dumps(hashes(), sort_keys=True), encoding="utf-8")
    elif mode == "compare":
        if hashes() != json.loads(baseline.read_text(encoding="utf-8")):
            sys.exit("WebDAV content hashes changed across the upgrade")
    else:
        sys.exit("use seed, save, or compare")


if __name__ == "__main__":
    main()
