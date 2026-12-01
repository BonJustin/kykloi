"""
Unit tests for kykloi.core.frontmatter.
Part of Project Kykloi test suite.
"""

import unittest

from kykloi.core.frontmatter import (
    extract_frontmatter_lines,
    extract_frontmatter_metadata,
    parse_frontmatter_dict,
    parse_yaml_scalar,
    split_flow_items,
)


class TestFrontmatterParsing(unittest.TestCase):
    """Test suite for YAML frontmatter parsing and scalar decoding."""

    def test_split_flow_items_basic(self):
        # Comma-separated strings, preserving quoted substrings with commas
        res1 = split_flow_items("'tag1, tag2', \"tag3\"")
        self.assertEqual(res1, ["'tag1, tag2'", '"tag3"'])

        res2 = split_flow_items("apple, banana, cherry")
        self.assertEqual(res2, ["apple", "banana", "cherry"])

        res3 = split_flow_items("\"nested, comma\", unquoted, 'another, one'")
        self.assertEqual(res3, ['"nested, comma"', "unquoted", "'another, one'"])

        self.assertEqual(split_flow_items(""), [])
        self.assertEqual(split_flow_items("   "), [])

    def test_split_flow_items_nested_brackets_and_braces(self):
        # Flow lists properly grouped without splitting on internal commas
        text = "a, [b, c], {d: e, f: g}"
        self.assertEqual(split_flow_items(text), ["a", "[b, c]", "{d: e, f: g}"])

        nested = "[a, [b, c]], {x: [1, 2], y: {z: 3}}, plain_val"
        self.assertEqual(
            split_flow_items(nested),
            ["[a, [b, c]]", "{x: [1, 2], y: {z: 3}}", "plain_val"],
        )

    def test_parse_yaml_scalar_primitives(self):
        # Booleans
        self.assertIs(parse_yaml_scalar("true"), True)
        self.assertIs(parse_yaml_scalar("True"), True)
        self.assertIs(parse_yaml_scalar("TRUE"), True)
        self.assertIs(parse_yaml_scalar("false"), False)
        self.assertIs(parse_yaml_scalar("False"), False)
        self.assertIs(parse_yaml_scalar("FALSE"), False)

        # Nulls
        self.assertIsNone(parse_yaml_scalar("null"))
        self.assertIsNone(parse_yaml_scalar("Null"))
        self.assertIsNone(parse_yaml_scalar("NULL"))
        self.assertIsNone(parse_yaml_scalar("~"))

        # Numbers
        self.assertEqual(parse_yaml_scalar("42"), 42)
        self.assertIsInstance(parse_yaml_scalar("42"), int)
        self.assertEqual(parse_yaml_scalar("-17"), -17)
        self.assertIsInstance(parse_yaml_scalar("-17"), int)
        self.assertEqual(parse_yaml_scalar("3.14"), 3.14)
        self.assertIsInstance(parse_yaml_scalar("3.14"), float)
        self.assertEqual(parse_yaml_scalar("-0.5"), -0.5)
        self.assertIsInstance(parse_yaml_scalar("-0.5"), float)

        # Quoted strings with escapes
        self.assertEqual(parse_yaml_scalar('"hello \\"world\\""'), 'hello "world"')
        self.assertEqual(parse_yaml_scalar('"line1\\nline2"'), "line1\nline2")
        self.assertEqual(parse_yaml_scalar('"col1\\tcol2"'), "col1\tcol2")
        self.assertEqual(parse_yaml_scalar('"a\\\\b"'), "a\\b")

        # Single-quoted strings with escaped single quotes
        self.assertEqual(parse_yaml_scalar("'don''t'"), "don't")
        self.assertEqual(parse_yaml_scalar("'it''s a ''quote'''"), "it's a 'quote'")

        # Plain unquoted strings & empty
        self.assertEqual(parse_yaml_scalar("hello world"), "hello world")
        self.assertEqual(parse_yaml_scalar(""), "")

    def test_parse_yaml_scalar_flow_collections(self):
        # Inline lists
        self.assertEqual(
            parse_yaml_scalar("[tag1, tag2, tag3]"),
            ["tag1", "tag2", "tag3"],
        )
        self.assertEqual(parse_yaml_scalar("[]"), [])
        self.assertEqual(
            parse_yaml_scalar("[42, true, null, 'string val']"),
            [42, True, None, "string val"],
        )

        # Inline maps
        self.assertEqual(
            parse_yaml_scalar("{title: 'Note', count: 10}"),
            {"title": "Note", "count": 10},
        )
        self.assertEqual(parse_yaml_scalar("{}"), {})
        self.assertEqual(
            parse_yaml_scalar('{"key": "value", active: false}'),
            {"key": "value", "active": False},
        )

        # Nested collections
        self.assertEqual(
            parse_yaml_scalar("[a, [b, c], {d: e, f: g}]"),
            ["a", ["b", "c"], {"d": "e", "f": "g"}],
        )

    def test_extract_frontmatter_lines(self):
        # Bounded by --- and ---
        doc_dash = "---\ntitle: Standard\ndate: 2024-01-01\n---\nBody text"
        self.assertEqual(
            extract_frontmatter_lines(doc_dash),
            [(0, "title: Standard"), (0, "date: 2024-01-01")],
        )

        # Bounded by --- and ...
        doc_dots = "---\ntitle: Dots\n...\nBody text"
        self.assertEqual(
            extract_frontmatter_lines(doc_dots),
            [(0, "title: Dots")],
        )

        # Strips UTF-8 BOM
        doc_bom = "\ufeff---\ntitle: BOM Note\n---\nBody text"
        self.assertEqual(
            extract_frontmatter_lines(doc_bom),
            [(0, "title: BOM Note")],
        )

        # Skips comments and empty lines while capturing indentation
        doc_comments = (
            "---\n"
            "# Header comment\n"
            "title: Note\n"
            "\n"
            "  nested:\n"
            "    # Sub comment\n"
            "    key: value\n"
            "---\n"
        )
        self.assertEqual(
            extract_frontmatter_lines(doc_comments),
            [(0, "title: Note"), (2, "nested:"), (4, "key: value")],
        )

        # Returns empty list if file doesn't start with ---
        doc_no_fm = "# Heading\nSome content without frontmatter\n---\ntitle: mid\n---"
        self.assertEqual(extract_frontmatter_lines(doc_no_fm), [])

        doc_leading_whitespace = "\n---\ntitle: leading newline\n---"
        self.assertEqual(extract_frontmatter_lines(doc_leading_whitespace), [])

    def test_parse_yaml_block_multiline_scalars(self):
        # Pipe literal block preserves newlines
        doc_pipe = "---\nliteral_text: |\n  line one\n  line two\n  line three\n---\n"
        parsed_pipe = parse_frontmatter_dict(doc_pipe)
        self.assertEqual(
            parsed_pipe.get("literal_text"),
            "line one\nline two\nline three",
        )

        # Folded block joins with spaces
        doc_folded = (
            "---\n"
            "folded_text: >\n"
            "  paragraph chunk one\n"
            "  paragraph chunk two\n"
            "  paragraph chunk three\n"
            "---\n"
        )
        parsed_folded = parse_frontmatter_dict(doc_folded)
        self.assertEqual(
            parsed_folded.get("folded_text"),
            "paragraph chunk one paragraph chunk two paragraph chunk three",
        )

        # Multiline scalar within sequence item
        doc_seq_multiline = (
            "---\n"
            "items:\n"
            "  - id: entry1\n"
            "    desc: |\n"
            "      first detail\n"
            "      second detail\n"
            "    summary: >\n"
            "      flowing detail\n"
            "      in one line\n"
            "---\n"
        )
        parsed_seq = parse_frontmatter_dict(doc_seq_multiline)
        self.assertEqual(
            parsed_seq.get("items"),
            [
                {
                    "id": "entry1",
                    "desc": "first detail\nsecond detail",
                    "summary": "flowing detail in one line",
                }
            ],
        )

    def test_parse_frontmatter_dict_nested_hierarchy(self):
        doc = (
            "---\n"
            "title: Architecture Document\n"
            "published: true\n"
            "revision: 4\n"
            "meta:\n"
            "  author:\n"
            "    name: Ada Lovelace\n"
            "    active: true\n"
            "  tags: [computing, history]\n"
            "references:\n"
            "  - id: turing1936\n"
            "    title: On Computable Numbers\n"
            "    year: 1936\n"
            "  - id: shannon1948\n"
            "    title: Mathematical Theory\n"
            "    year: 1948\n"
            "---\n"
            "Body content starts here."
        )
        data = parse_frontmatter_dict(doc)
        expected = {
            "title": "Architecture Document",
            "published": True,
            "revision": 4,
            "meta": {
                "author": {
                    "name": "Ada Lovelace",
                    "active": True,
                },
                "tags": ["computing", "history"],
            },
            "references": [
                {
                    "id": "turing1936",
                    "title": "On Computable Numbers",
                    "year": 1936,
                },
                {
                    "id": "shannon1948",
                    "title": "Mathematical Theory",
                    "year": 1948,
                },
            ],
        }
        self.assertEqual(data, expected)

        # Empty frontmatter cases
        self.assertEqual(parse_frontmatter_dict("No frontmatter here"), {})
        self.assertEqual(parse_frontmatter_dict("---\n---\n"), {})

    def test_extract_frontmatter_metadata(self):
        # 1. Full metadata extraction
        doc_full = (
            "---\n"
            "title: Custom Note Title\n"
            "date: 2024-03-01\n"
            "keywords: [quantum, algorithms, complexity]\n"
            "bibliography: custom_refs.bib\n"
            "csl: ieee.csl\n"
            "---\n"
            "Content body.\n"
        )
        title, date_edtf, keywords, has_citations, bib_file, csl_file = (
            extract_frontmatter_metadata(doc_full, stem="fallback-stem")
        )
        self.assertEqual(title, "Custom Note Title")
        self.assertEqual(date_edtf, "2024-03-01")
        self.assertEqual(keywords, "quantum algorithms complexity")
        self.assertTrue(has_citations)
        self.assertEqual(bib_file, "custom_refs.bib")
        self.assertEqual(csl_file, "ieee.csl")

        # 2. Date EDTF preference over date
        doc_date = (
            "---\ntitle: Date Test\ndate: 2020-01-01\ndate_edtf: 2024-05-15\n---\n"
        )
        _, date_val, _, _, _, _ = extract_frontmatter_metadata(doc_date, stem="stem")
        self.assertEqual(date_val, "2024-05-15")

        # 3. Keywords string format
        doc_kw_str = "---\ntitle: String Keywords\nkeywords: tag1 tag2 tag3\n---\n"
        _, _, kw_val, _, _, _ = extract_frontmatter_metadata(doc_kw_str, stem="stem")
        self.assertEqual(kw_val, "tag1 tag2 tag3")

        # 4. Fallback stem title generation when title missing
        doc_no_title = "---\ndate: 2023-11-01\n---\n"
        title1, _, _, _, _, _ = extract_frontmatter_metadata(
            doc_no_title, stem="20231101-my-first-post"
        )
        self.assertEqual(title1, "My First Post")

        title2, _, _, _, _, _ = extract_frontmatter_metadata(
            doc_no_title, stem="20231101123456_timestamped_note"
        )
        self.assertEqual(title2, "Timestamped Note")

        title3, _, _, _, _, _ = extract_frontmatter_metadata(
            doc_no_title, stem="simple-document-slug"
        )
        self.assertEqual(title3, "Simple Document Slug")

        # 5. Citations inside code blocks / inline code are masked and do NOT trigger has_citations
        doc_masked_citations = (
            "---\n"
            "title: Code Masking\n"
            "---\n"
            "Here is code:\n"
            "```python\n"
            "# @shannon1948 citation inside code fence\n"
            "cite = '@turing1936'\n"
            "```\n"
            "Inline code with `@knuth1984` and `[@lamport1978]`.\n"
            "<!-- HTML comment with @minsky1967 -->\n"
        )
        _, _, _, has_cite_masked, _, _ = extract_frontmatter_metadata(
            doc_masked_citations, stem="code-masking"
        )
        self.assertFalse(has_cite_masked)

        # 6. Body citations outside code blocks trigger has_citations
        doc_body_cite = (
            "---\n"
            "title: Body Citation\n"
            "---\n"
            "As defined in [@shannon1948], entropy is measured in bits.\n"
        )
        _, _, _, has_cite_body, _, _ = extract_frontmatter_metadata(
            doc_body_cite, stem="body-citation"
        )
        self.assertTrue(has_cite_body)

        # 7. Frontmatter references key triggers has_citations
        doc_fm_refs = (
            "---\n"
            "title: Embedded Refs\n"
            "references:\n"
            "  - id: turing1936\n"
            "---\n"
            "Plain body without citations.\n"
        )
        _, _, _, has_cite_refs, _, _ = extract_frontmatter_metadata(
            doc_fm_refs, stem="fm-refs"
        )
        self.assertTrue(has_cite_refs)

        # 8. Bibliography as list
        doc_bib_list = (
            "---\n"
            "title: Bib List\n"
            "bibliography:\n"
            "  - primary.bib\n"
            "  - secondary.bib\n"
            "---\n"
        )
        _, _, _, has_cite_bib, bib_res, _ = extract_frontmatter_metadata(
            doc_bib_list, stem="bib-list"
        )
        self.assertTrue(has_cite_bib)
        self.assertEqual(bib_res, "primary.bib")


if __name__ == "__main__":
    unittest.main()
