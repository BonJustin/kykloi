"""
Unit tests for kykloi.core.citations.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import unittest

from kykloi.core.citations import (
    extract_bibtex_keys,
    extract_citation_keys_with_lines,
    extract_embedded_reference_ids,
)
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

    def test_backwards_compatible_audit_citations_access(self):
        """Verifies that audit_citations in kykloi.core.citations emits a deprecation warning and delegates."""
        import warnings
        from unittest.mock import MagicMock

        import kykloi.core.citations as core_cites

        mock_scan = MagicMock(files=[])
        with warnings.catch_warnings(record=True) as recorded_warnings:
            warnings.simplefilter("always")
            res = core_cites.audit_citations(mock_scan)
            self.assertEqual(res, [])
            self.assertTrue(
                any(
                    issubclass(w.category, DeprecationWarning)
                    for w in recorded_warnings
                )
            )


if __name__ == "__main__":
    unittest.main()
