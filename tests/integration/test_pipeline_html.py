"""
Integration tests for HtmlSSGPipeline build execution, dry-run mode, and stat-cache invalidation.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from kykloi.paths import PROJECT_ROOT
from kykloi.pipelines.html_ssg.pipeline import HtmlSSGPipeline
from kykloi.storage.db import VaultDB
from kykloi.tools.pandoc import (
    MIN_PANDOC_VERSION,
    probe_pandoc_version,
    resolve_pandoc_binary,
)


def _ensure_operational_pandoc(bin_dir: Path) -> str:
    """Resolves system/archive Pandoc or creates a compliant execution shim for isolated test runners."""
    try:
        real_pandoc = resolve_pandoc_binary(PROJECT_ROOT)
        ver = probe_pandoc_version(real_pandoc)
        if ver and ver >= MIN_PANDOC_VERSION:
            return real_pandoc
    except Exception:
        pass

    # Provide a standard-library compliant Pandoc wrapper for environments without Pandoc binary
    bin_dir.mkdir(parents=True, exist_ok=True)
    shim_py = (
        "import sys\n"
        "args = sys.argv[1:]\n"
        'if "--version" in args:\n'
        '    print("pandoc 3.14\\nFeatures: +server +lua")\n'
        "    sys.exit(0)\n"
        "out_file = None\n"
        "for idx, arg in enumerate(args):\n"
        '    if arg == "-o" and idx + 1 < len(args):\n'
        "        out_file = args[idx + 1]\n"
        "        break\n"
        'is_encrypted = any("encrypted=true" in a for a in args)\n'
        "if is_encrypted:\n"
        '    print("<!DOCTYPE html><html><body><div id=\\"content\\">__KYKLOI_ENCRYPTED_PAYLOAD__</div></body></html>")\n'
        "elif out_file:\n"
        '    with open(out_file, "w", encoding="utf-8") as f:\n'
        '        f.write("<!DOCTYPE html><html><body><h1>Document</h1><p>Compiled content</p></body></html>\\n")\n'
        "else:\n"
        '    print("<div><p>Compiled Body HTML</p></div>")\n'
        "sys.exit(0)\n"
    )

    if sys.platform == "win32":
        py_path = bin_dir / "pandoc_shim.py"
        py_path.write_text(shim_py, encoding="utf-8")
        shim_path = bin_dir / "pandoc.bat"
        bat_script = f'@echo off\n"{sys.executable}" "%~dp0pandoc_shim.py" %*\n'
        shim_path.write_text(bat_script, encoding="utf-8")
    else:
        shim_path = bin_dir / "pandoc"
        shim_path.write_text(f"#!{sys.executable}\n" + shim_py, encoding="utf-8")
        shim_path.chmod(0o755)

    return str(shim_path.resolve())


class TestHtmlSSGPipelineBuild(unittest.TestCase):
    """Integration test suite for HTML SSG pipeline compilation, dry-run safety, and incremental cache verification."""

    def setUp(self):
        self.temp_dir = tempfile.TemporaryDirectory(prefix="kykloi_pipeline_test_")
        self.base_path = Path(self.temp_dir.name)
        self.content_dir = self.base_path / "content"
        self.dist_dir = self.base_path / "dist"
        self.bin_dir = self.base_path / "bin"
        self.db_path = self.base_path / "vault-index.db"

        self.content_dir.mkdir(parents=True, exist_ok=True)
        self.dist_dir.mkdir(parents=True, exist_ok=True)

        self.db = VaultDB(self.db_path)
        self.db.init_schema()
        self.pipeline = HtmlSSGPipeline()

        # Ensure Pandoc binary resolution succeeds
        self.pandoc_bin = _ensure_operational_pandoc(self.bin_dir)

        # Populate synthetic 3-note vault
        self._populate_synthetic_vault()

    def tearDown(self):
        self.db.close()
        self.temp_dir.cleanup()

    def _populate_synthetic_vault(self):
        """Constructs synthetic 3-note vault fixture: 1 public note, 1 cited note, and 1 encrypted note."""
        # Note 1: Standard public note
        (self.content_dir / "intro.md").write_text(
            "---\n"
            "title: Introduction to Kykloi\n"
            "tags: [guide, overview]\n"
            "date: 2026-11-30\n"
            "---\n\n"
            "# Introduction\n"
            "Welcome to Project Kykloi static publishing engine.\n",
            encoding="utf-8",
        )

        # Note 2: Cited note with BibTeX reference
        (self.content_dir / "research.md").write_text(
            "---\n"
            "title: Literate Computing Systems\n"
            "tags: [research, citations]\n"
            "date: 2026-11-30\n"
            "bibliography: references.bib\n"
            "---\n\n"
            "# Literate Computing\n"
            "Fundamental principles explored by [@knuth1984].\n",
            encoding="utf-8",
        )
        (self.content_dir / "references.bib").write_text(
            "@article{knuth1984,\n"
            "  title={Literate Programming},\n"
            "  author={Knuth, Donald E.},\n"
            "  journal={The Computer Journal},\n"
            "  volume={27},\n"
            "  number={2},\n"
            "  pages={97--111},\n"
            "  year={1984}\n"
            "}\n",
            encoding="utf-8",
        )

        # Note 3: Encrypted note residing in /secure/ subdirectory
        secure_dir = self.content_dir / "secure"
        secure_dir.mkdir(parents=True, exist_ok=True)
        (secure_dir / "secret.md").write_text(
            "---\n"
            "title: Confidential Vault Ledger\n"
            "tags: [confidential, financial]\n"
            "date: 2026-11-30\n"
            "---\n\n"
            "# Confidential Ledger\n"
            "Confidential payload protected by authenticated AES-256-GCM envelope.\n",
            encoding="utf-8",
        )

    def test_html_pipeline_dry_run(self):
        """Verifies dry-run mode calculates compilation plan without writing any artifacts to disk."""
        with patch(
            "kykloi.pipelines.html_ssg.pipeline.resolve_pandoc_binary",
            return_value=self.pandoc_bin,
        ):
            result = self.pipeline.build(
                content_dir=self.content_dir,
                dist_dir=self.dist_dir,
                db=self.db,
                config={"vault_title": "Dry Run Vault"},
                dry_run=True,
                passphrase="test-passphrase",
                workers=1,
            )

            self.assertTrue(result.success, f"Dry-run failed: {result.error}")
            self.assertEqual(result.pipeline_name, "html")

            # Asserts zero files are written into dist_dir during dry-run
            files_on_disk = [p for p in self.dist_dir.rglob("*") if p.is_file()]
            self.assertEqual(
                files_on_disk,
                [],
                f"Expected no files on disk in dry-run, found: {files_on_disk}",
            )

    def test_html_pipeline_full_build(self):
        """Verifies complete build on synthetic vault and asserts 100% stat-cache hit with 0 rebuilds on second pass."""
        config = {
            "vault_title": "Synthetic Test Vault",
            "brand_text": "Kykloi-Test",
        }
        passphrase = "correct-battery-horse-staple"

        with patch(
            "kykloi.pipelines.html_ssg.pipeline.resolve_pandoc_binary",
            return_value=self.pandoc_bin,
        ):
            # First pass: Full compilation of 3 documents and static assets
            res1 = self.pipeline.build(
                content_dir=self.content_dir,
                dist_dir=self.dist_dir,
                db=self.db,
                config=config,
                passphrase=passphrase,
                workers=1,
            )

            self.assertTrue(res1.success, f"Initial build failed: {res1.error}")
            self.assertGreater(
                res1.artifacts_built,
                0,
                "Expected initial build to produce non-zero artifacts",
            )

            # Assert required output artifacts exist on disk
            index_html = self.dist_dir / "index.html"
            search_db = self.dist_dir / "search.db"
            secret_html = self.dist_dir / "secure" / "secret.html"
            intro_html = self.dist_dir / "intro.html"
            research_html = self.dist_dir / "research.html"

            self.assertTrue(index_html.is_file(), "index.html was not generated")
            self.assertTrue(search_db.is_file(), "search.db was not generated")
            self.assertTrue(
                secret_html.is_file(), "secure/secret.html was not generated"
            )
            self.assertTrue(intro_html.is_file(), "intro.html was not generated")
            self.assertTrue(research_html.is_file(), "research.html was not generated")

            # Second pass: Incremental build with unchanged files should yield 100% cache hit
            res2 = self.pipeline.build(
                content_dir=self.content_dir,
                dist_dir=self.dist_dir,
                db=self.db,
                config=config,
                passphrase=passphrase,
                workers=1,
            )

            self.assertTrue(res2.success, f"Second build pass failed: {res2.error}")
            self.assertEqual(
                res2.artifacts_built,
                0,
                f"Expected 0 artifacts rebuilt on second run, got {res2.artifacts_built}",
            )


if __name__ == "__main__":
    unittest.main()
