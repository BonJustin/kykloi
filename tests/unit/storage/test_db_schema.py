"""
Unit tests for kykloi.storage.db schema initialization and migration.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from kykloi.storage.db import SCHEMA_VERSION, FileRecord, VaultDB


class TestVaultDBSchema(unittest.TestCase):
    """Test suite for SQLite vault database schema creation, indexing, and migration."""

    def setUp(self):
        self.temp_dir = tempfile.TemporaryDirectory(prefix="kykloi_db_test_")
        self.db_path = Path(self.temp_dir.name) / "vault-index.db"
        self.db = VaultDB(self.db_path)

    def tearDown(self):
        self.db.close()
        self.temp_dir.cleanup()

    def test_schema_initialization_tables_and_indices(self):
        """Verifies all required tables and indices are created upon schema initialization."""
        self.db.init_schema()
        conn = self.db.connect()

        # Query all user tables in sqlite_master
        tables = {
            row[0]
            for row in conn.execute(
                "SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%';"
            ).fetchall()
        }
        expected_tables = {
            "meta",
            "files",
            "links",
            "doc_metadata",
            "build_artifacts",
            "mutation_journal",
        }
        self.assertTrue(
            expected_tables.issubset(tables),
            f"Missing tables: {expected_tables - tables}",
        )

        # Query all indices in sqlite_master
        indices = {
            row[0]
            for row in conn.execute(
                "SELECT name FROM sqlite_master WHERE type='index' AND name NOT LIKE 'sqlite_%';"
            ).fetchall()
        }
        expected_indices = {
            "idx_files_canonical",
            "idx_files_stem",
            "idx_files_sha256",
            "idx_files_rel_path",
            "idx_links_target",
            "idx_links_source",
            "idx_links_broken",
            "idx_artifacts_pipeline",
        }
        self.assertTrue(
            expected_indices.issubset(indices),
            f"Missing indices: {expected_indices - indices}",
        )

    def test_schema_version_tracking(self):
        """Verifies schema version is initialized and matches SCHEMA_VERSION."""
        self.db.init_schema()
        schema_ver = self.db.get_meta("schema_version")
        self.assertEqual(schema_ver, SCHEMA_VERSION)
        self.assertEqual(schema_ver, "5.0")

    def test_schema_auto_migration_on_version_bump(self):
        """Verifies that an outdated schema_version triggers a clean drop and rebuild."""
        self.db.init_schema()

        # Seed data in the files table
        dummy_file = FileRecord(
            id=None,
            canonical_filename="legacy.md",
            stem="legacy",
            ext=".md",
            rel_path="notes/legacy.md",
            sha256="abcd1234legacy",
            mtime=1000.0,
            mtime_ns=1000_000_000,
            size=42,
            is_media=False,
            is_secure=False,
        )
        self.db.upsert_file(dummy_file)
        self.assertEqual(len(self.db.get_all_files()), 1)

        # Manually alter schema version to simulate an older version
        self.db.set_meta("schema_version", "4.0")
        self.assertEqual(self.db.get_meta("schema_version"), "4.0")

        # Calling init_schema should detect version mismatch, drop tables, and recreate them
        self.db.init_schema()

        # Schema version should be restored to current SCHEMA_VERSION ("5.0")
        self.assertEqual(self.db.get_meta("schema_version"), SCHEMA_VERSION)

        # Legacy data should have been wiped by the table recreation
        self.assertEqual(len(self.db.get_all_files()), 0)


if __name__ == "__main__":
    unittest.main()
