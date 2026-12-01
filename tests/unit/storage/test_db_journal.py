"""
Unit tests for kykloi.storage.db mutation journal and transactional stage lifecycle.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import sqlite3
import tempfile
import unittest
from pathlib import Path

from kykloi.storage.db import VaultDB


class TestVaultDBJournal(unittest.TestCase):
    """Test suite for mutation journal lifecycle, stage transitions, and pruning."""

    def setUp(self):
        self.temp_dir = tempfile.TemporaryDirectory(prefix="kykloi_db_journal_")
        self.db_path = Path(self.temp_dir.name) / "vault-index.db"
        self.db = VaultDB(self.db_path)
        self.db.init_schema()

    def tearDown(self):
        self.db.close()
        self.temp_dir.cleanup()

    def test_record_journal_lifecycle(self):
        """Verifies recording, stage transitioning, and completing a mutation journal lifecycle."""
        # 1. Record a new journal entry with stage='STAGED'
        journal_id = self.db.record_journal(
            session_id="sess-refactor-001",
            stage="STAGED",
            file_renames_json='[{"from": "old.md", "to": "new.md"}]',
            content_patches_json='[{"path": "new.md", "diff": "..."}]',
            created_at="2026-11-30T12:00:00Z",
        )
        self.assertGreater(journal_id, 0)

        # Asserts get_uncommitted_journal() returns the active record
        journal = self.db.get_uncommitted_journal()
        self.assertIsNotNone(journal)
        assert journal is not None
        self.assertEqual(journal.id, journal_id)
        self.assertEqual(journal.session_id, "sess-refactor-001")
        self.assertEqual(journal.stage, "STAGED")
        self.assertEqual(
            journal.file_renames_json, '[{"from": "old.md", "to": "new.md"}]'
        )
        self.assertEqual(
            journal.content_patches_json, '[{"path": "new.md", "diff": "..."}]'
        )
        self.assertEqual(journal.created_at, "2026-11-30T12:00:00Z")

        # 2. Transition stage to 'RENAMED'
        self.db.update_journal_stage(journal_id, "RENAMED")
        journal = self.db.get_uncommitted_journal()
        self.assertIsNotNone(journal)
        assert journal is not None
        self.assertEqual(journal.stage, "RENAMED")

        # 3. Transition stage to 'PATCHED'
        self.db.update_journal_stage(journal_id, "PATCHED")
        journal = self.db.get_uncommitted_journal()
        self.assertIsNotNone(journal)
        assert journal is not None
        self.assertEqual(journal.stage, "PATCHED")

        # 4. Transition stage to 'COMMITTED'
        self.db.update_journal_stage(journal_id, "COMMITTED")

        # Asserts get_uncommitted_journal() returns None once committed
        self.assertIsNone(self.db.get_uncommitted_journal())

    def test_clear_committed_journals(self):
        """Verifies pruning removes only COMMITTED rows while leaving active staged journals untouched."""
        # Insert two committed journals
        self.db.record_journal(
            session_id="sess-committed-1",
            stage="COMMITTED",
            file_renames_json="[]",
            content_patches_json="[]",
            created_at="2026-11-30T10:00:00Z",
        )
        self.db.record_journal(
            session_id="sess-committed-2",
            stage="COMMITTED",
            file_renames_json="[]",
            content_patches_json="[]",
            created_at="2026-11-30T11:00:00Z",
        )

        # Insert one active staged journal
        active_id = self.db.record_journal(
            session_id="sess-active-3",
            stage="STAGED",
            file_renames_json='[{"from": "a.md", "to": "b.md"}]',
            content_patches_json="[]",
            created_at="2026-11-30T12:00:00Z",
        )

        # Verify all 3 rows exist in database
        conn = self.db.connect()
        total_count = conn.execute("SELECT count(*) FROM mutation_journal;").fetchone()[
            0
        ]
        self.assertEqual(total_count, 3)

        # Clear committed journals
        self.db.clear_committed_journals()

        # Only the active journal should remain
        remaining_count = conn.execute(
            "SELECT count(*) FROM mutation_journal;"
        ).fetchone()[0]
        self.assertEqual(remaining_count, 1)

        uncommitted = self.db.get_uncommitted_journal()
        self.assertIsNotNone(uncommitted)
        assert uncommitted is not None
        self.assertEqual(uncommitted.id, active_id)
        self.assertEqual(uncommitted.session_id, "sess-active-3")
        self.assertEqual(uncommitted.stage, "STAGED")

    def test_journal_stage_check_constraint(self):
        """Verifies database CHECK constraint enforces valid stages."""
        with self.assertRaises(sqlite3.IntegrityError):
            self.db.record_journal(
                session_id="sess-invalid",
                stage="INVALID_STAGE",
                file_renames_json="[]",
                content_patches_json="[]",
                created_at="2026-11-30T12:00:00Z",
            )


if __name__ == "__main__":
    unittest.main()
