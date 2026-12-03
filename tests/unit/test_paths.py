"""
Unit tests for kykloi.paths path resolution and purge_ephemeral_runtimes.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from kykloi.paths import (
    CONFIG_PATH,
    CONTENT_DIR,
    DIST_DIR,
    PACKAGE_DIR,
    PROJECT_ROOT,
    purge_ephemeral_runtimes,
)


class TestPaths(unittest.TestCase):
    """Verifies path constants and cache purge utility."""

    def test_path_constants_exist(self):
        self.assertTrue(isinstance(PROJECT_ROOT, Path))
        self.assertTrue(isinstance(PACKAGE_DIR, Path))
        self.assertTrue(isinstance(CONTENT_DIR, Path))
        self.assertTrue(isinstance(DIST_DIR, Path))
        self.assertTrue(isinstance(CONFIG_PATH, Path))

    def test_purge_ephemeral_runtimes(self):
        with tempfile.TemporaryDirectory() as tmp_dir:
            test_cache = Path(tmp_dir) / "kykloi"
            test_cache.mkdir(parents=True)
            dummy_file = test_cache / "cached_binary.bin"
            dummy_file.write_bytes(b"dummy")

            with (
                patch("kykloi.paths.Path.home", return_value=Path(tmp_dir)),
                patch.dict(
                    "os.environ",
                    {
                        "XDG_CACHE_HOME": tmp_dir,
                        "TEMP": tmp_dir,
                        "LOCALAPPDATA": tmp_dir,
                    },
                ),
            ):
                purged = purge_ephemeral_runtimes()
                self.assertIn(str(test_cache), purged)
                self.assertFalse(test_cache.exists())


if __name__ == "__main__":
    unittest.main()
