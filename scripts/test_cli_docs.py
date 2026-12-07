# Copyright 2026 Upgrade Rehearsal contributors
# SPDX-License-Identifier: Apache-2.0
"""Keep the command reference in sync with the CLI help."""

import subprocess
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent


class CLIDocsTest(unittest.TestCase):
    def test_reference_matches_help(self):
        subprocess.run([sys.executable, "scripts/generate_cli_docs.py", "--check"],
                       cwd=ROOT, check=True)


if __name__ == "__main__":
    unittest.main()
