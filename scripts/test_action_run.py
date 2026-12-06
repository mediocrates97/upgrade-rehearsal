# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
"""Tests for the action's argument boundary and result outputs."""

import unittest
import os
from pathlib import Path
import tempfile
from unittest import mock

from action_run import command, counts, main


class ActionRunTest(unittest.TestCase):
    def test_extra_arguments_are_separate_argv_items(self):
        argv = command("/bin/rehearse", "rehearsal.yaml", "/tmp/out", "json,html",
                       '--path "path with spaces" --fail-fast')
        self.assertEqual(argv, ["/bin/rehearse", "run", "--path", "path with spaces",
                                "--fail-fast", "-f", "rehearsal.yaml", "--out",
                                "/tmp/out", "--format", "json,html"])

    def test_counts_only_terminal_states(self):
        result = {"paths": [{"state": state} for state in
                            ["passed", "failed", "error", "skipped", "passed"]]}
        self.assertEqual(counts(result), {"passed": 2, "failed": 1, "errored": 1})

    def test_candidate_is_a_separate_argument(self):
        argv = command("/bin/rehearse", "rehearsal.yaml", "/tmp/out", "json",
                       "", "nightly build")
        self.assertEqual(argv[-2:], ["--candidate", "nightly build"])

    def test_failed_rehearsal_keeps_exit_code_and_publishes_result(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            binary = root / "rehearse"
            binary.write_text("""#!/usr/bin/env python3
import json
import pathlib
import sys
if sys.argv[1] == 'run':
    out = pathlib.Path(sys.argv[sys.argv.index('--out') + 1])
    out.mkdir(parents=True)
    (out / 'result.json').write_text(json.dumps({'paths': [
        {'state': 'failed'}, {'state': 'passed'}]}))
    sys.exit(1)
if sys.argv[1] == 'report':
    print('| from | result |')
""", encoding="utf-8")
            binary.chmod(0o700)
            outputs = root / "outputs"
            summary = root / "job-summary"
            environment = {
                "GITHUB_WORKSPACE": str(root), "GITHUB_OUTPUT": str(outputs),
                "GITHUB_STEP_SUMMARY": str(summary), "ACTION_BINARY": str(binary),
                "ACTION_MANIFEST": "rehearsal.yaml", "ACTION_WORKING_DIRECTORY": ".",
                "ACTION_FORMATS": "json,html,junit", "ACTION_OUT": "reports",
                "ACTION_ARGS": "--fail-fast",
            }
            with mock.patch.dict(os.environ, environment):
                self.assertEqual(main(), 1)
            self.assertIn("failed=1", outputs.read_text(encoding="utf-8"))
            self.assertIn("passed=1", outputs.read_text(encoding="utf-8"))
            self.assertIn("exit-code=1", outputs.read_text(encoding="utf-8"))
            self.assertEqual(summary.read_text(encoding="utf-8"), "| from | result |\n")

    def test_bad_summary_does_not_replace_run_exit_code(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            binary = root / "rehearse"
            binary.write_text("""#!/usr/bin/env python3
import pathlib
import sys
out = pathlib.Path(sys.argv[sys.argv.index('--out') + 1])
out.mkdir(parents=True)
(out / 'result.json').write_text('{bad json')
sys.exit(2)
""", encoding="utf-8")
            binary.chmod(0o700)
            environment = {
                "GITHUB_WORKSPACE": str(root), "GITHUB_OUTPUT": str(root / "outputs"),
                "GITHUB_STEP_SUMMARY": str(root / "job-summary"),
                "ACTION_BINARY": str(binary), "ACTION_MANIFEST": "rehearsal.yaml",
                "ACTION_WORKING_DIRECTORY": ".", "ACTION_FORMATS": "json,html,junit",
                "ACTION_OUT": "reports", "ACTION_ARGS": "",
            }
            with mock.patch.dict(os.environ, environment):
                self.assertEqual(main(), 2)

    def test_early_failure_does_not_publish_a_previous_run(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            reports = root / "reports"
            reports.mkdir()
            stale = '{"paths":[{"state":"passed"}]}'
            result = reports / "result.json"
            result.write_text(stale, encoding="utf-8")
            binary = root / "rehearse"
            binary.write_text("""#!/usr/bin/env python3
import sys
if sys.argv[1] == 'report':
    print('stale summary')
    sys.exit(0)
sys.exit(2)
""", encoding="utf-8")
            binary.chmod(0o700)
            outputs = root / "outputs"
            summary = root / "job-summary"
            environment = {
                "GITHUB_WORKSPACE": str(root), "GITHUB_OUTPUT": str(outputs),
                "GITHUB_STEP_SUMMARY": str(summary), "ACTION_BINARY": str(binary),
                "ACTION_MANIFEST": "invalid.yaml", "ACTION_WORKING_DIRECTORY": ".",
                "ACTION_FORMATS": "json,html,junit", "ACTION_OUT": "reports",
                "ACTION_ARGS": "",
            }
            with mock.patch.dict(os.environ, environment):
                self.assertEqual(main(), 2)
            published = outputs.read_text(encoding="utf-8")
            self.assertIn("passed=0\n", published)
            self.assertNotIn("result-path=", published)
            self.assertFalse(summary.exists())
            self.assertEqual(result.read_text(encoding="utf-8"), stale)


if __name__ == "__main__":
    unittest.main()
