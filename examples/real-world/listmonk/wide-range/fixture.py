# Copyright The Upgrade Rehearsal Authors
# SPDX-License-Identifier: Apache-2.0
"""Create and compare local Listmonk mailing-list and campaign history."""

from datetime import datetime, timedelta, timezone
from html.parser import HTMLParser
from http.cookiejar import CookieJar
from http.client import HTTPException
import json
import os
from pathlib import Path
import sys
from time import monotonic, sleep
from urllib.error import HTTPError, URLError
from urllib.parse import urlencode, urlsplit
from urllib.request import HTTPCookieProcessor, HTTPRedirectHandler, Request, build_opener, urlopen

BASE = "http://127.0.0.1:18183"
MAILPIT_MESSAGES = "http://127.0.0.1:18184/api/v1/messages"
FIELDS = {
    "lists": ("id", "uuid", "name", "type", "optin", "tags"),
    "subscribers": ("id", "uuid", "email", "name", "status", "attribs"),
    "templates": ("id", "name", "type", "body", "subject"),
    "campaigns": ("id", "uuid", "name", "subject", "body", "status", "type",
                  "content_type", "template_id", "send_at", "sent"),
}


class SameOriginRedirects(HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        if urlsplit(newurl).netloc != urlsplit(BASE).netloc:
            return None
        return super().redirect_request(req, fp, code, msg, headers, newurl)


class LoginForm(HTMLParser):
    def __init__(self):
        super().__init__()
        self.hidden = {}

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == "input" and attrs.get("type") == "hidden" and attrs.get("name"):
            self.hidden[attrs["name"]] = attrs.get("value", "")


class Client:
    def __init__(self):
        self.cookies = CookieJar()
        self.opener = build_opener(HTTPCookieProcessor(self.cookies), SameOriginRedirects())

    def request(self, path, method="GET", data=None, content_type="application/json"):
        headers = {"Content-Type": content_type, "Origin": BASE, "Referer": BASE + "/admin/"}
        for cookie in self.cookies:
            if "csrf" in cookie.name.lower():
                headers["X-CSRF-Token"] = cookie.value
        request = Request(BASE + path, data=data, headers=headers, method=method)
        try:
            with self.opener.open(request, timeout=15) as response:
                return response.read()
        except HTTPError as error:
            # Listmonk's short API error message identifies invalid fixture fields.
            detail = error.read(384).decode(errors="replace") if path.startswith("/api/") else ""
            sys.exit(f"{method} {path}: HTTP {error.code} {detail}".rstrip())
        except (HTTPException, URLError, OSError) as error:
            sys.exit(f"{method} {path}: {error}")

    def login(self):
        path = "/admin/login"
        form = LoginForm()
        form.feed(self.request(path).decode())
        form.hidden.update({"username": "admin", "password": os.environ["REHEARSAL_ADMIN_PASSWORD"]})
        payload = urlencode(form.hidden).encode()
        self.request(path, "POST", payload, "application/x-www-form-urlencoded")

    def api(self, path, method="GET", payload=None):
        data = None if payload is None else json.dumps(payload).encode()
        body = self.request(f"/api/{path}", method, data)
        return json.loads(body)["data"] if body else None


def configure_mail(client):
    settings = client.api("settings")
    settings["smtp"] = [{
        "enabled": True, "host": "mail", "port": 1025, "auth_protocol": "none",
        "username": "", "password": "", "max_conns": 1, "idle_timeout": "15s",
        "wait_timeout": "5s", "max_msg_retries": 2, "tls_type": "none", "email_headers": [],
    }]
    client.api("settings", "PUT", settings)


def verify_delivery(subject, recipients):
    # Older Listmonk releases can mark a campaign finished before counting its final send.
    with urlopen(MAILPIT_MESSAGES, timeout=15) as response:
        messages = json.load(response)["messages"] or []
    delivered = [
        [address["Address"] for address in message["To"]]
        for message in messages if message["Subject"] == subject
    ]
    if sorted(delivered) != [[address] for address in sorted(recipients)]:
        sys.exit(f"Mailpit expected one message per recipient in {sorted(recipients)}, got {delivered}")


def seed(client):
    refs = {kind: [] for kind in FIELDS}
    dispatch_recipients = []
    for name, visibility in (("Dispatch", "public"), ("Logistics", "private")):
        row = client.api("lists", "POST", {"name": f"Wide {name}", "type": visibility, "optin": "single",
                                          "tags": ["field"], "description": "Operations — 東京"})
        refs["lists"].append(row["id"])
    for index in range(24):
        geometry = index % 2
        email = f"station-{index:02}@station.example.invalid"
        if geometry == 0:
            dispatch_recipients.append(email)
        row = client.api("subscribers", "POST", {
            "email": email,
            "name": f"Équipe 東京 {index:02}" if index != 4 else "",
            "status": "blocklisted" if index == 7 else "enabled",
            "lists": [refs["lists"][geometry]], "preconfirm_subscriptions": True,
            "attribs": {"area": "東京" if geometry else "Oslo", "station": index,
                        "shift_notes": None if index in (3, 7) else ""},
        })
        refs["subscribers"].append(row["id"])
    for name in ("Field Notes", "Shift Briefing"):
        row = client.api("templates", "POST", {"name": f"Wide {name}", "type": "campaign",
                                              "body": '<html><body><main>{{ template "content" . }}</main></body></html>'})
        refs["templates"].append(row["id"])
    for index, state in enumerate(("draft", "scheduled", "finished")):
        payload = {
            "name": f"Wide campaign {state}", "subject": f"Station dispatch — {state}",
            "lists": [refs["lists"][index % 2]], "template_id": refs["templates"][index % 2],
            "type": "regular", "content_type": "html", "messenger": "email",
            "from_email": "Operations <dispatch@station.example.invalid>",
            "body": "<p>Check the updated station notes before the next shift.</p>",
        }
        if state == "scheduled":
            payload["send_at"] = (datetime.now(timezone.utc) + timedelta(days=7)).strftime("%Y-%m-%dT%H:%M:%SZ")
        row = client.api("campaigns", "POST", payload)
        campaign = f"campaigns/{row['id']}"
        refs["campaigns"].append(row["id"])
        if state == "scheduled":
            client.api(f"{campaign}/status", "PUT", {"status": "scheduled"})
        elif state == "finished":
            client.api(f"{campaign}/status", "PUT", {"status": "running"})
            deadline = monotonic() + 100
            while client.api(campaign)["status"] != "finished":
                if monotonic() >= deadline:
                    sys.exit("campaign did not finish sending into the local SMTP sink")
                sleep(1)
            verify_delivery(payload["subject"], dispatch_recipients)
    return {"refs": refs}


def snapshot(client, refs):
    result = {}
    for kind, identifiers in refs.items():
        for identifier in identifiers:
            path = f"{kind}/{identifier}"
            row = client.api(path)
            result[path] = {field: row.get(field) for field in FIELDS[kind]}
            if kind in ("subscribers", "campaigns"):
                result[path]["lists"] = sorted(
                    [item["id"], item.get("subscription_status")] for item in row["lists"])
    return result


def main():
    mode = sys.argv[1]
    baseline = Path(os.environ["REHEARSAL_BASELINE_FILE"])
    client = Client()
    client.login()
    if mode == "configure":
        configure_mail(client)
        return
    if mode == "ready":
        # The settings update commits before the process reloads its SMTP pool.
        lines = client.api("logs")
        if not any("email (SMTP) messenger: @mail" in line for line in lines):
            sys.exit("Listmonk has not loaded the local SMTP pool")
        return
    if mode == "seed":
        baseline.write_text(json.dumps(seed(client)), encoding="utf-8")
        return
    data = json.loads(baseline.read_text(encoding="utf-8"))
    if mode == "save":
        if "before" not in data:
            data["before"] = snapshot(client, data["refs"])
            baseline.write_text(json.dumps(data, sort_keys=True), encoding="utf-8")
    elif mode == "compare":
        after = snapshot(client, data["refs"])
        changed = [name for name, old in data["before"].items() if after.get(name) != old]
        if changed:
            sys.exit(f"Listmonk API records changed: {', '.join(changed)}")
        print(f"matched {len(after)} lists, subscribers, templates and campaigns")
    else:
        sys.exit("use configure, ready, seed, save, or compare")


if __name__ == "__main__":
    main()
