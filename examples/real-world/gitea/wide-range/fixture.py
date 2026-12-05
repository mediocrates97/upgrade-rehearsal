# Copyright The Upgrade Rehearsal Authors
# SPDX-License-Identifier: Apache-2.0
"""Exercise Gitea's local API, Git HTTP transport and SQLite row counts."""

from base64 import b64encode
from hashlib import sha256
import json
from http.server import BaseHTTPRequestHandler, HTTPServer
import os
from pathlib import Path
import sqlite3
import subprocess
import sys
from tempfile import TemporaryDirectory
from time import monotonic, sleep
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import HTTPRedirectHandler, Request, build_opener

BASE = "http://127.0.0.1:18180"
ORG = "field-operations"
PUBLIC = f"repos/{ORG}/field-guide"
PRIVATE = f"repos/{ORG}/shift-notes"
ATTACHMENT = b"station,units\nTokai,18\nOslo,11\n"


class NoRedirects(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


class WebhookSink(BaseHTTPRequestHandler):
    def do_POST(self):
        self.rfile.read(int(self.headers.get("Content-Length", 0)))
        self.send_response(204)
        self.end_headers()


def authorization():
    value = "maintainer:" + os.environ["REHEARSAL_ADMIN_PASSWORD"]
    return "Basic " + b64encode(value.encode()).decode()


def request(path, payload=None, attachment=False, download=False, pending=False):
    headers = {"Authorization": authorization(), "Content-Type": "application/json"}
    data = None if payload is None else json.dumps(payload).encode()
    if attachment:
        boundary = "rehearsal-fixture"
        headers["Content-Type"] = f"multipart/form-data; boundary={boundary}"
        data = (f"--{boundary}\r\nContent-Disposition: form-data; name=\"attachment\"; "
                f"filename=\"stations.csv\"\r\nContent-Type: text/csv\r\n\r\n").encode()
        data += ATTACHMENT + f"\r\n--{boundary}--\r\n".encode()
    url = BASE + (path if download else f"/api/v1/{path}")
    req = Request(url, headers=headers, data=data)
    try:
        with build_opener(NoRedirects()).open(req, timeout=20) as response:
            body = response.read()
            return body if download else json.loads(body)
    except HTTPError as error:
        if pending and error.code == 404:
            return None
        detail = error.read(512).decode(errors="replace")
        sys.exit(f"{req.get_method()} {path}: HTTP {error.code} {detail}")


def git(cwd, *args):
    env = dict(os.environ, GIT_TERMINAL_PROMPT="0", GIT_CONFIG_COUNT="2",
               GIT_CONFIG_KEY_0="http.extraHeader", GIT_CONFIG_VALUE_0=f"Authorization: {authorization()}",
               GIT_CONFIG_KEY_1="credential.helper", GIT_CONFIG_VALUE_1="")
    return subprocess.check_output(["git", *args], cwd=cwd, env=env, text=True).strip()


def populate(root, name, review=False):
    folder = root / name
    folder.mkdir()
    git(folder, "init", "--quiet", "--initial-branch=main")
    git(folder, "config", "user.name", "Field Maintainer")
    git(folder, "config", "user.email", "maintainer@example.invalid")
    git(folder, "remote", "add", "origin", f"{BASE}/{ORG}/{name}.git")
    notes = folder / "README.md"
    notes.write_text("# Field operations — 東京\n", encoding="utf-8")
    git(folder, "add", "README.md")
    git(folder, "commit", "--quiet", "-m", "Add operations notes")
    notes.write_text(notes.read_text() + ("West station checklist\n" * 30), encoding="utf-8")
    git(folder, "commit", "--quiet", "-am", "Record the station checklist")
    git(folder, "push", "--quiet", "origin", "main")
    if review:
        git(folder, "checkout", "--quiet", "-b", "review")
        notes.write_text(notes.read_text() + "Shift handoff\n", encoding="utf-8")
        git(folder, "commit", "--quiet", "-am", "Document shift handoff")
        git(folder, "push", "--quiet", "origin", "review")


def wait_for_pull_requests():
    # Git receive-pack can return before Gitea marks the new repository nonempty.
    deadline = monotonic() + 30
    while request(f"{PUBLIC}/pulls", pending=True) is None:
        if monotonic() >= deadline:
            sys.exit("Gitea did not enable pull requests after the initial push")
        sleep(0.5)


def seed():
    request("orgs", {"username": ORG, "full_name": "Field Operations 東京", "visibility": "public"})
    records = {
        "orgs/" + ORG: ["username", "full_name", "visibility"],
        "user": ["login", "email", "active"],
    }
    for name, private in [("field-guide", False), ("shift-notes", True)]:
        request(f"orgs/{ORG}/repos", {"name": name, "private": private, "default_branch": "main"})
        records[f"repos/{ORG}/{name}"] = ["id", "name", "description", "private", "default_branch"]
    with TemporaryDirectory() as directory:
        root = Path(directory)
        populate(root, "field-guide", review=True)
        populate(root, "shift-notes")
        key = root / "identity"
        subprocess.run(["ssh-keygen", "-q", "-t", "ed25519", "-N", "", "-f", str(key)], check=True)
        public_key = key.with_suffix(".pub").read_text().strip()
        ssh_key = request("user/keys", {"title": "field-laptop", "key": public_key})
        records[f"user/keys/{ssh_key['id']}"] = ["id", "title", "key"]
    labels = []
    for name, color in [("needs-review", "#005ac2"), ("field-data", "#208040")]:
        label = request(f"{PUBLIC}/labels", {"name": name, "color": color})
        labels.append(label["id"])
        records[f"{PUBLIC}/labels/{label['id']}"] = ["id", "name", "color"]
    for index, title in enumerate(["Check sensor offsets", "Document the night shift", "Archive last month's checklist"]):
        issue = request(f"{PUBLIC}/issues", {"title": title, "body": "Synthetic notes — Reykjavík", "labels": labels})
        path = f"{PUBLIC}/issues/{issue['number']}"
        records[path] = ["id", "number", "title", "body", "state", "labels"]
        comment = request(path + "/comments", {"body": f"Triage: station {index + 1} confirmed"})
        records[f"{PUBLIC}/issues/comments/{comment['id']}"] = ["id", "body"]
    wait_for_pull_requests()
    pull = request(f"{PUBLIC}/pulls", {"title": "Review shift handoff", "body": "Review before publishing",
                                       "head": "review", "base": "main"})
    records[f"{PUBLIC}/pulls/{pull['number']}"] = ["id", "number", "title", "body", "state"]
    release = request(f"{PUBLIC}/releases", {"tag_name": "field-v1", "target_commitish": "main",
                                            "name": "Field guide v1", "body": "Includes the station measurements"})
    release_path = f"{PUBLIC}/releases/{release['id']}"
    records[release_path] = ["id", "tag_name", "name", "body", "draft", "prerelease"]
    asset = request(release_path + "/assets?" + urlencode({"name": "stations.csv"}), attachment=True)
    records[f"{release_path}/assets/{asset['id']}"] = ["id", "name", "size", "browser_download_url"]
    hook = request(f"{PUBLIC}/hooks", {"type": "gitea", "active": True, "events": ["push"],
                                     "config": {"url": "http://fixture:8000/notify", "content_type": "json"}})
    records[f"{PUBLIC}/hooks/{hook['id']}"] = ["id", "type", "active", "events", "config"]
    return {"records": records, "asset": f"{release_path}/assets/{asset['id']}"}


def snapshot(fixture):
    values = {}
    for path, fields in fixture["records"].items():
        row = request(path)
        values[path] = {key: row[key] for key in fields}
        if "labels" in fields:
            values[path]["labels"] = sorted(label["id"] for label in row["labels"])
    for repo in (PUBLIC, PRIVATE):
        for branch in (("main", "review") if repo == PUBLIC else ("main",)):
            query = urlencode({"sha": branch})
            commits = request(f"{repo}/commits?{query}")
            values[f"{repo}/{branch}/commits"] = [(c["sha"], c["commit"]["message"]) for c in commits]
    asset_url = values[fixture["asset"]]["browser_download_url"]
    if not asset_url.startswith(BASE + "/"):
        sys.exit("release attachment has an unexpected origin")
    values["attachment SHA256"] = sha256(request(asset_url[len(BASE):], download=True)).hexdigest()
    return json.loads(json.dumps(values))


def counts():
    expected = {
        "repository": 2, "issue": 4, "pull_request": 1, "label": 2,
        "attachment": 1, "webhook": 1, "public_key": 1,
    }
    with sqlite3.connect("file:/data/gitea/gitea.db?mode=ro", uri=True) as database:
        observed = {table: database.execute(f'SELECT count(*) FROM "{table}"').fetchone()[0]
                    for table in expected}
        observed["review comments"] = database.execute(
            "SELECT count(*) FROM comment WHERE content LIKE 'Triage:%'").fetchone()[0]
        observed["organization"] = database.execute(
            "SELECT count(*) FROM user WHERE lower_name = ?", (ORG,)).fetchone()[0]
    expected.update({"review comments": 3, "organization": 1})
    if observed != expected:
        sys.exit(f"unexpected SQLite counts: {observed}, expected {expected}")
    print(json.dumps(observed, sort_keys=True))


def main():
    mode = sys.argv[1]
    if mode == "serve":
        HTTPServer(("0.0.0.0", 8000), WebhookSink).serve_forever()
        return
    if mode == "counts":
        counts()
        return
    baseline = Path(os.environ["REHEARSAL_BASELINE_FILE"])
    if mode == "seed":
        baseline.write_text(json.dumps(seed()), encoding="utf-8")
        return
    fixture = json.loads(baseline.read_text(encoding="utf-8"))
    if mode == "save":
        if "before" not in fixture:
            fixture["before"] = snapshot(fixture)
            baseline.write_text(json.dumps(fixture, sort_keys=True), encoding="utf-8")
    elif mode == "compare":
        after = snapshot(fixture)
        changed = [path for path, value in fixture["before"].items() if after.get(path) != value]
        if changed:
            sys.exit(f"API snapshot changed: {', '.join(changed)}")
        print(f"matched {len(after)} API and Git snapshot entries")
    else:
        sys.exit("use seed, save, compare, counts, or serve")


if __name__ == "__main__":
    main()
