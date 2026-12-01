"""
Unit tests for kykloi.core.citations.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import unittest

from kykloi.core.citations import (
    audit_citations,
    extract_bibtex_keys,
    extract_citation_keys_with_lines,
    extract_embedded_reference_ids,
)
from kykloi.storage.scanner import scan_vault
from tests.conftest import KykloiTestCase


class TestCitationsSubsystem(KykloiTestCase):
    """Test suite for BibTeX key extraction, citation parsing, and audit diagnostics."""

    def test_extract_bibtex_keys(self):
        """Verifies parsing of standard BibTeX entry types, case-insensitivity, whitespace, and punctuation."""
        bib_content = """
        @article{shannon1948,
            title = {A Mathematical Theory of Communication},
            author = {Shannon, Claude E.},
            journal = {Bell System Technical Journal},
            year = {1948}
        }

        @book{knuth1984,
            title = {The TeXbook},
            author = {Knuth, Donald E.},
            year = {1984}
        }

        @inproceedings{lamport1978,
            title = {Time, Clocks, and the Ordering of Events in a Distributed System},
            author = {Lamport, Leslie},
            booktitle = {Communications of the ACM},
            year = {1978}
        }

        @ARTICLE{upper_article_2020,
            title = {Uppercase Entry Type},
            year = {2020}
        }

        @misc  {  nist_sp800-38d:2007  ,
            title = {Recommendation for Block Cipher Modes of Operation: GCM and GMAC},
            year = {2007}
        }

        @techreport{
            rfc:7519.v1-draft,
            title = {JSON Web Token (JWT)},
            year = {2015}
        }
        """

        temp_dir, vault_path = self.create_temp_vault({"library.bib": bib_content})
        try:
            bib_path = vault_path / "library.bib"
            keys = extract_bibtex_keys(bib_path)

            expected_keys = {
                "shannon1948",
                "knuth1984",
                "lamport1978",
                "upper_article_2020",
                "nist_sp800-38d:2007",
                "rfc:7519.v1-draft",
            }
            self.assertEqual(keys, expected_keys)

            # Test non-existent file returns empty set without raising
            non_existent = vault_path / "missing.bib"
            self.assertEqual(extract_bibtex_keys(non_existent), set())
        finally:
            temp_dir.cleanup()

    def test_extract_citation_keys_with_lines(self):
        """Verifies extraction of citation keys with 1-based line numbers, code masking, and email exclusion."""
        markdown_text = (
            "# Introduction to Distributed Notes\n"  # line 1
            "\n"  # line 2
            "Foundational entropy principles are described in [@shannon1948].\n"  # line 3
            "For inquiries, contact user@example.com or admin@internal.net.\n"  # line 4
            "\n"  # line 5
            "Later extended by @lamport1978 in classic distributed theory.\n"  # line 6
            "Do not parse inline code `[@fake_inline_cite]` or `user@domain`.\n"  # line 7
            "```python\n"  # line 8
            "# In code fence: [@fake_fence_key] or @another_fake\n"  # line 9
            "code_var = '@ignored_key'\n"  # line 10
            "```\n"  # line 11
            "Author suppression syntax [-@knuth1984] should also be recognized.\n"  # line 12
            "Punctuation handling: [@nist_sp800-38d:2007]. And inline @rfc:7519;\n"  # line 13
            "~~~\n"  # line 14
            "Tilde fenced code [@fake_tilde]\n"  # line 15
            "~~~\n"  # line 16
            "Final remark referencing [@final_ref].\n"  # line 17
        )

        extracted = extract_citation_keys_with_lines(markdown_text)

        expected = [
            ("shannon1948", 3),
            ("lamport1978", 6),
            ("knuth1984", 12),
            ("nist_sp800-38d:2007", 13),
            ("rfc:7519", 13),
            ("final_ref", 17),
        ]
        self.assertEqual(extracted, expected)

    def test_extract_embedded_reference_ids(self):
        """Verifies extraction of reference IDs declared in YAML frontmatter references list."""
        # Structured dictionary entries
        content_structured = (
            "---\n"
            "title: Embedded Refs Note\n"
            "references:\n"
            "  - id: ref_alpha_1\n"
            "    title: Alpha Reference Document\n"
            "  - id: ref_beta_2\n"
            "    title: Beta Reference Document\n"
            "---\n"
            "Body referencing [@ref_alpha_1] and [@ref_beta_2].\n"
        )
        self.assertEqual(
            extract_embedded_reference_ids(content_structured),
            {"ref_alpha_1", "ref_beta_2"},
        )

        # String list / fallback scalar entries
        content_strings = (
            "---\n"
            "title: String References\n"
            "references:\n"
            "  - id: ref_gamma_3\n"
            "  - id: 'ref_delta_4'\n"
            '  - id: "ref_epsilon_5"\n'
            "---\n"
            "Body content.\n"
        )
        self.assertEqual(
            extract_embedded_reference_ids(content_strings),
            {"ref_gamma_3", "ref_delta_4", "ref_epsilon_5"},
        )

        # Content without references block
        content_none = (
            "---\n"
            "title: No References\n"
            "keywords: [test, plain]\n"
            "---\n"
            "Body without embedded citations.\n"
        )
        self.assertEqual(extract_embedded_reference_ids(content_none), set())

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
