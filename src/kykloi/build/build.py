#!/usr/bin/env python3
"""
system/build/build.py - Static Site Generator Compatibility Shim.
Part of Project Kykloi.
Delegates execution to kykloi.pipelines.html_ssg.HtmlSSGPipeline.
"""

import argparse
import json
import os
import sys
from pathlib import Path

from kykloi.core.frontmatter import extract_frontmatter_metadata
from kykloi.crypto import (
    ACTIVE_ENGINE_NAME,
    _resolve_active_crypto_engine,
    aes_gcm_encrypt,
    compute_passphrase_fingerprint,
    derive_key,
    encrypt_binary_file,
    encrypt_payload,
    verify_cryptographic_engine,
)
from kykloi.normalize.cli import (
    recover_uncommitted_journal,
    sync_db_with_disk,
)
from kykloi.paths import (
    CONFIG_PATH as DEFAULT_CONFIG_PATH,
)
from kykloi.paths import (
    CONTENT_DIR as DEFAULT_CONTENT_DIR,
)
from kykloi.paths import (
    DIST_DIR as DEFAULT_DIST_DIR,
)
from kykloi.paths import (
    NORM_DB_PATH as DEFAULT_NORM_DB,
)
from kykloi.pipelines.html_ssg import (
    CompileTask,
    EncryptBlobTask,
    HtmlSSGPipeline,
    build_sqlite_search_index,
    compile_markdown_worker,
    encrypt_blob_worker,
    prune_orphans,
)
from kykloi.pipelines.html_ssg.pipeline import (
    DEFAULT_TEMPLATE,
    DEFAULTS_YAML,
    LUA_FILTER,
    compute_global_dependencies_hash,
)
from kykloi.storage.db import VaultDB
from kykloi.tools.pandoc import (
    MIN_PANDOC_VERSION,
    compute_file_hash,
    probe_pandoc_version,
    resolve_pandoc_binary,
)

SRC = Path(os.environ.get("KYKLOI_CONTENT_DIR") or DEFAULT_CONTENT_DIR).resolve()
DST = Path(os.environ.get("KYKLOI_DIST_DIR") or DEFAULT_DIST_DIR).resolve()
NORM_DB_PATH = Path(os.environ.get("KYKLOI_DB_PATH") or DEFAULT_NORM_DB).resolve()
CONFIG_PATH = Path(
    os.environ.get("KYKLOI_CONFIG_PATH") or DEFAULT_CONFIG_PATH
).resolve()

DEFAULT_CONFIG = {
    "vault_title": "Κύκλοι",
    "brand_text": "JmB²",
    "title_prefix": "",
}


def load_vault_config(config_path: Path = CONFIG_PATH) -> dict[str, str]:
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


def parse_args():
    p = argparse.ArgumentParser(
        description="Deterministic Archival Static Site Generator (Zero-Dependency Cryptography & SQLite FTS5)."
    )
    p.add_argument(
        "--clean", action="store_true", help="Purge destination directory and manifest."
    )
    p.add_argument("--dry-run", action="store_true", help="Simulate build pipeline.")
    p.add_argument(
        "--verbose", action="store_true", help="Output granular diagnostic logs."
    )
    p.add_argument(
        "--workers",
        type=int,
        default=os.cpu_count() or 4,
        help="Worker concurrency pool.",
    )
    p.add_argument(
        "--password",
        type=str,
        default=os.environ.get("KYKLOI_ENCRYPT_KEY"),
        help="Secure passphrase.",
    )
    p.add_argument(
        "--log-file",
        type=str,
        default=None,
        help="Destination path for persistent diagnostic logs.",
    )
    p.add_argument(
        "--src",
        type=Path,
        default=None,
        help="Override source content directory.",
    )
    p.add_argument(
        "--dst",
        type=Path,
        default=None,
        help="Override output destination directory.",
    )
    p.add_argument(
        "--db-path",
        type=Path,
        default=None,
        help="Override SQLite ledger path.",
    )
    p.add_argument(
        "--config-path",
        type=Path,
        default=None,
        help="Override JSON configuration path.",
    )
    return p.parse_args()


def main():
    args = parse_args()
    src = args.src.resolve() if args.src else SRC
    dst = args.dst.resolve() if args.dst else DST
    db_path = args.db_path.resolve() if args.db_path else NORM_DB_PATH
    config_p = args.config_path.resolve() if args.config_path else CONFIG_PATH
    log_f = Path(args.log_file).resolve() if args.log_file else None

    vault_config = load_vault_config(config_p)
    pipeline = HtmlSSGPipeline()
    with VaultDB(db_path) as db:
        res = pipeline.build(
            content_dir=src,
            dist_dir=dst,
            db=db,
            config=vault_config,
            dry_run=args.dry_run,
            clean=args.clean,
            passphrase=args.password,
            log_file=log_f,
            workers=args.workers,
            verbose=args.verbose,
            config_path=config_p,
        )
        sys.exit(0 if res.success else 1)


__all__ = [
    "ACTIVE_ENGINE_NAME",
    "CONFIG_PATH",
    "CompileTask",
    "DEFAULT_CONFIG",
    "DEFAULTS_YAML",
    "DEFAULT_TEMPLATE",
    "EncryptBlobTask",
    "HtmlSSGPipeline",
    "LUA_FILTER",
    "MIN_PANDOC_VERSION",
    "NORM_DB_PATH",
    "_resolve_active_crypto_engine",
    "aes_gcm_encrypt",
    "build_sqlite_search_index",
    "compile_markdown_worker",
    "compute_file_hash",
    "compute_global_dependencies_hash",
    "compute_passphrase_fingerprint",
    "derive_key",
    "encrypt_binary_file",
    "encrypt_payload",
    "encrypt_blob_worker",
    "extract_frontmatter_metadata",
    "load_vault_config",
    "main",
    "probe_pandoc_version",
    "prune_orphans",
    "recover_uncommitted_journal",
    "resolve_pandoc_binary",
    "save_vault_config",
    "sync_db_with_disk",
    "verify_cryptographic_engine",
]

if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        sys.stderr.write("\n[Kykloi] Build process cancelled by user.\n")
        sys.exit(130)
