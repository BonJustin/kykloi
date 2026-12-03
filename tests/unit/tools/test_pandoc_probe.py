"""
Unit tests for kykloi.tools.pandoc probing, version parsing, and hash verification.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import hashlib
import subprocess
import tempfile
import unittest
from pathlib import Path
from typing import cast
from unittest.mock import patch

from kykloi.tools.pandoc import (
    MIN_PANDOC_VERSION,
    compute_file_hash,
    probe_pandoc_version,
)


class TestPandocProbe(unittest.TestCase):
    """Test suite for semantic Pandoc version parsing, environment probing, and checksumming."""

    def test_probe_pandoc_version_parser(self):
        """Verifies semantic version parsing across multiple CLI output formats and error conditions."""
        # Standard POSIX stdout with patch levels and feature flags
        with patch("subprocess.run") as mock_run:
            mock_run.return_value = subprocess.CompletedProcess(
                args=["pandoc", "--version"],
                returncode=0,
                stdout="pandoc 3.1.11.1\nFeatures: +server +lua\nScripting engine: Lua 5.4\n",
            )
            self.assertEqual(probe_pandoc_version("pandoc"), (3, 1, 11, 1))

        # Windows executable name (pandoc.exe)
        with patch("subprocess.run") as mock_run:
            mock_run.return_value = subprocess.CompletedProcess(
                args=["pandoc.exe", "--version"],
                returncode=0,
                stdout="pandoc.exe 3.0.0\nFeatures: +lua\n",
            )
            self.assertEqual(probe_pandoc_version("pandoc.exe"), (3, 0, 0))

        # Standard major.minor.patch
        with patch("subprocess.run") as mock_run:
            mock_run.return_value = subprocess.CompletedProcess(
                args=["/usr/bin/pandoc", "--version"],
                returncode=0,
                stdout="pandoc 3.2\n",
            )
            self.assertEqual(probe_pandoc_version("/usr/bin/pandoc"), (3, 2))

        # Non-zero exit code
        with patch("subprocess.run") as mock_run:
            mock_run.return_value = subprocess.CompletedProcess(
                args=["pandoc", "--version"],
                returncode=1,
                stdout="pandoc 3.1.1\n",
            )
            self.assertIsNone(probe_pandoc_version("pandoc"))

        # Missing executable / FileNotFoundError
        with patch("subprocess.run", side_effect=FileNotFoundError("pandoc not found")):
            self.assertIsNone(probe_pandoc_version("nonexistent-pandoc"))

        # Permission denied / OSError
        with patch("subprocess.run", side_effect=PermissionError("Permission denied")):
            self.assertIsNone(probe_pandoc_version("/unexecutable/pandoc"))

        # Process timeout
        with patch(
            "subprocess.run",
            side_effect=subprocess.TimeoutExpired(cmd=["pandoc"], timeout=3),
        ):
            self.assertIsNone(probe_pandoc_version("hung-pandoc"))

        # Unrecognized output format (no version number)
        with patch("subprocess.run") as mock_run:
            mock_run.return_value = subprocess.CompletedProcess(
                args=["pandoc", "--version"],
                returncode=0,
                stdout="Custom wrapper script without pandoc marker\n",
            )
            self.assertIsNone(probe_pandoc_version("custom-wrapper"))

        # Empty output
        with patch("subprocess.run") as mock_run:
            mock_run.return_value = subprocess.CompletedProcess(
                args=["pandoc", "--version"],
                returncode=0,
                stdout="",
            )
            self.assertIsNone(probe_pandoc_version("empty-pandoc"))

    def test_min_pandoc_version_check(self):
        """Verifies semantic version comparison against the minimum supported Pandoc version."""
        self.assertEqual(MIN_PANDOC_VERSION, (3, 11))

        # Valid versions >= (3, 11)
        target_min = cast(tuple[int, ...], MIN_PANDOC_VERSION)
        self.assertTrue(cast(tuple[int, ...], (3, 11)) >= target_min)
        self.assertTrue(cast(tuple[int, ...], (3, 14)) >= target_min)
        self.assertTrue(cast(tuple[int, ...], (4, 0, 0)) >= target_min)

        # Incompatible versions < (3, 11)
        self.assertTrue(cast(tuple[int, ...], (3, 10)) < target_min)
        self.assertTrue(cast(tuple[int, ...], (3, 0, 0)) < target_min)
        self.assertTrue(cast(tuple[int, ...], (3, 0)) < target_min)
        self.assertTrue(cast(tuple[int, ...], (2, 19)) < target_min)
        self.assertTrue(cast(tuple[int, ...], (2, 19, 2)) < target_min)
        self.assertTrue(cast(tuple[int, ...], (2, 9)) < target_min)
        self.assertTrue(cast(tuple[int, ...], (1, 19)) < target_min)

    def test_compute_file_hash(self):
        """Verifies SHA-256 digest calculation on existing files and error handling for missing files."""
        payload = b"Project Kykloi reproducible binary payload test\n" * 1000
        expected_digest = hashlib.sha256(payload).hexdigest()

        with tempfile.NamedTemporaryFile(delete=False) as tmp:
            tmp.write(payload)
            tmp_path = Path(tmp.name)

        try:
            self.assertEqual(compute_file_hash(tmp_path), expected_digest)
        finally:
            tmp_path.unlink(missing_ok=True)

        # Missing file returns empty string
        missing_path = Path("/path/to/nonexistent/file_for_kykloi_test.bin")
        self.assertEqual(compute_file_hash(missing_path), "")


if __name__ == "__main__":
    unittest.main()
