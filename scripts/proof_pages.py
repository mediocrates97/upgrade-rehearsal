# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
"""Generate public Pages HTML from rehearsal reports and reviewed scenarios."""

import argparse
from collections import Counter
from datetime import datetime, timezone
from html import escape
import json
from pathlib import Path
import re
import subprocess
import tempfile

from replay_evidence import verify as verify_replay

REPOSITORY = "https://github.com/mediocrates97/upgrade-rehearsal"
SCOPE = (
    "A pass covers this scenario only. Upgrade Rehearsal is not affiliated "
    "with any of the projects listed."
)
STATES = ("passed", "failed", "error", "skipped")
APPLICATIONS = {
    "gitea": "Gitea", "miniflux": "Miniflux", "listmonk": "Listmonk",
    "nextcloud": "Nextcloud", "authentik": "authentik",
}
REPLAYS = {
    "authentik-migration-order": "authentik migration order",
    "gitea-null-size": "Gitea nullable size",
    "miniflux-orphaned-entries": "Miniflux orphaned entries",
}
DATASETS = {
    ("real-world", "gitea"): "One CLI-created user and one public repository in SQLite.",
    ("real-world", "miniflux"): "Two API-created feed categories in PostgreSQL.",
    ("real-world", "listmonk"): "One SQL-seeded public mailing list in PostgreSQL.",
    ("wide-range", "gitea"): (
        "An organisation, two repositories with commits, issues, comments, labels, "
        "a pull request, a release attachment, a webhook and an SSH key, seeded "
        "at 1.26.4 and carried across SQLite, PostgreSQL and MariaDB paths."
    ),
    ("wide-range", "miniflux"): (
        "Two local RSS feeds and 12 entries, read and starred states, two categories, "
        "a second user and an API key in PostgreSQL."
    ),
    ("wide-range", "listmonk"): (
        "Two lists, 24 subscribers with attributes, two templates and three campaigns "
        "in PostgreSQL, with delivery to local Mailpit."
    ),
    ("known-answers", "nextcloud"): "27 synthetic files uploaded and compared through WebDAV.",
    ("known-answers", "authentik"): "15 users, three groups and three applications created through the API.",
    ("replays", "authentik-migration-order"): "15 synthetic users, three groups and three applications in PostgreSQL.",
    ("replays", "gitea-null-size"): "One synthetic repository with a historically nullable size in SQLite.",
    ("replays", "miniflux-orphaned-entries"): "One removed entry whose feed is absent in PostgreSQL.",
}
FINDINGS = {
    "real-world": "applications.md", "wide-range": "applications.md",
    "known-answers": "documented-rules.md", "replays": "reproduced-failures.md",
}
SUITE_TITLES = {
    "real-world": "Applications", "wide-range": "Applications",
    "known-answers": "Documented rules", "replays": "Reproduced failures",
}
RULES = {
    "nextcloud": (
        "32.0.15", "34.0.6", "It is only possible to upgrade one major version at a time.",
        "https://docs.nextcloud.com/server/stable/admin_manual/maintenance/upgrade.html#approaching-upgrades",
    ),
    "authentik": (
        "2026.5.9", "2026.11.0", "Major version skips are not allowed.",
        "https://docs.goauthentik.io/releases/2026.11/#upgrading",
    ),
}
CSP = (
    '<meta http-equiv="Content-Security-Policy" content="default-src \'none\'; '
    "style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'\">"
)


def classify(suite, app, variant, path, directory):
    """Require the application's upgrade guard before crediting a documented rule."""
    if suite == "replays" and variant == "affected":
        expected = json.loads((directory.parent / "expected.json").read_text())
        verify_replay(directory, expected, variant)
        return "Reproduced the reviewed historical migration error."
    if suite == "known-answers" and variant == "direct" and app in RULES:
        source, target, guard, _ = RULES[app]
        if (
            path["state"] == "failed" and path["from"] == source and path["to"] == target
            and path.get("failedPhase") == "upgrade" and path.get("failedHop") == 1
            and path["id"] == "path-0-2"
        ):
            logs = (directory / "path-0-2" / "logs.txt").read_text(errors="replace")
            if guard in logs:
                return (
                    "This path did not pass in this scenario. "
                    "Classification: documented requirement rediscovered."
                )
    raise ValueError(f"unclassified path in {suite}/{app}/{variant}: {path['id']}")


def prepare_report(report, suite, app, variant, directory):
    """Keep matrix facts, dropping command output and arbitrary diagnostic text."""
    counts = Counter()
    images = set()
    if not report["paths"]:
        raise ValueError(f"no paths in {suite}/{app}/{variant}")
    for path in report["paths"]:
        state = path["state"]
        if state not in STATES:
            raise ValueError(f"unknown path state: {state}")
        counts[state] += 1
        path.pop("bundle", None)
        path.pop("collectionError", None)
        path.pop("message", None)
        if state != "passed":
            path["message"] = classify(suite, app, variant, path, directory)
        path_images = set()
        for phase in path["phases"]:
            phase.pop("message", None)
            if phase.pop("imageError", None) or (
                phase.get("name") in ("install", "upgrade")
                and phase["status"] != "skipped" and not phase.get("images")
            ):
                raise ValueError(f"incomplete image evidence in {suite}/{app}/{variant}")
            for step in phase.get("steps", []):
                step.pop("message", None)
                step.pop("excerpt", None)
                step.pop("output", None)
            for image in phase.get("images", []):
                if not re.fullmatch(r"sha256:[0-9a-f]{64}", image.get("digest", "")):
                    raise ValueError(f"missing image digest in {suite}/{app}/{variant}")
                tag = ":" + image["tag"] if image.get("tag") else ""
                path_images.add(f"{image['name']}{tag}@{image['digest']}")
        if not path_images:
            raise ValueError(f"no image evidence in {suite}/{app}/{variant}")
        images.update(path_images)
    return counts, sorted(images)


def gitea_backend_summary(report):
    """Show reviewed Gitea path counts for each database backend."""
    rows = []
    for backend in ("sqlite", "postgres", "mariadb"):
        counts = Counter(path["state"] for path in report["paths"]
                         if path.get("variant") == backend)
        if sum(counts.values()) != 7:
            raise ValueError(f"Gitea {backend}: expected 7 paths")
        rows.append(f"{backend}: {counts['passed']} passed, {counts['failed']} failed, "
                    f"{counts['error']} errors, {counts['skipped']} skipped")
    return "<p>Database matrix: " + "; ".join(rows) + ".</p>"


def layout(suite, event):
    """List the reviewed inputs expected for this workflow."""
    if suite == "real-world":
        apps = ["gitea", "miniflux", "listmonk", "nextcloud"]
        if event == "schedule":
            apps.append("authentik")
        return "real-world", apps, [""]
    if suite == "wide-range":
        return "wide-range", ["gitea", "miniflux", "listmonk"], ["direct", "stepwise"]
    if suite == "replays":
        return "replay", list(REPLAYS), ["affected", "fixed"]
    return "known-answer", ["nextcloud", "authentik"], ["direct", "rehearsal"]


def render(sources, destination, executable):
    """Render the tool's own report with provenance and an index linking each run."""
    destination.mkdir(parents=True, exist_ok=True)
    rows = []
    with tempfile.TemporaryDirectory() as work:
        public_json = Path(work) / "report.json"
        for suite in FINDINGS:
            root = sources / suite
            run, = json.loads((root / "run.json").read_text())
            run_id, commit = int(run["databaseId"]), run["headSha"]
            if not re.fullmatch(r"[0-9a-f]{40}", commit):
                raise ValueError("invalid rehearsal commit")
            run_link = f'{REPOSITORY}/actions/runs/{run_id}'
            trigger = {"schedule": "Scheduled run", "workflow_dispatch": "Manual run"}[run["event"]]
            prefix, apps, variants = layout(suite, run["event"])
            for app in apps:
                for variant in variants:
                    directory = root / f"{prefix}-{app}" / variant
                    report = json.loads((directory / "result.json").read_text())
                    expected = None
                    if suite == "replays":
                        expected = json.loads((directory.parent / "expected.json").read_text())
                        verify_replay(directory, expected, variant)
                    counts, images = prepare_report(report, suite, app, variant, directory)
                    backend_summary = (gitea_backend_summary(report)
                                       if suite == "wide-range" and app == "gitea" else "")
                    timestamp = re.sub(r"\.\d+", "", report["startedAt"]).replace("Z", "+00:00")
                    date = datetime.fromisoformat(timestamp).astimezone(timezone.utc).date().isoformat()
                    dataset = DATASETS.get((suite, app), DATASETS.get(("known-answers", app)))
                    scenario_root = "examples/replays" if suite == "replays" else "examples/real-world"
                    scenario = f'{REPOSITORY}/tree/{commit}/{scenario_root}/{app}'
                    if suite == "wide-range":
                        scenario += "/wide-range"
                    findings = f'{REPOSITORY}/blob/main/docs/findings/{FINDINGS[suite]}'
                    app_title = REPLAYS[app] if suite == "replays" else APPLICATIONS[app]
                    title = f'{app_title} · {SUITE_TITLES[suite]}' + (f' · {variant}' if variant else "")
                    versions = ", ".join(report["scenario"]["versions"])
                    digests = "<br>".join(f"<code>{escape(image)}</code>" for image in images)
                    details = f"<details><summary>Image digests</summary>{digests}</details>"
                    links = (
                        f'<a href="{scenario}">Scenario folder</a> · '
                        f'<a href="{findings}">Results</a> · <a href="{run_link}">{trigger}</a>'
                    )
                    rule = ""
                    attempts = ""
                    if suite == "replays":
                        attempt = int((directory.parent / "run-attempt.txt").read_text().strip())
                        if attempt < 1:
                            raise ValueError("invalid workflow attempt number")
                        attempts = f"<p>Path executions in this run: 1; workflow attempt: {attempt}.</p>"
                        links += (
                            f' · <a href="{escape(expected["report"])}">Upstream report</a>'
                            f' · <a href="{escape(expected["fix"])}">Upstream fix</a>'
                        )
                        if variant == "affected":
                            rule = f'<p>Matched migration error: <code>{escape(expected["affected"]["match"])}</code></p>'
                    elif counts["failed"]:
                        rule = (
                            "<p>This path did not pass in this scenario. Classification: "
                            "documented requirement rediscovered. "
                            f'<a href="{RULES[app][3]}">Published upgrade rule</a>.</p>'
                        )
                    panel = (
                        f'<section class="card"><h2>{escape(title)}</h2>'
                        f'<p>Inspect this upgrade path and its evidence.</p>'
                        f'<p>{dataset}</p><p>{date} UTC · {links}</p>'
                        f'<h3>Limits</h3><p>{SCOPE}</p>'
                        f'{rule}{attempts}{backend_summary}{details}<p><a href="index.html">All rehearsals</a></p></section>'
                    )
                    public_json.write_text(json.dumps(report))
                    html = subprocess.check_output(
                        [str(executable), "report", "--from", str(public_json), "--format", "html"],
                        text=True,
                    )
                    filename = f'{suite}-{app}' + (f'-{variant}' if variant else "") + ".html"
                    if '  <p class="summary">' not in html:
                        raise ValueError("HTML report has no summary insertion point")
                    (destination / filename).write_text(
                        html.replace("<head>", f"<head>\n{CSP}", 1).replace(
                            '  <p class="summary">', f'{panel}\n  <p class="summary">', 1
                        )
                    )
                    cells = "".join(f"<td>{counts[state]}</td>" for state in STATES)
                    rows.append(
                        f'<tr><th scope="row"><a href="{filename}">{escape(title)}</a></th>'
                        f'<td>{escape(versions)}</td><td>{dataset}<br>{links}</td>'
                        f'<td>{date}</td>{cells}<td>{rule}{attempts}{backend_summary}{details}</td></tr>'
                    )
    (destination / "index.html").write_text(f"""<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
{CSP}
<title>Upgrade Rehearsal results</title>
<style>
body {{ font: 1rem/1.5 system-ui, sans-serif; color: #18232e; margin: 2rem auto; padding: 0 1rem; max-width: 90rem; }}
.scroll {{ overflow-x: auto; }} table {{ border-collapse: collapse; }}
th, td {{ padding: .65rem; border: 1px solid #bdc9d4; vertical-align: top; text-align: left; }}
thead {{ background: #eaf0f5; }} a {{ color: #124e83; }} code {{ overflow-wrap: anywhere; }}
</style>
</head>
<body><main>
<h1>Upgrade Rehearsal results</h1>
<p>Find reproduced upgrade failures, documented rules, and application paths that passed.</p>
<p><a href="{REPOSITORY}/blob/main/docs/findings/README.md">Results overview</a> ·
<a href="{REPOSITORY}/blob/main/docs/findings/reproduced-failures.md">Reproduced failures</a> ·
<a href="{REPOSITORY}/blob/main/docs/findings/documented-rules.md">Documented rules</a> ·
<a href="{REPOSITORY}/blob/main/docs/findings/applications.md">Applications</a></p>
<p><a href="{REPOSITORY}/blob/main/docs/rehearse-my-project.md">Request an upgrade rehearsal</a></p>
<p>Three historical failures reproduced on affected releases and passed on corrected releases. Two documented major-version rules stopped direct routes and passed with the required intermediate releases.</p>
<h2>Reports</h2>
<div class="scroll"><table>
<thead><tr><th>Application and matrix</th><th>Versions</th><th>Dataset and sources</th><th>Date (UTC)</th>
<th>Passed</th><th>Failed</th><th>Errored</th><th>Skipped</th><th>Evidence</th></tr></thead>
<tbody>{''.join(rows)}</tbody></table></div>
<h2>Limits</h2>
<p>{SCOPE}</p>
</main></body>
</html>
""")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("sources", type=Path)
    parser.add_argument("destination", type=Path)
    parser.add_argument("--rehearse", type=Path, default=Path("bin/rehearse"))
    arguments = parser.parse_args()
    render(arguments.sources, arguments.destination, arguments.rehearse)
