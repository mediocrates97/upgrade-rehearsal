# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
"""Tests for scenario discovery and schedule-only heavy scenarios."""

from pathlib import Path
import tempfile
import unittest

from scenario_matrix import discover


class ScenarioMatrixTest(unittest.TestCase):
    def test_scheduled_matrix_adds_heavy_scenarios_and_skips_templates(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / "_template").mkdir()
            (root / "README.md").touch()
            for name in ("normal", "big"):
                (root / name).mkdir()
                (root / name / "rehearsal.yaml").touch()
            (root / "big" / "scenario.json").write_text('{"heavy": true}', encoding="utf-8")
            normal = {"application": "normal", "timeout": 40}
            self.assertEqual(discover(root, "workflow_dispatch"), [normal])
            self.assertEqual(discover(root, "schedule"), [
                {"application": "big", "timeout": 90}, normal,
            ])

    def test_invalid_metadata_fails_instead_of_running_as_normal(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            scenario = root / "app"
            scenario.mkdir()
            (scenario / "rehearsal.yaml").touch()
            (scenario / "scenario.json").write_text('{"heavy": "true"}', encoding="utf-8")
            with self.assertRaisesRegex(ValueError, "optional boolean heavy"):
                discover(root, "workflow_dispatch")
