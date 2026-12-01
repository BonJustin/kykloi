"""
Unit tests for kykloi.storage.db file ledger, link graph, and doc metadata.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from kykloi.storage.db import (
    DocMetadataRecord,
    FileRecord,
    LinkRecord,
    VaultDB,
)


class TestVaultDBLedger(unittest.TestCase):
    """Test suite for SQLite vault file registry, link relationships, and document metadata."""

    def setUp(self):
        self.temp_dir = tempfile.TemporaryDirectory(prefix="kykloi_db_ledger_")
        self.db_path = Path(self.temp_dir.name) / "vault-index.db"
        self.db = VaultDB(self.db_path)
        self.db.init_schema()

    def tearDown(self):
        self.db.close()
        self.temp_dir.cleanup()

    def test_file_record_upsert_and_conflict(self):
        """Verifies upserting file records, updating existing records, and conflict resolution."""
        initial_record = FileRecord(
            id=None,
            canonical_filename="20260101-note.md",
            stem="20260101-note",
            ext=".md",
            rel_path="notes/20260101-note.md",
            sha256="hash_initial_12345",
            mtime=1700000000.0,
            mtime_ns=1700000000000000000,
            size=1024,
            is_media=False,
            is_secure=False,
        )
        self.db.upsert_file(initial_record)

        # Query back and verify insertion
        files = self.db.get_all_files()
        self.assertEqual(len(files), 1)
        self.assertIn("notes/20260101-note.md", files)
        stored = files["notes/20260101-note.md"]
        self.assertEqual(stored.canonical_filename, "20260101-note.md")
        self.assertEqual(stored.sha256, "hash_initial_12345")
        self.assertEqual(stored.mtime, 1700000000.0)
        self.assertEqual(stored.size, 1024)

        # Lookup helpers
        by_canon = self.db.get_file_by_canonical("20260101-note.md")
        self.assertIsNotNone(by_canon)
        assert by_canon is not None
        self.assertEqual(by_canon.rel_path, "notes/20260101-note.md")

        by_path = self.db.get_file_by_path("notes/20260101-note.md")
        self.assertIsNotNone(by_path)
        assert by_path is not None
        self.assertEqual(by_path.canonical_filename, "20260101-note.md")

        by_hash = self.db.get_file_by_hash("hash_initial_12345")
        self.assertEqual(len(by_hash), 1)

        # Verify stat-cache hit
        self.assertTrue(
            self.db.is_stat_cache_hit(
                "notes/20260101-note.md", 1700000000000000000, 1024
            )
        )
        self.assertFalse(
            self.db.is_stat_cache_hit(
                "notes/20260101-note.md", 1700000000000000000, 999
            )
        )

        # Upsert modified record (new sha256, new mtime, new size)
        updated_record = FileRecord(
            id=None,
            canonical_filename="20260101-note.md",
            stem="20260101-note",
            ext=".md",
            rel_path="notes/20260101-note.md",
            sha256="hash_updated_67890",
            mtime=1700000500.0,
            mtime_ns=1700000500000000000,
            size=2048,
            is_media=False,
            is_secure=False,
        )
        self.db.upsert_file(updated_record)

        # Verify record updates in place without row duplication
        files_after = self.db.get_all_files()
        self.assertEqual(len(files_after), 1)
        updated_stored = files_after["notes/20260101-note.md"]
        self.assertEqual(updated_stored.sha256, "hash_updated_67890")
        self.assertEqual(updated_stored.mtime, 1700000500.0)
        self.assertEqual(updated_stored.size, 2048)

    def test_link_records_cascade_delete(self):
        """Verifies foreign key cascade deletion for document links when parent file is removed."""
        # Insert parent source file record
        source_file = FileRecord(
            id=None,
            canonical_filename="source.md",
            stem="source",
            ext=".md",
            rel_path="source.md",
            sha256="sha_source_111",
            mtime=100.0,
            mtime_ns=100_000_000,
            size=50,
            is_media=False,
            is_secure=False,
        )
        self.db.upsert_file(source_file)

        # Insert outgoing link from source.md to target.md
        link = LinkRecord(
            source_canonical="source.md",
            target_canonical="target.md",
            raw_target="[[target]]",
            line_number=5,
            target_rel_path="target.md",
            start_char=10,
            end_char=22,
            is_image=False,
            is_broken=False,
        )
        self.db.replace_document_links("source.md", [link])

        # Verify link is indexed and retrievable
        outgoing = self.db.get_outgoing_links("source.md")
        self.assertEqual(len(outgoing), 1)
        self.assertEqual(outgoing[0].target_canonical, "target.md")
        self.assertEqual(outgoing[0].line_number, 5)

        referencing = self.db.get_referencing_links("target.md")
        self.assertEqual(len(referencing), 1)
        self.assertEqual(referencing[0].source_canonical, "source.md")

        all_links = self.db.get_all_links()
        self.assertEqual(len(all_links), 1)

        # Delete source.md from files table
        self.db.delete_file_by_canonical("source.md")

        # Verify foreign key ON DELETE CASCADE removed the link records
        self.assertEqual(self.db.get_outgoing_links("source.md"), [])
        self.assertEqual(self.db.get_referencing_links("target.md"), [])
        self.assertEqual(self.db.get_all_links(), [])

    def test_doc_metadata_upsert_and_retrieval(self):
        """Verifies batch upsert and retrieval of document frontmatter metadata."""
        # Foreign key constraint requires parent records in files table
        files_batch = [
            FileRecord(
                id=None,
                canonical_filename="doc1.md",
                stem="doc1",
                ext=".md",
                rel_path="docs/doc1.md",
                sha256="sha_doc1",
                mtime=10.0,
                mtime_ns=10_000_000,
                size=100,
                is_media=False,
                is_secure=False,
            ),
            FileRecord(
                id=None,
                canonical_filename="doc2.md",
                stem="doc2",
                ext=".md",
                rel_path="docs/doc2.md",
                sha256="sha_doc2",
                mtime=20.0,
                mtime_ns=20_000_000,
                size=200,
                is_media=False,
                is_secure=False,
            ),
        ]
        self.db.upsert_files_batch(files_batch)

        # Batch insert metadata records
        meta1 = DocMetadataRecord(
            canonical_filename="doc1.md",
            title="First Document",
            date_edtf="2026-01-15",
            keywords="quantum, computing",
            has_citations=True,
        )
        meta2 = DocMetadataRecord(
            canonical_filename="doc2.md",
            title="Second Document",
            date_edtf="2026-02-20",
            keywords="relativity, physics",
            has_citations=False,
        )
        self.db.upsert_doc_metadata_batch([meta1, meta2])

        # Retrieve and verify all doc metadata
        all_meta = self.db.get_all_doc_metadata()
        self.assertEqual(len(all_meta), 2)
        self.assertIn("doc1.md", all_meta)
        self.assertIn("doc2.md", all_meta)

        self.assertEqual(all_meta["doc1.md"].title, "First Document")
        self.assertEqual(all_meta["doc1.md"].date_edtf, "2026-01-15")
        self.assertEqual(all_meta["doc1.md"].keywords, "quantum, computing")
        self.assertTrue(all_meta["doc1.md"].has_citations)

        self.assertEqual(all_meta["doc2.md"].title, "Second Document")
        self.assertFalse(all_meta["doc2.md"].has_citations)

        # Single record retrieval
        single_meta = self.db.get_doc_metadata("doc1.md")
        self.assertIsNotNone(single_meta)
        assert single_meta is not None
        self.assertEqual(single_meta.title, "First Document")

        # Test upsert update in place
        meta1_updated = DocMetadataRecord(
            canonical_filename="doc1.md",
            title="First Document (Revised)",
            date_edtf="2026-03-01",
            keywords="quantum, cryptography",
            has_citations=False,
        )
        self.db.upsert_doc_metadata(meta1_updated)

        updated_single = self.db.get_doc_metadata("doc1.md")
        self.assertIsNotNone(updated_single)
        assert updated_single is not None
        self.assertEqual(updated_single.title, "First Document (Revised)")
        self.assertEqual(updated_single.date_edtf, "2026-03-01")
        self.assertFalse(updated_single.has_citations)

        # Verify cascade deletion on doc_metadata when file record is removed
        self.db.delete_file_by_canonical("doc1.md")
        self.assertIsNone(self.db.get_doc_metadata("doc1.md"))


if __name__ == "__main__":
    unittest.main()
