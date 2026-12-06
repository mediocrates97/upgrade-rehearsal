# Copyright The Upgrade Rehearsal Authors
# SPDX-License-Identifier: Apache-2.0
"""Reuse the authenticated API fixture against the replay's local service."""

import sys
from pathlib import Path

fixture_dir = Path(__file__).resolve().parents[2] / "real-world" / "authentik"
sys.path.insert(0, str(fixture_dir))
import fixtures

fixtures.BASE = "http://127.0.0.1:18172/api/v3/"
fixtures.main()
