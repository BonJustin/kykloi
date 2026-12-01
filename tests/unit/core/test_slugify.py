"""
Unit tests for kykloi.core.slugify.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import unittest

from kykloi.core.slugify import (
    is_valid_stem,
    sanitize_path_segments,
    slugify_stem,
)


class TestSlugifyAndSanitization(unittest.TestCase):
    """Test suite for deterministic slugification, UID validation, and POSIX path sanitization."""

    def test_is_valid_stem(self):
        """Verifies validation rules for canonical filename stems and archival UIDs."""
        # Valid stems
        valid_samples = [
            "20261116170353-sample-intro",
            "doc-123",
            "my_note-1",
            "simple",
            "a",
            "0",
            "note-with-hyphens-and_underscores",
            "a" * 255,  # Exactly 255 chars
        ]
        for stem in valid_samples:
            with self.subTest(stem=stem):
                self.assertTrue(is_valid_stem(stem), f"Expected '{stem}' to be valid")

        # Invalid stems
        invalid_samples = [
            # Reserved stems (endpoint collision)
            "index",
            "Index",
            "INDEX",
            # Starts with uppercase or contains uppercase
            "Leading-Capital",
            "doc-With-Upper",
            "ALLCAPS",
            # Starts with non-alphanumeric (hyphen or underscore)
            "-leading-dash",
            "_leading_underscore",
            # Empty or whitespace
            "",
            # Length exceeding 255 characters
            "a" * 256,
            # Forbidden characters and whitespace
            "stem with spaces",
            "bad:colon",
            "path/separator",
            "file.md",
            "quest?mark",
            "null\x00byte",
            "special#tag",
        ]
        for stem in invalid_samples:
            with self.subTest(stem=stem):
                self.assertFalse(
                    is_valid_stem(stem), f"Expected '{stem}' to be invalid"
                )

    def test_slugify_stem_transformation(self):
        """Verifies transformation of arbitrary strings into normalized, canonical stems."""
        # 1. Unicode normalization and lowercasing
        self.assertEqual(slugify_stem("Café & Résumé"), "cafe-resume")
        self.assertEqual(slugify_stem("Übungs-Blätter"), "ubungs-blatter")
        self.assertEqual(slugify_stem("UPPERCASE-STEM"), "uppercase-stem")
        self.assertEqual(slugify_stem("Mixed Case & Spaces"), "mixed-case-spaces")

        # 2. Strips forbidden characters (< > : " / \ | ? * \x00-\x1f)
        forbidden_raw = "test<1>2:3/4\\5|6?7*8\x009\x1f0"
        self.assertEqual(slugify_stem(forbidden_raw), "test1234567890")
        self.assertEqual(
            slugify_stem(
                'note<1>: "title" / path \\ sub | stem ? quest * star \x00 null \x1f unit'
            ),
            "note1-title-path-sub-stem-quest-star-null-unit",
        )

        # 3. Collapses runs of hyphens and underscores
        self.assertEqual(slugify_stem("hello---world__test"), "hello-world_test")
        self.assertEqual(slugify_stem("multiple----dashes"), "multiple-dashes")
        self.assertEqual(
            slugify_stem("multiple____underscores"), "multiple_underscores"
        )
        self.assertEqual(slugify_stem("mix--__--test"), "mix-_-test")

        # 4. Trims leading/trailing hyphens and underscores
        self.assertEqual(slugify_stem("-leading-dash"), "leading-dash")
        self.assertEqual(slugify_stem("trailing-dash-"), "trailing-dash")
        self.assertEqual(slugify_stem("___double_under___"), "double_under")
        self.assertEqual(slugify_stem("-___mixed_boundary___-"), "mixed_boundary")

        # 5. Ensures stem starts with [a-z0-9] and produces valid UID
        stem_samples = [
            "20261116170353-sample-intro",
            "doc-123",
            "my_note-1",
            "!special-note",
            "@#$%-leading-punctuation",
            "123-starting-with-digit",
        ]
        for sample in stem_samples:
            slug = slugify_stem(sample)
            self.assertTrue(
                slug[0].isalnum(), f"Expected '{slug}' to start with alphanumeric"
            )
            self.assertTrue(
                is_valid_stem(slug), f"Expected '{slug}' to be a valid stem"
            )

        # 6. Reconciles reserved stems (e.g., 'index' -> 'index-note')
        self.assertEqual(slugify_stem("index"), "index-note")
        self.assertEqual(slugify_stem("Index"), "index-note")
        self.assertEqual(slugify_stem("INDEX"), "index-note")

        # 7. Fallback for empty or whitespace/symbol-only strings
        self.assertEqual(slugify_stem(""), "untitled")
        self.assertEqual(slugify_stem("   "), "untitled")
        self.assertEqual(slugify_stem("---"), "untitled")
        self.assertEqual(slugify_stem("???"), "untitled")
        self.assertEqual(slugify_stem("", default_fallback="custom-doc"), "custom-doc")
        self.assertEqual(slugify_stem("###", default_fallback="doc-empty"), "doc-empty")

        # 8. Truncation to 255 characters
        long_stem = "a" * 300
        slugified_long = slugify_stem(long_stem)
        self.assertEqual(len(slugified_long), 255)
        self.assertTrue(is_valid_stem(slugified_long))

    def test_sanitize_path_segments(self):
        """Verifies multi-segment relative path sanitization and extension preservation."""
        # Standard specification test case
        self.assertEqual(
            sanitize_path_segments("My Vault/Topic Area/Calculation Note.MD"),
            "my-vault/topic-area/calculation-note.md",
        )

        # Single file at root
        self.assertEqual(sanitize_path_segments("DOCUMENT.MD"), "document.md")
        self.assertEqual(
            sanitize_path_segments("Simple Note.markdown"), "simple-note.markdown"
        )

        # Nested paths with multiple levels
        self.assertEqual(
            sanitize_path_segments("Deep/Nested/Folder/Structure/Note Title.txt"),
            "deep/nested/folder/structure/note-title.txt",
        )

        # Path with leading './' and redundant separators
        self.assertEqual(
            sanitize_path_segments("./Notes/Topic/Note.md"),
            "notes/topic/note.md",
        )

        # Path with reserved stem as directory or file
        self.assertEqual(
            sanitize_path_segments("Vault/Index/Intro.md"),
            "vault/index-note/intro.md",
        )
        self.assertEqual(
            sanitize_path_segments("Vault/Notes/index.md"),
            "vault/notes/index-note.md",
        )

        # Path with accents and symbols in directories and filename
        self.assertEqual(
            sanitize_path_segments("Café Notes/Résumé Review/Jean-Luc.MD"),
            "cafe-notes/resume-review/jean-luc.md",
        )

        # File without extension
        self.assertEqual(
            sanitize_path_segments("My Folder/No Extension"),
            "my-folder/no-extension",
        )


if __name__ == "__main__":
    unittest.main()
