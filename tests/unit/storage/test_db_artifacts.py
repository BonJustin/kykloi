"""
Unit tests for kykloi.storage.db multi-pipeline build artifact caching.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from kykloi.storage.db import BuildArtifactRecord, VaultDB


class TestVaultDBArtifacts(unittest.TestCase):
    """Test suite for pipeline-isolated incremental build artifacts cache."""

    def setUp(self):
        self.temp_dir = tempfile.TemporaryDirectory(prefix="kykloi_db_artifacts_")
        self.db_path = Path(self.temp_dir.name) / "vault-index.db"
        self.db = VaultDB(self.db_path)
        self.db.init_schema()

    def tearDown(self):
        self.db.close()
        self.temp_dir.cleanup()

    def test_multi_pipeline_artifact_isolation(self):
        """Verifies that identical rel_paths in different pipelines coexist under composite key (pipeline, rel_path)."""
        html_art = BuildArtifactRecord(
            rel_path="index.html",
            src_sha256="sha_html_source",
            artifact_type="html_page",
            pipeline="html",
            global_deps_hash="deps_hash_1",
            built_at=1000.0,
        )
        pdf_art = BuildArtifactRecord(
            rel_path="index.html",
            src_sha256="sha_pdf_source",
            artifact_type="pdf_document",
            pipeline="pdf",
            global_deps_hash="deps_hash_2",
            built_at=2000.0,
        )

        self.db.upsert_artifact(html_art, pipeline="html")
        self.db.upsert_artifact(pdf_art, pipeline="pdf")

        # Query all artifacts for each pipeline
        html_artifacts = self.db.get_all_build_artifacts(pipeline="html")
        pdf_artifacts = self.db.get_all_build_artifacts(pipeline="pdf")

        self.assertEqual(len(html_artifacts), 1)
        self.assertEqual(len(pdf_artifacts), 1)

        self.assertIn("index.html", html_artifacts)
        self.assertIn("index.html", pdf_artifacts)

        # Assert independent contents
        self.assertEqual(html_artifacts["index.html"].src_sha256, "sha_html_source")
        self.assertEqual(html_artifacts["index.html"].artifact_type, "html_page")
        self.assertEqual(pdf_artifacts["index.html"].src_sha256, "sha_pdf_source")
        self.assertEqual(pdf_artifacts["index.html"].artifact_type, "pdf_document")

        # Updating html pipeline artifact does not alter pdf pipeline artifact
        html_art_updated = BuildArtifactRecord(
            rel_path="index.html",
            src_sha256="sha_html_modified",
            artifact_type="html_page",
            pipeline="html",
            global_deps_hash="deps_hash_1_v2",
            built_at=1500.0,
        )
        self.db.upsert_artifact(html_art_updated, pipeline="html")

        pdf_record = self.db.get_artifact_record("index.html", pipeline="pdf")
        self.assertIsNotNone(pdf_record)
        assert pdf_record is not None
        self.assertEqual(pdf_record.src_sha256, "sha_pdf_source")

        html_record = self.db.get_artifact_record("index.html", pipeline="html")
        self.assertIsNotNone(html_record)
        assert html_record is not None
        self.assertEqual(html_record.src_sha256, "sha_html_modified")

    def test_get_artifact_record(self):
        """Verifies querying artifact record by path and pipeline with property aliases."""
        art = BuildArtifactRecord(
            rel_path="pages/about.html",
            src_sha256="about_sha_123",
            artifact_type="html_page",
            pipeline="html",
            global_deps_hash="about_deps_456",
            built_at=3000.0,
        )
        self.db.upsert_artifact(art, pipeline="html")

        # Positive lookup
        rec = self.db.get_artifact_record("pages/about.html", pipeline="html")
        self.assertIsNotNone(rec)
        assert rec is not None
        self.assertEqual(rec.rel_path, "pages/about.html")
        self.assertEqual(rec.src_sha256, "about_sha_123")
        self.assertEqual(rec.global_deps_hash, "about_deps_456")
        self.assertEqual(rec.artifact_type, "html_page")
        self.assertEqual(rec.pipeline, "html")
        self.assertEqual(rec.built_at, 3000.0)

        # Convenience alias properties
        self.assertEqual(rec.target_rel_path, "pages/about.html")
        self.assertEqual(rec.source_sha256, "about_sha_123")
        self.assertEqual(rec.artifact_category, "html_page")

        # Negative lookup: non-existent rel_path
        self.assertIsNone(self.db.get_artifact_record("missing.html", pipeline="html"))

        # Negative lookup: non-matching pipeline
        self.assertIsNone(
            self.db.get_artifact_record("pages/about.html", pipeline="epub")
        )

    def test_prune_and_clear_build_artifacts(self):
        """Verifies pruning stale pipeline artifacts and clearing build states."""
        records = [
            BuildArtifactRecord(
                rel_path="a.html",
                src_sha256="sha_a",
                artifact_type="html",
                pipeline="html",
            ),
            BuildArtifactRecord(
                rel_path="b.html",
                src_sha256="sha_b",
                artifact_type="html",
                pipeline="html",
            ),
            BuildArtifactRecord(
                rel_path="c.html",
                src_sha256="sha_c",
                artifact_type="html",
                pipeline="html",
            ),
        ]
        self.db.upsert_build_artifacts(records, pipeline="html")
        self.assertEqual(len(self.db.get_all_build_artifacts(pipeline="html")), 3)

        # Prune keeping only 'a.html' and 'b.html'
        pruned_count = self.db.prune_build_artifacts(
            {"a.html", "b.html"}, pipeline="html"
        )
        self.assertEqual(pruned_count, 1)

        remaining = self.db.get_all_build_artifacts(pipeline="html")
        self.assertEqual(len(remaining), 2)
        self.assertIn("a.html", remaining)
        self.assertIn("b.html", remaining)
        self.assertNotIn("c.html", remaining)

        # Clear build state
        self.db.clear_build_state(pipeline="html")
        self.assertEqual(len(self.db.get_all_build_artifacts(pipeline="html")), 0)


if __name__ == "__main__":
    unittest.main()
