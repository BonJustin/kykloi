"""
Integration tests for CommonMark link extraction, code masking, boundary violations, and graph healing.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from kykloi.normalize.cli import apply_file_patches, audit_security_boundaries
from kykloi.normalize.graph import (
    mask_code_and_delimiters,
    parse_markdown_links,
    plan_link_healing,
)
from kykloi.storage.scanner import scan_vault


class TestLinkGraphAndHealing(unittest.TestCase):
    """Integration test suite for AST-aware link parsing, code masking, and link graph self-healing."""

    def test_code_masking_preserves_length(self):
        """Verifies mask_code_and_delimiters replaces code spans/blocks with spaces while preserving length and newlines."""
        original_md = (
            "# Title\n\n"
            "Here is some text with `inline code [not a link](ignore.md)`.\n\n"
            "```python\n"
            "# Fenced code block with fake link [fake](fake.md)\n"
            "x = [1, 2, 3]\n"
            "```\n\n"
            "~~~text\n"
            "Another block [also fake](skip.md)\n"
            "~~~\n\n"
            "<!-- HTML comment with [commented](link.md) -->\n"
            "Final paragraph with real [Valid Link](target.md).\n"
        )

        masked = mask_code_and_delimiters(original_md)

        # 1. Exact string length must be preserved
        self.assertEqual(len(masked), len(original_md))

        # 2. Exact newline character positions must be preserved
        original_newlines = [i for i, c in enumerate(original_md) if c == "\n"]
        masked_newlines = [i for i, c in enumerate(masked) if c == "\n"]
        self.assertEqual(masked_newlines, original_newlines)

        # 3. Only the real link outside masked regions should be parsed
        extracted = parse_markdown_links(original_md, source_canonical="test.md")
        self.assertEqual(len(extracted), 1)
        self.assertEqual(extracted[0].label, "Valid Link")
        self.assertEqual(extracted[0].target_path, "target.md")

    def test_extract_links_from_text(self):
        """Verifies CommonMark link and image extraction along with exact character boundary spans."""
        md_text = (
            "Explore our [Architecture Guide](docs/arch.md) for details.\n"
            "System diagram: ![System Diagram](assets/diagram.png).\n"
            "Anchor reference: [Section Five](docs/arch.md#section-5).\n"
            "Inline `[ignored link](ignored.md)` inside code."
        )

        links = parse_markdown_links(md_text, source_canonical="intro.md")
        self.assertEqual(len(links), 3)

        # 1. Architecture Guide link
        link1 = links[0]
        self.assertFalse(link1.is_image)
        self.assertEqual(link1.label, "Architecture Guide")
        self.assertEqual(link1.target_path, "docs/arch.md")
        self.assertEqual(link1.target_stem, "arch")
        self.assertEqual(link1.line_number, 1)
        # Span slice check
        self.assertEqual(md_text[link1.start_char : link1.end_char], "docs/arch.md")

        # 2. Image link
        link2 = links[1]
        self.assertTrue(link2.is_image)
        self.assertEqual(link2.label, "System Diagram")
        self.assertEqual(link2.target_path, "assets/diagram.png")
        self.assertEqual(link2.target_stem, "diagram")
        self.assertEqual(link2.line_number, 2)
        self.assertEqual(
            md_text[link2.start_char : link2.end_char], "assets/diagram.png"
        )

        # 3. Anchor link with fragment suffix
        link3 = links[2]
        self.assertFalse(link3.is_image)
        self.assertEqual(link3.label, "Section Five")
        self.assertEqual(link3.target_path, "docs/arch.md")
        self.assertEqual(link3.suffix, "#section-5")
        self.assertEqual(link3.raw_target, "docs/arch.md#section-5")
        self.assertEqual(
            md_text[link3.start_char : link3.end_char], "docs/arch.md#section-5"
        )

    def test_boundary_violation_detection(self):
        """Verifies isolation boundaries and detection of cross-context boundary violations."""
        with tempfile.TemporaryDirectory(prefix="kykloi_boundary_test_") as tmpdir:
            vault_root = Path(tmpdir)
            public_doc = vault_root / "public-note.md"
            secure_media_dir = vault_root / "secure" / "assets"
            secure_media_dir.mkdir(parents=True, exist_ok=True)
            secure_image = secure_media_dir / "secret-diagram.png"
            secure_image.write_bytes(b"\x89PNG\r\n\x1a\nFake PNG Payload")

            # Public document attempts to embed a secure media asset
            public_doc.write_text(
                "# Public Note\n"
                "Look at this: ![Secret](secure/assets/secret-diagram.png)\n"
                "Also invalid traversal: [Escaped](../escaped.md)\n",
                encoding="utf-8",
            )

            scan_res = scan_vault(vault_root)
            violations = audit_security_boundaries(scan_res)

            # Public note embedding secure asset should be flagged
            self.assertTrue(
                any(
                    v[0] == "public-note.md"
                    and "secure/assets/secret-diagram.png" in v[1]
                    for v in violations
                ),
                f"Expected boundary violation in {violations}",
            )

            # Plan healing with identified boundary violations
            healing_plan, diagnostics = plan_link_healing(
                content_root=vault_root,
                scanned_files=scan_res.files,
                relocation_map={},
                canonical_to_final_rel={
                    f.canonical_filename: f.rel_path for f in scan_res.files
                },
                boundary_violations=violations,
            )

            boundary_diags = [
                d for d in diagnostics if d.category == "BOUNDARY_VIOLATION"
            ]
            self.assertGreaterEqual(len(boundary_diags), 1)
            self.assertEqual(boundary_diags[0].source_rel_path, "public-note.md")

    def test_link_patch_application(self):
        """Verifies generating link healing plans and applying deterministic character patches to Markdown files."""
        with tempfile.TemporaryDirectory(prefix="kykloi_healing_test_") as tmpdir:
            vault_root = Path(tmpdir)

            source_file = vault_root / "source.md"
            old_target = vault_root / "docs" / "old-document-name.md"
            old_target.parent.mkdir(parents=True, exist_ok=True)

            source_content = (
                "# Source Document\n\n"
                "Please review [Project Overview](docs/old-document-name.md) before starting.\n"
                "Also check [Anchor Section](docs/old-document-name.md#overview).\n"
            )
            source_file.write_text(source_content, encoding="utf-8")
            old_target.write_text("# Old Document\nContent.\n", encoding="utf-8")

            scan_res = scan_vault(vault_root)
            self.assertEqual(len(scan_res.files), 2)

            # Simulate rename from docs/old-document-name.md -> docs/new-overview.md
            relocation_map = {
                "docs/old-document-name.md": "docs/new-overview.md",
                "old-document-name.md": "docs/new-overview.md",
            }
            canonical_to_final = {
                "source.md": "source.md",
                "old-document-name.md": "docs/new-overview.md",
            }

            healing_plan, diagnostics = plan_link_healing(
                content_root=vault_root,
                scanned_files=scan_res.files,
                relocation_map=relocation_map,
                canonical_to_final_rel=canonical_to_final,
                boundary_violations=[],
            )

            self.assertTrue(healing_plan.has_patches)
            self.assertIn("source.md", healing_plan.patches_by_file)
            patches = healing_plan.patches_by_file["source.md"]
            self.assertEqual(len(patches), 2)

            # Apply patches atomically
            apply_file_patches(source_file, patches)

            updated_content = source_file.read_text(encoding="utf-8")
            expected_content = (
                "# Source Document\n\n"
                "Please review [Project Overview](docs/new-overview.md) before starting.\n"
                "Also check [Anchor Section](docs/new-overview.md#overview).\n"
            )
            self.assertEqual(updated_content, expected_content)

    def test_pre_build_heals_bare_links(self):
        """Verifies that ensure_build_prerequisites automatically normalizes and heals bare media links prior to compilation."""
        from kykloi.cli.tui import ensure_build_prerequisites

        with tempfile.TemporaryDirectory(prefix="kykloi_prebuild_test_") as tmpdir:
            vault_root = Path(tmpdir)
            db_path = vault_root / "test-vault.db"

            # Create an asset in assets/
            assets_dir = vault_root / "assets"
            assets_dir.mkdir(parents=True, exist_ok=True)
            diagram = assets_dir / "architecture-diagram.png"
            diagram.write_bytes(b"\x89PNG\r\n\x1a\nFake PNG")

            # Create a note in a subfolder with only a bare filename link
            sub_dir = vault_root / "notes"
            sub_dir.mkdir(parents=True, exist_ok=True)
            note = sub_dir / "system-overview.md"
            note.write_text(
                "# System Overview\n\n"
                "Architecture diagram: ![Diagram](architecture-diagram.png)\n",
                encoding="utf-8",
            )

            # Run build prerequisites gatekeeper
            ok, _ = ensure_build_prerequisites(
                session_password=None,
                content_dir=vault_root,
                db_path=db_path,
            )

            self.assertTrue(ok)

            # The markdown file should now have the healed relative path
            updated_text = note.read_text(encoding="utf-8")
            self.assertIn("../assets/architecture-diagram.png", updated_text)
            self.assertNotIn("![Diagram](architecture-diagram.png)", updated_text)


if __name__ == "__main__":
    unittest.main()
