"""
kykloi.core.config - Centralized Vault Configuration Management.
Part of Project Kykloi.
Provides loading, saving, and defaults for vault identity parameters.
"""

from __future__ import annotations

import json
from pathlib import Path

from kykloi.paths import CONFIG_PATH

DEFAULT_CONFIG: dict[str, str] = {
    "vault_title": "Κύκλοι",
    "brand_text": "JmB²",
    "title_prefix": "",
}


def load_vault_config(config_path: Path = CONFIG_PATH) -> dict[str, str]:
    """Loads vault identity configuration from disk, falling back to defaults."""
    config = dict(DEFAULT_CONFIG)
    if config_path.is_file():
        try:
            with open(config_path, "r", encoding="utf-8") as f:
                data = json.load(f)
            if isinstance(data, dict):
                for k in ("vault_title", "brand_text", "title_prefix"):
                    if k in data and isinstance(data[k], str):
                        config[k] = data[k]
        except Exception:
            pass
    return config


def save_vault_config(
    vault_title: str,
    brand_text: str,
    title_prefix: str = "",
    config_path: Path = CONFIG_PATH,
) -> None:
    """Persists vault identity configuration to disk atomically."""
    config_data = {
        "vault_title": vault_title,
        "brand_text": brand_text,
        "title_prefix": title_prefix,
    }
    config_path.parent.mkdir(parents=True, exist_ok=True)
    temp_file = config_path.with_suffix(".tmp")
    with open(temp_file, "w", encoding="utf-8") as f:
        json.dump(config_data, f, indent=2, ensure_ascii=False)
        f.write("\n")
    temp_file.replace(config_path)


__all__ = [
    "DEFAULT_CONFIG",
    "load_vault_config",
    "save_vault_config",
]
