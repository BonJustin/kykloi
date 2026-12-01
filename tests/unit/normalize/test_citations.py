"""
Unit tests for kykloi.normalize.citations.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import unittest

from kykloi.normalize.citations import audit_citations
from kykloi.storage.scanner import scan_vault
from tests.conftest import KykloiTestCase


class TestCitationAuditSubsystem(KykloiTestCase):
    """Test suite for vault-level citation audit diagnostics."""

    def test_audit_citations_clean_vault(self):
        """Verifies clean vault audit returning zero diagnostics for valid references."""
        vault_files = {
            "library.bib": (
                "@article{shannon1948,\n"
                "  title = {A Mathematical Theory of Communication}\n"
                "}\n"
                "@book{knuth1984,\n"
                "  title = {The TeXbook}\n"
                "}\n"
            ),
            "20261101000000-clean-note.md": (
                "---\n"
                "title: Clean Note\n"
                "date: 2026-11-01\n"
                "---\n"
                "Referencing Shannon [@shannon1948] and Knuth @knuth1984.\n"
            ),
            "20261102000000-embedded-note.md": (
                "---\n"
                "title: Embedded References Note\n"
                "references:\n"
                "  - id: local_ref_2026\n"
                "    title: Local Manuscript\n"
                "---\n"
                "Anchored to embedded reference [@local_ref_2026].\n"
            ),
        }

        temp_dir, vault_path = self.create_temp_vault(vault_files)
        try:
            scan_result = scan_vault(vault_path)
            diagnostics = audit_citations(scan_result)
            self.assertEqual(diagnostics, [])
        finally:
            temp_dir.cleanup()

    def test_audit_citations_detects_unanchored_and_ambiguous(self):
        """Verifies detection of unanchored citekeys, missing central bibs, and missing custom bibs."""
        # Case 1: Unanchored key against an existing central library
        vault_unanchored = {
            "library.bib": (
                "@article{shannon1948,\n"
                "  title = {A Mathematical Theory of Communication}\n"
                "}\n"
            ),
            "20261103000000-broken-cite.md": (
                "---\n"
                "title: Broken Note\n"
                "date: 2026-11-03\n"
                "---\n"
                "Referencing existing [@shannon1948] and unanchored [@ghost2026].\n"
            ),
        }
        temp_dir1, vault_path1 = self.create_temp_vault(vault_unanchored)
        try:
            scan_result1 = scan_vault(vault_path1)
            diagnostics1 = audit_citations(scan_result1)
            self.assertEqual(len(diagnostics1), 1)
            diag = diagnostics1[0]
            self.assertEqual(diag.citekey, "ghost2026")
            self.assertEqual(diag.line_number, 5)
            self.assertIn("@ghost2026", diag.reason)
            self.assertIn("library.bib", diag.reason)
            self.assertEqual(diag.source_rel_path, "20261103000000-broken-cite.md")
        finally:
            temp_dir1.cleanup()

        # Case 2: Vault has citation keys in text, but no bib file or embedded references exist
        vault_no_bib = {
            "20261104000000-isolated-cite.md": (
                "---\n"
                "title: Isolated Cite Note\n"
                "---\n"
                "Reference to [@missing_bib_key].\n"
            ),
        }
        temp_dir2, vault_path2 = self.create_temp_vault(vault_no_bib)
        try:
            scan_result2 = scan_vault(vault_path2)
            diagnostics2 = audit_citations(scan_result2)
            self.assertEqual(len(diagnostics2), 1)
            diag = diagnostics2[0]
            self.assertEqual(diag.citekey, "missing_bib_key")
            self.assertIn(
                "No bibliography file or embedded references found", diag.reason
            )
        finally:
            temp_dir2.cleanup()

        # Case 3: Note declares custom bibliography in frontmatter that does not exist
        vault_missing_custom = {
            "20261105000000-custom-bib.md": (
                "---\n"
                "title: Custom Bib Note\n"
                "bibliography: non_existent.bib\n"
                "---\n"
                "Reference to [@some_citekey].\n"
            ),
        }
        temp_dir3, vault_path3 = self.create_temp_vault(vault_missing_custom)
        try:
            scan_result3 = scan_vault(vault_path3)
            diagnostics3 = audit_citations(scan_result3)
            # Expect diagnostic for missing custom bibliography
            custom_diag = next(
                (d for d in diagnostics3 if d.citekey == "non_existent.bib"), None
            )
            self.assertIsNotNone(custom_diag)
            assert custom_diag is not None
            self.assertIn(
                "Custom bibliography 'non_existent.bib' declared in frontmatter not found",
                custom_diag.reason,
            )
        finally:
            temp_dir3.cleanup()


if __name__ == "__main__":
    unittest.main()
