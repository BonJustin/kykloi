"""
Unit tests for kykloi.core.config vault configuration management.
Part of Project Kykloi test suite.
"""

from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

from kykloi.core import (
    DEFAULT_CONFIG,
    load_vault_config,
    save_vault_config,
)
from kykloi.core.config import (
    DEFAULT_CONFIG as DIRECT_DEFAULT,
)
from kykloi.core.config import (
    load_vault_config as direct_load,
)


class TestVaultConfig(unittest.TestCase):
    """Verifies default parameters, atomic writes, and disk loading."""

    def test_default_config_values(self):
        self.assertEqual(DEFAULT_CONFIG["vault_title"], "Κύκλοι")
        self.assertEqual(DEFAULT_CONFIG["brand_text"], "JmB²")
        self.assertEqual(DEFAULT_CONFIG["title_prefix"], "")
        self.assertEqual(DEFAULT_CONFIG, DIRECT_DEFAULT)

    def test_load_nonexistent_returns_defaults(self):
        missing_path = Path("/path/to/nonexistent/config.json")
        cfg = load_vault_config(missing_path)
        self.assertEqual(cfg, DEFAULT_CONFIG)

    def test_save_and_load_roundtrip(self):
        with tempfile.TemporaryDirectory() as tmp_dir:
            cfg_path = Path(tmp_dir) / "subfolder" / "config.json"
            save_vault_config(
                vault_title="My Vault",
                brand_text="Custom Brand",
                title_prefix="PREFIX: ",
                config_path=cfg_path,
            )
            self.assertTrue(cfg_path.is_file())

            loaded = load_vault_config(cfg_path)
            self.assertEqual(loaded["vault_title"], "My Vault")
            self.assertEqual(loaded["brand_text"], "Custom Brand")
            self.assertEqual(loaded["title_prefix"], "PREFIX: ")

            # Direct re-export check
            loaded_direct = direct_load(cfg_path)
            self.assertEqual(loaded_direct, loaded)


if __name__ == "__main__":
    unittest.main()
