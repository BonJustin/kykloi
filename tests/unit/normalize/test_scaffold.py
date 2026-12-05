"""
Unit tests for kykloi.normalize.cli scaffold_new_document workflow.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import re
import unittest
from unittest.mock import patch

from kykloi.normalize.cli import scaffold_new_document
from tests.conftest import KykloiTestCase


class TestDocumentScaffolding(KykloiTestCase):
    """Test suite for interactive archival document scaffolding."""

    def test_scaffold_with_timestamp_prefix_opt_in(self):
        """Verifies opting into timestamp prefix generates a 14-digit prefix."""
        temp_dir, vault_path = self.create_temp_vault()
        inputs = [
            "My New Note",  # Title
            "",  # Subdir (root)
            "n",  # Not secure
            "y",  # Opt-in to timestamp prefix
        ]

        with patch("builtins.input", side_effect=inputs):
            created_path = scaffold_new_document(vault_path)

        self.assertIsNotNone(created_path)
        assert created_path is not None
        self.assertTrue(created_path.is_file())
        self.assertTrue(
            re.match(r"^\d{14}-my-new-note\.md$", created_path.name),
            f"Filename '{created_path.name}' does not match expected 14-digit prefix pattern",
        )

        content = created_path.read_text(encoding="utf-8")
        self.assertIn('title: "My New Note"', content)
        self.assertIn("date_edtf:", content)
        self.assertIn("# My New Note", content)

    def test_scaffold_without_timestamp_prefix_opt_out(self):
        """Verifies selecting 'n' creates a clean normalized slug filename."""
        temp_dir, vault_path = self.create_temp_vault()
        inputs = [
            "Clean Slug Note",  # Title
            "",  # Subdir (root)
            "n",  # Not secure
            "n",  # Opt-out of timestamp prefix
        ]

        with patch("builtins.input", side_effect=inputs):
            created_path = scaffold_new_document(vault_path)

        self.assertIsNotNone(created_path)
        assert created_path is not None
        self.assertTrue(created_path.is_file())
        self.assertEqual(created_path.name, "clean-slug-note.md")

        content = created_path.read_text(encoding="utf-8")
        self.assertIn('title: "Clean Slug Note"', content)
        self.assertIn("date_edtf:", content)
        self.assertIn("# Clean Slug Note", content)

    def test_scaffold_collision_retry_new_title(self):
        """Verifies collision prompts user for a new title on retry rather than auto-suffixing."""
        initial_files = {
            "duplicate-note.md": "---\ntitle: Existing Note\n---\nOriginal content.\n",
        }
        temp_dir, vault_path = self.create_temp_vault(initial_files)

        inputs = [
            "Duplicate Note",  # Initial title (collides)
            "",  # Subdir
            "n",  # Not secure
            "n",  # Prefix: No -> Collision detected
            "Unique Renamed Note",  # Retry title
            "n",  # Prefix: No -> Unique!
        ]

        with patch("builtins.input", side_effect=inputs):
            created_path = scaffold_new_document(vault_path)

        self.assertIsNotNone(created_path)
        assert created_path is not None
        self.assertEqual(created_path.name, "unique-renamed-note.md")
        self.assertTrue((vault_path / "unique-renamed-note.md").exists())

        # Ensure original file was never overwritten or auto-suffixed
        original_content = (vault_path / "duplicate-note.md").read_text(
            encoding="utf-8"
        )
        self.assertIn("Original content.", original_content)

    def test_scaffold_collision_retry_fallback_to_timestamp(self):
        """Verifies user can disambiguate a collision by opting into timestamp prefix on retry."""
        initial_files = {
            "colliding-note.md": "---\ntitle: Existing Note\n---\nOriginal content.\n",
        }
        temp_dir, vault_path = self.create_temp_vault(initial_files)

        inputs = [
            "Colliding Note",  # Initial title
            "",  # Subdir
            "n",  # Not secure
            "n",  # Prefix: No -> Collision detected
            "Colliding Note",  # Retry with same title
            "y",  # Prefix: Yes -> Disambiguated!
        ]

        with patch("builtins.input", side_effect=inputs):
            created_path = scaffold_new_document(vault_path)

        self.assertIsNotNone(created_path)
        assert created_path is not None
        self.assertTrue(
            re.match(r"^\d{14}-colliding-note\.md$", created_path.name),
            f"Filename '{created_path.name}' should have timestamp prefix",
        )
        # Original file is preserved
        self.assertTrue((vault_path / "colliding-note.md").exists())

    def test_scaffold_canonical_collision_in_subfolder(self):
        """Verifies global vault collision is caught if stem exists in another subfolder."""
        initial_files = {
            "archive/shared-stem.md": "---\ntitle: Archived\n---\nArchive text.\n",
        }
        temp_dir, vault_path = self.create_temp_vault(initial_files)

        inputs = [
            "Shared Stem",  # Collides canonically with archive/shared-stem.md
            "",  # Root target
            "n",  # Not secure
            "n",  # Prefix: No -> Vault stem collision detected!
            "Disambiguated Note",  # Retry title
            "n",  # Prefix: No -> Unique!
        ]

        with patch("builtins.input", side_effect=inputs):
            created_path = scaffold_new_document(vault_path)

        self.assertIsNotNone(created_path)
        assert created_path is not None
        self.assertEqual(created_path.name, "disambiguated-note.md")

    def test_scaffold_cancel_on_empty_title(self):
        """Verifies empty initial title gracefully cancels operation."""
        temp_dir, vault_path = self.create_temp_vault()
        inputs = [""]  # Empty title

        with patch("builtins.input", side_effect=inputs):
            created_path = scaffold_new_document(vault_path)

        self.assertIsNone(created_path)

    def test_scaffold_cancel_on_retry_empty_title(self):
        """Verifies pressing Enter on collision retry cancels operation cleanly."""
        initial_files = {
            "collision.md": "---\ntitle: Existing\n---\nExisting.\n",
        }
        temp_dir, vault_path = self.create_temp_vault(initial_files)

        inputs = [
            "Collision",  # Collides
            "",
            "n",
            "n",  # No prefix -> Collision
            "",  # Press Enter to cancel
        ]

        with patch("builtins.input", side_effect=inputs):
            created_path = scaffold_new_document(vault_path)

        self.assertIsNone(created_path)

    def test_scaffold_abort_on_keyboard_interrupt(self):
        """Verifies KeyboardInterrupt returns None gracefully."""
        temp_dir, vault_path = self.create_temp_vault()

        with patch("builtins.input", side_effect=KeyboardInterrupt):
            created_path = scaffold_new_document(vault_path)

        self.assertIsNone(created_path)


if __name__ == "__main__":
    unittest.main()
