# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
"""Tests for exact historical replay classification."""

import json
from pathlib import Path
import tempfile
import unittest

from replay_evidence import verify


class ReplayEvidenceTest(unittest.TestCase):
    def test_require_matching_failure_and_exit_code(self):
        expected = {
            "affected": {"from": "old", "to": "broken", "state": "failed",
                         "exitCode": 1, "phase": "upgrade", "hop": 1,
                         "match": "migration 127 foreign key"},
        }
        path = {"id": "path-0-1", "from": "old", "to": "broken", "state": "failed",
                "failedPhase": "upgrade", "failedHop": 1,
                "phases": [{"images": [{"digest": "sha256:" + "a" * 64}]}]}
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            logs = directory / "path-0-1" / "logs.txt"
            logs.parent.mkdir()
            logs.write_text("migration 127 foreign key")
            (directory / "exit-code.txt").write_text("1\n")
            result = directory / "result.json"
            result.write_text(json.dumps({"paths": [path]}))
            verify(directory, expected, "affected")
            logs.write_text("different migration")
            with self.assertRaisesRegex(ValueError, "expected migration error absent"):
                verify(directory, expected, "affected")
            logs.write_text("migration 127 foreign key")
            (directory / "exit-code.txt").write_text("3\n")
            with self.assertRaisesRegex(ValueError, "unexpected exit code"):
                verify(directory, expected, "affected")

    def test_require_fixed_path_to_pass(self):
        expected = {"fixed": {"from": "old", "to": "fixed", "state": "passed", "exitCode": 0}}
        path = {"id": "path-0-1", "from": "old", "to": "fixed", "state": "passed",
                "phases": [{"images": [{"digest": "sha256:" + "a" * 64}]}]}
        with tempfile.TemporaryDirectory() as temporary:
            directory = Path(temporary)
            (directory / "result.json").write_text(json.dumps({"paths": [path]}))
            (directory / "exit-code.txt").write_text("0\n")
            verify(directory, expected, "fixed")
            path["state"] = "error"
            (directory / "result.json").write_text(json.dumps({"paths": [path]}))
            with self.assertRaisesRegex(ValueError, "unexpected state"):
                verify(directory, expected, "fixed")
