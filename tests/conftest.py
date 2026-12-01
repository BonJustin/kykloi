"""Shared test fixtures and base helpers for Kykloi test suites."""

from __future__ import annotations

import tempfile
import unittest
from pathlib import Path


class KykloiTestCase(unittest.TestCase):
    """Base test case providing ephemeral vault creation and helpers."""

    def create_temp_vault(
        self, files: dict[str, str] | None = None
    ) -> tuple[tempfile.TemporaryDirectory, Path]:
        """Creates an ephemeral directory populated with optional synthetic markdown files."""
        temp_dir = tempfile.TemporaryDirectory(prefix="kykloi_vault_")
        vault_path = Path(temp_dir.name).resolve()
        if files:
            for rel_path, content in files.items():
                target_path = vault_path / rel_path
                target_path.parent.mkdir(parents=True, exist_ok=True)
                target_path.write_text(content, encoding="utf-8")
        return temp_dir, vault_path
