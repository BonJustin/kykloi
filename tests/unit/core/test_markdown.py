"""
Unit tests for kykloi.core.markdown.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import unittest

from kykloi.core.markdown import (
    mask_code_and_delimiters,
    mask_inline_code_spans,
)


class TestMarkdownMasking(unittest.TestCase):
    """Test suite for inline code masking, fenced blocks, and comment masking."""

    def test_mask_inline_code_spans(self):
        text = "Hello `foo` and ``bar ` baz`` and not code"
        masked = mask_inline_code_spans(text)
        self.assertEqual(len(masked), len(text))
        self.assertEqual(masked, "Hello       and               and not code")

    def test_mask_code_and_delimiters_preserves_length_and_lines(self):
        content = (
            "# Heading\n\n"
            "Text with `inline code` and [valid link](target.md).\n\n"
            "```python\n"
            "def foo():\n"
            "    # [fake link](fake.md)\n"
            "    return True\n"
            "```\n\n"
            "~~~text\n"
            "Another block [also fake](skip.md)\n"
            "~~~\n\n"
            "<!-- HTML comment with [link](hidden.md) -->\n"
            "Trailing text.\n"
        )
        masked = mask_code_and_delimiters(content)
        self.assertEqual(len(masked), len(content))
        self.assertEqual(len(masked.splitlines()), len(content.splitlines()))
        content_newlines = [i for i, c in enumerate(content) if c == "\n"]
        masked_newlines = [i for i, c in enumerate(masked) if c == "\n"]
        self.assertEqual(masked_newlines, content_newlines)
        # Link in normal text is preserved
        self.assertIn("[valid link](target.md)", masked)
        # Links inside code blocks and comments are masked out
        self.assertNotIn("inline code", masked)
        self.assertNotIn("[fake link](fake.md)", masked)
        self.assertNotIn("[also fake](skip.md)", masked)
        self.assertNotIn("[link](hidden.md)", masked)
