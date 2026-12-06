# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
"""Verify a replay run against its reviewed historical prediction."""

import argparse
import json
from pathlib import Path
import re


def verify(directory, expected, variant):
    """Return the checked path; reject a coincidental or incomplete failure."""
    prediction = expected[variant]
    report = json.loads((directory / "result.json").read_text())
    paths = report["paths"]
    if len(paths) != 1:
        raise ValueError(f"{variant}: expected one path, got {len(paths)}")
    path = paths[0]
    for field in ("from", "to", "state"):
        if path[field] != prediction[field]:
            raise ValueError(f"{variant}: unexpected {field}: {path[field]}")
    if variant == "affected":
        if path.get("failedPhase") != prediction["phase"] or path.get("failedHop") != prediction["hop"]:
            raise ValueError("affected: wrong failure phase or hop")
        if prediction["phase"] == "health" and path.get("failedStep") != prediction["step"]:
            raise ValueError("affected: wrong failing step")
        logs = (directory / path["id"] / "logs.txt").read_text(errors="replace")
        for marker in (prediction["match"], prediction.get("migrationStep", "")):
            if marker and marker not in logs:
                raise ValueError("affected: expected migration error absent from logs")
    actual_code = int((directory / "exit-code.txt").read_text().strip())
    if actual_code != prediction["exitCode"]:
        raise ValueError(f"{variant}: unexpected exit code {actual_code}")
    images = [image for phase in path["phases"] for image in phase.get("images", [])]
    if not images:
        raise ValueError(f"{variant}: no image evidence")
    if any(not re.fullmatch(r"sha256:[0-9a-f]{64}", image.get("digest", "")) for image in images):
        raise ValueError(f"{variant}: invalid image digest")
    return report, path


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("expected", type=Path)
    parser.add_argument("variant", choices=("affected", "fixed"))
    args = parser.parse_args()
    verify(args.directory, json.loads(args.expected.read_text()), args.variant)
