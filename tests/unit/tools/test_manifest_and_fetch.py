"""
Unit tests for kykloi.tools module exports, fetch_tools, and verify_manifest.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import json
import tempfile
import unittest
from pathlib import Path

from kykloi.tools import (
    ARCHIVES_DIR,
    MANIFEST_PATH,
    compute_sha256,
    detect_host_targets,
    ensure_host_pandoc,
    fetch_binaries,
    verify_manifest_checksums,
)
from kykloi.tools.fetch_tools import (
    detect_host_targets as fetch_detect_targets,
)
from kykloi.tools.verify_manifest import (
    verify_manifest_checksums as verify_checksums_direct,
)


class TestToolsModule(unittest.TestCase):
    """Verifies standard Python imports and behavior of toolchain modules."""

    def test_imports_and_constants(self):
        """Verifies canonical tools module exports expected symbols."""
        self.assertTrue(isinstance(ARCHIVES_DIR, Path))
        self.assertTrue(isinstance(MANIFEST_PATH, Path))
        self.assertTrue(callable(detect_host_targets))
        self.assertTrue(callable(ensure_host_pandoc))
        self.assertTrue(callable(fetch_binaries))
        self.assertTrue(callable(compute_sha256))
        self.assertTrue(callable(verify_manifest_checksums))

    def test_detect_host_targets(self):
        """Verifies detect_host_targets returns non-empty platform identifiers."""
        pandoc_tgt, py_tgt = detect_host_targets()
        self.assertTrue(isinstance(pandoc_tgt, str) and len(pandoc_tgt) > 0)
        self.assertTrue(isinstance(py_tgt, str) and len(py_tgt) > 0)
        self.assertEqual((pandoc_tgt, py_tgt), fetch_detect_targets())

    def test_verify_manifest_checksums(self):
        """Verifies verify_manifest_checksums on a synthetic manifest and archive directory."""
        with tempfile.TemporaryDirectory() as tmp_dir:
            tmp_path = Path(tmp_dir)
            manifest_file = tmp_path / "tools-manifest.json"
            archives_dir = tmp_path / "archives"
            archives_dir.mkdir()

            test_file = archives_dir / "test-archive.tar.gz"
            test_file.write_bytes(b"hello world kykloi")
            expected_hash = compute_sha256(test_file)

            manifest_data = {
                "tools": {
                    "pandoc": {
                        "targets": {
                            "test-target": {
                                "archive": "test-archive.tar.gz",
                                "sha256": expected_hash,
                                "url": "https://example.com/test-archive.tar.gz",
                            }
                        }
                    }
                }
            }
            manifest_file.write_text(json.dumps(manifest_data), encoding="utf-8")

            # Check that validation passes
            result = verify_manifest_checksums(
                manifest_path=manifest_file,
                archives_dir=archives_dir,
                quiet=True,
            )
            self.assertTrue(result)

            # Check direct import
            self.assertTrue(
                verify_checksums_direct(
                    manifest_path=manifest_file,
                    archives_dir=archives_dir,
                    quiet=True,
                )
            )

            # Check that tampering fails validation
            test_file.write_bytes(b"tampered content")
            result_tampered = verify_manifest_checksums(
                manifest_path=manifest_file,
                archives_dir=archives_dir,
                quiet=True,
            )
            self.assertFalse(result_tampered)


if __name__ == "__main__":
    unittest.main()
