"""
Integration tests for vault backup creation, deterministic ZIP packaging, junk exclusion, and archival rotation.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import hashlib
import tempfile
import unittest
import zipfile
from pathlib import Path

from kykloi.backup import (
    create_vault_backup,
    find_previous_backups,
    prune_previous_backups,
)


class TestArchivalBackup(unittest.TestCase):
    """Integration test suite for vault archival backup, SHA-256 sidecars, and pruning policies."""

    def test_backup_zip_and_sha256_sidecar(self):
        """Verifies deterministic ZIP creation, cryptographic SHA-256 sidecar generation, and junk file filtering."""
        with tempfile.TemporaryDirectory(prefix="kykloi_backup_test_") as tmpdir:
            temp_path = Path(tmpdir)
            content_dir = temp_path / "content"
            output_dir = temp_path / "backups"
            content_dir.mkdir(parents=True, exist_ok=True)
            output_dir.mkdir(parents=True, exist_ok=True)

            # 1. Populate legitimate notes
            (content_dir / "intro.md").write_text(
                "# Intro Note\nContent", encoding="utf-8"
            )
            sub_dir = content_dir / "topics"
            sub_dir.mkdir(parents=True, exist_ok=True)
            (sub_dir / "guide.md").write_text("# Topic Guide\nBody", encoding="utf-8")
            (sub_dir / "data.csv").write_text("id,val\n1,100", encoding="utf-8")

            # 2. Populate junk files and editor artifacts to test exclusions
            (content_dir / ".DS_Store").write_bytes(b"\x00\x00\x00\x01Bud1")
            (content_dir / "Thumbs.db").write_bytes(b"\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1")
            obsidian_dir = content_dir / ".obsidian"
            obsidian_dir.mkdir(parents=True, exist_ok=True)
            (obsidian_dir / "workspace.json").write_text("{}", encoding="utf-8")
            git_dir = content_dir / ".git"
            git_dir.mkdir(parents=True, exist_ok=True)
            (git_dir / "config").write_text("[core]", encoding="utf-8")

            # Execute backup creation
            zip_path, sha_path, count, total_bytes = create_vault_backup(
                content_dir=content_dir,
                output_dir=output_dir,
                archive_name="test-vault-backup.zip",
            )

            # Verify artifacts on disk
            self.assertTrue(zip_path.is_file(), "Expected backup ZIP file to exist")
            self.assertTrue(sha_path.is_file(), "Expected SHA-256 sidecar to exist")
            self.assertEqual(count, 3, "Expected exactly 3 legitimate files archived")
            self.assertGreater(total_bytes, 0)

            # Verify SHA-256 sidecar digest integrity
            hasher = hashlib.sha256()
            with open(zip_path, "rb") as zf:
                while chunk := zf.read(65536):
                    hasher.update(chunk)
            computed_sha = hasher.hexdigest()

            sidecar_text = sha_path.read_text(encoding="utf-8").strip()
            expected_sidecar = f"{computed_sha}  {zip_path.name}"
            self.assertEqual(sidecar_text, expected_sidecar)

            # Inspect ZIP entries
            with zipfile.ZipFile(zip_path, "r") as zf:
                namelist = zf.namelist()

                # Legitimate files must be present
                self.assertIn("intro.md", namelist)
                self.assertIn("topics/guide.md", namelist)
                self.assertIn("topics/data.csv", namelist)

                # Junk files must be excluded
                self.assertNotIn(".DS_Store", namelist)
                self.assertNotIn("Thumbs.db", namelist)
                self.assertNotIn(".obsidian/workspace.json", namelist)
                self.assertNotIn(".git/config", namelist)

    def test_prune_previous_backups(self):
        """Verifies archival rotation pruning: deletes older backup pairs while preserving recent designated archives."""
        with tempfile.TemporaryDirectory(prefix="kykloi_prune_test_") as tmpdir:
            backup_dir = Path(tmpdir)

            # Stage older backup pair
            old_zip = backup_dir / "kykloi-backup-content-20260101T000000Z.zip"
            old_sha = backup_dir / "kykloi-backup-content-20260101T000000Z.zip.sha256"
            old_zip.write_bytes(b"PK\x05\x06" + b"\x00" * 18)
            old_sha.write_text(
                "old_hash  kykloi-backup-content-20260101T000000Z.zip\n",
                encoding="utf-8",
            )

            # Stage newer backup pair (the current active backup)
            new_zip = backup_dir / "kykloi-backup-content-20261130T120000Z.zip"
            new_sha = backup_dir / "kykloi-backup-content-20261130T120000Z.zip.sha256"
            new_zip.write_bytes(b"PK\x05\x06" + b"\x00" * 18)
            new_sha.write_text(
                "new_hash  kykloi-backup-content-20261130T120000Z.zip\n",
                encoding="utf-8",
            )

            # Non-backup file that should not be touched
            readme = backup_dir / "README.txt"
            readme.write_text("Backup directory notes\n", encoding="utf-8")

            candidates = find_previous_backups(
                backup_dir, exclude_paths={new_zip, new_sha}
            )
            self.assertEqual(len(candidates), 2)
            self.assertIn(old_zip, candidates)
            self.assertIn(old_sha, candidates)

            # Prune previous backups, protecting the new backup pair
            deleted = prune_previous_backups(
                backup_dir, exclude_paths={new_zip, new_sha}
            )
            self.assertEqual(len(deleted), 2)
            self.assertIn(old_zip, deleted)
            self.assertIn(old_sha, deleted)

            # Assert old files deleted, new files and non-backup files preserved
            self.assertFalse(old_zip.exists())
            self.assertFalse(old_sha.exists())
            self.assertTrue(new_zip.exists())
            self.assertTrue(new_sha.exists())
            self.assertTrue(readme.exists())


if __name__ == "__main__":
    unittest.main()
