# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0

from pathlib import Path
import tempfile
import unittest

from proof_pages import classify, prepare_report, gitea_backend_summary


class ProofPagesTest(unittest.TestCase):
    def test_gitea_backend_counts(self):
        report = {"paths": [{"variant": backend, "state": "passed"}
                            for backend in ("sqlite", "postgres", "mariadb")
                            for _ in range(7)]}
        summary = gitea_backend_summary(report)
        self.assertIn("postgres: 7 passed", summary)
        report["paths"].pop()
        with self.assertRaisesRegex(ValueError, "expected 7 paths"):
            gitea_backend_summary(report)

    def test_require_application_guard_for_documented_classification(self):
        path = dict(id="path-0-2", state="failed", failedPhase="upgrade",
                    failedHop=1, **{"from": "32.0.15", "to": "34.0.6"})
        with tempfile.TemporaryDirectory() as directory:
            result_dir = Path(directory)
            bundle = result_dir / path["id"]
            bundle.mkdir()
            logs = bundle / "logs.txt"
            logs.write_text("unrelated application startup error")
            with self.assertRaisesRegex(ValueError, "unclassified path"):
                classify("known-answers", "nextcloud", "direct", path, result_dir)
            logs.write_text("It is only possible to upgrade one major version at a time.")
            classification = classify("known-answers", "nextcloud", "direct", path, result_dir)
            self.assertIn("This path did not pass in this scenario.", classification)
            self.assertIn("documented requirement rediscovered", classification)
            path["state"] = "error"
            with self.assertRaisesRegex(ValueError, "unclassified path"):
                classify("known-answers", "nextcloud", "direct", path, result_dir)

    def test_keep_image_evidence_but_strip_diagnostics(self):
        digest = "sha256:" + "a" * 64
        image = {"name": "demo", "tag": "1", "digest": digest}
        step = {"message": "private step message", "output": "private output"}
        phase = {"images": [image], "steps": [step]}
        path = {"state": "passed", "phases": [phase], "bundle": "private bundle"}
        counts, images = prepare_report({"paths": [path]}, "real-world", "gitea", "", Path("."))
        self.assertEqual(counts, {"passed": 1})
        self.assertEqual(images, [f"demo:1@{digest}"])
        self.assertEqual(path, {"state": "passed", "phases": [{"images": [image], "steps": [{}]}]})
        phase["imageError"] = "private error"
        with self.assertRaisesRegex(ValueError, "incomplete image evidence"):
            prepare_report({"paths": [path]}, "real-world", "gitea", "", Path("."))
        image["digest"] = ""
        with self.assertRaisesRegex(ValueError, "missing image digest"):
            prepare_report({"paths": [path]}, "real-world", "gitea", "", Path("."))
