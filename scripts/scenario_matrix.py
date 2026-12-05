# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
"""Discover the runnable real-world rehearsal matrix."""

import argparse
import json
from pathlib import Path
import re


def heavy_scenario(folder):
    """Read and check the optional scenario settings."""
    metadata = folder / "scenario.json"
    if not metadata.exists():
        return False
    try:
        options = json.loads(metadata.read_text(encoding="utf-8"))
    except (OSError, ValueError) as error:
        raise ValueError(f"{metadata}: {error}") from error
    if not isinstance(options, dict) or options.keys() - {"heavy"} or not isinstance(options.get("heavy", False), bool):
        raise ValueError(f"{metadata}: use an object with an optional boolean heavy field")
    return options.get("heavy", False)


def discover(root, event):
    """Return the scenario folders and job timeouts for a workflow event."""
    matrix = []
    for folder in sorted(root.iterdir()):
        if folder.name.startswith("_") or folder.is_symlink() or not folder.is_dir():
            continue
        if not re.fullmatch(r"[a-z0-9][a-z0-9._-]*", folder.name):
            raise ValueError(f"{folder}: use lowercase letters, numbers, dots, hyphens, and underscores in scenario names")
        if not (folder / "rehearsal.yaml").is_file():
            raise ValueError(f"{folder}: missing rehearsal.yaml")
        heavy = heavy_scenario(folder)
        if heavy and event != "schedule":
            continue
        matrix.append({"application": folder.name, "timeout": 90 if heavy else 40})
    return matrix


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("event", choices=("schedule", "workflow_dispatch"))
    args = parser.parse_args()
    try:
        print(json.dumps(discover(args.root, args.event), separators=(",", ":")))
    except (OSError, ValueError) as error:
        parser.exit(1, f"{error}\n")


if __name__ == "__main__":
    main()
