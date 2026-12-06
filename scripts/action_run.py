# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
"""Run the released CLI without a shell and publish its result to Actions."""

import json
import os
from pathlib import Path
import shlex
import subprocess
import sys


def command(binary, manifest, out, formats, extra, candidate=""):
    """Build an argv, keeping user-supplied arguments separate from the shell."""
    argv = [binary, "run", *shlex.split(extra), "-f", manifest, "--out", str(out), "--format", formats]
    if candidate:
        argv.extend(["--candidate", candidate])
    return argv


def counts(result):
    """Count the three terminal path states exposed as action outputs."""
    states = [path.get("state") for path in result.get("paths", [])]
    return {"passed": states.count("passed"), "failed": states.count("failed"), "errored": states.count("error")}


def output(name, value):
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as stream:
        stream.write(f"{name}={value}\n")


def result_stamp(path):
    """Identify a result write without deleting a caller's previous report."""
    try:
        info = path.stat()
    except FileNotFoundError:
        return None
    return info.st_dev, info.st_ino, info.st_size, info.st_mtime_ns, info.st_ctime_ns


def main():
    workspace = Path(os.environ["GITHUB_WORKSPACE"])
    directory = Path(os.environ["ACTION_WORKING_DIRECTORY"])
    if not directory.is_absolute():
        directory = workspace / directory
    directory = directory.resolve()
    out = Path(os.environ["ACTION_OUT"])
    if not out.is_absolute():
        out = directory / out
    out = out.resolve()
    result_path = out / "result.json"
    output("out-dir", out)
    previous = result_stamp(result_path)

    binary = os.environ["ACTION_BINARY"]
    argv = command(binary, os.environ["ACTION_MANIFEST"], out,
                   os.environ["ACTION_FORMATS"], os.environ["ACTION_ARGS"],
                   os.environ.get("ACTION_CANDIDATE", ""))
    completed = subprocess.run(argv, cwd=directory, check=False)
    output("exit-code", completed.returncode)

    totals = {"passed": 0, "failed": 0, "errored": 0}
    try:
        current = result_stamp(result_path)
        if current is not None and current != previous:
            output("result-path", result_path)
            with result_path.open(encoding="utf-8") as stream:
                totals = counts(json.load(stream))
            rendered = subprocess.run([binary, "report", "--from", str(result_path),
                                       "--format", "markdown"], cwd=directory,
                                      capture_output=True, text=True, check=False)
            if rendered.returncode == 0:
                summary_path = out / "summary.md"
                summary_path.write_text(rendered.stdout, encoding="utf-8")
                with open(os.environ["GITHUB_STEP_SUMMARY"], "a", encoding="utf-8") as stream:
                    stream.write(rendered.stdout)
                output("summary-path", summary_path)
            else:
                print("warning: could not render Markdown summary", file=sys.stderr)
    except (OSError, ValueError, KeyError) as error:
        print(f"warning: could not publish rehearsal summary: {error}", file=sys.stderr)
    for name, value in totals.items():
        output(name, value)
    return completed.returncode


if __name__ == "__main__":
    sys.exit(main())
