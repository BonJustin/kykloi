#!/usr/bin/env python3
"""
system/build/build.py - Zero-Dependency Deterministic SSG Compiler.
Part of Project Kykloi (v0.7.0).
Leverages vault_index.db SQLite ledger for O(1) stat-cached incremental builds.
Features Tiered Multi-Engine AES-256-GCM Acceleration with Deterministic Fallback.
Priority Order:
  1. Native OS C-ABI Shared Libraries (CommonCrypto / CNG / OpenSSL EVP)
  2. Host Python Compiled Packages (cryptography / pycryptodome)
  3. Pure-Python Baseline Engine (Zero-Dependency Fallback)
"""

import argparse
import concurrent.futures
import getpass
import hashlib
import html
import json
import logging
import multiprocessing
import os
import re
import shutil
import sqlite3
import subprocess
import sys
import urllib.parse
from dataclasses import dataclass
from pathlib import Path
from typing import Optional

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
from kykloi.logger import get_logger, setup_logging, timed_step
from kykloi.normalize.cli import (
    recover_uncommitted_journal,
    sync_db_with_disk,
)
from kykloi.normalize.db import BuildArtifactRecord, VaultDB
from kykloi.normalize.scanner import is_junk_path
from kykloi.paths import (
    ABOUT_MD_PATH,
    PROJECT_ROOT,
)
from kykloi.paths import (
    BUILD_DIR as APP_DIR,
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
from kykloi.tools.pandoc import (
    MIN_PANDOC_VERSION,
    compute_file_hash,
    probe_pandoc_version,
    resolve_pandoc_binary,
)

__all__ = [
    "ACTIVE_ENGINE_NAME",
    "CONFIG_PATH",
    "DEFAULT_CONFIG",
    "MIN_PANDOC_VERSION",
    "_resolve_active_crypto_engine",
    "aes_gcm_encrypt",
    "compute_file_hash",
    "compute_global_dependencies_hash",
    "compute_passphrase_fingerprint",
    "derive_key",
    "encrypt_binary_file",
    "encrypt_payload",
    "load_vault_config",
    "main",
    "probe_pandoc_version",
    "resolve_pandoc_binary",
    "save_vault_config",
    "verify_cryptographic_engine",
]

# ===========================================================================
# 4. PATHS & PIPELINE DEFINITIONS
# ===========================================================================

SRC = Path(os.environ.get("KYKLOI_CONTENT_DIR") or DEFAULT_CONTENT_DIR).resolve()
DST = Path(os.environ.get("KYKLOI_DIST_DIR") or DEFAULT_DIST_DIR).resolve()
NORM_DB_PATH = Path(os.environ.get("KYKLOI_DB_PATH") or DEFAULT_NORM_DB).resolve()

DEFAULTS_YAML = APP_DIR / "html-config.yaml"
DEFAULT_TEMPLATE = APP_DIR / "templates" / "pandoc-template.html"
LUA_FILTER = APP_DIR / "translate-links.lua"
SEARCH_DB_FILE = DST / "search.db"
CONFIG_PATH = Path(os.environ.get("KYKLOI_CONFIG_PATH", DEFAULT_CONFIG_PATH)).resolve()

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


@dataclass(frozen=True)
class CompileTask:
    md_path: Path
    out_path: Path
    template_path: Path
    relative_root: str
    doc_title: str
    defaults_yaml: Path
    lua_filter: Path
    bibliography_path: Optional[Path]
    is_secure: bool
    passphrase: Optional[str]
    dry_run: bool
    pandoc_bin: str
    brand_text: str = "JmB²"
    title_prefix: str = ""
    has_citations: bool = False
    csl_path: Optional[Path] = None


@dataclass(frozen=True)
class EncryptBlobTask:
    src_path: Path
    dst_path: Path
    passphrase: str
    dry_run: bool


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


# ===========================================================================
# 5. GLOBAL DEPENDENCY HASHING
# ===========================================================================


def compute_global_dependencies_hash(
    bibliography_file: Optional[Path] = None,
    config_file: Optional[Path] = None,
) -> str:
    hasher = hashlib.sha256()
    target_config = config_file or CONFIG_PATH
    tracked = [
        DEFAULTS_YAML,
        LUA_FILTER,
        DEFAULT_TEMPLATE,
        target_config,
        Path(__file__).resolve(),
    ]
    if bibliography_file and bibliography_file.is_file():
        tracked.append(bibliography_file)

    for f in tracked:
        if f.is_file():
            hasher.update(f.name.encode("utf-8"))
            hasher.update(compute_file_hash(f).encode("utf-8"))
    return hasher.hexdigest()


# ===========================================================================
# 6. SQLITE FTS5 SEARCH GENERATION
# ===========================================================================


def build_sqlite_search_index(
    records: list[dict], out_path: Path, dry_run: bool
) -> None:
    if dry_run:
        return

    out_path.parent.mkdir(parents=True, exist_ok=True)
    tmp_path = out_path.with_suffix(".tmp.db")
    if tmp_path.exists():
        tmp_path.unlink()

    try:
        conn = sqlite3.connect(tmp_path)
        cursor = conn.cursor()
        cursor.execute("PRAGMA page_size = 4096;")
        cursor.execute("PRAGMA journal_mode = OFF;")
        cursor.execute("PRAGMA synchronous = OFF;")

        cursor.execute(
            """
            CREATE VIRTUAL TABLE docs_fts USING fts5(
                title,
                keywords,
                date_edtf,
                url UNINDEXED,
                tokenize='porter unicode61'
            );
            """
        )

        cursor.executemany(
            """
            INSERT INTO docs_fts (title, keywords, date_edtf, url)
            VALUES (?, ?, ?, ?);
            """,
            [
                (
                    r.get("title", ""),
                    r.get("keywords", ""),
                    r.get("date_edtf", ""),
                    r.get("url", ""),
                )
                for r in records
            ],
        )

        conn.commit()
        cursor.execute("INSERT INTO docs_fts(docs_fts) VALUES('optimize');")
        conn.commit()
        cursor.execute("VACUUM;")
        conn.close()

        tmp_path.replace(out_path)
        get_logger("search").info(
            "Generated search index: %d record(s) indexed (%d bytes) at %s",
            len(records),
            out_path.stat().st_size,
            out_path.name,
        )

    except Exception:
        if tmp_path.exists():
            tmp_path.unlink()
        raise


# ===========================================================================
# 7. COMPILATION WORKERS
# ===========================================================================


def compile_markdown_worker(task: CompileTask) -> tuple[Path, bool, Optional[str]]:
    if task.dry_run:
        return task.md_path, True, None

    css_files = ["assets/css/pico.css", "assets/css/style.css"]

    if not task.is_secure:
        cmd = [
            task.pandoc_bin,
            str(task.md_path),
            "--defaults",
            str(task.defaults_yaml),
            "--template",
            str(task.template_path),
            "--lua-filter",
            str(task.lua_filter),
            "-V",
            f"relative_root={task.relative_root}",
            "-V",
            f"pagetitle={task.doc_title}",
            "-V",
            f"brand_text={task.brand_text}",
            f"--math-method=katex:{task.relative_root}assets/katex/",
            "-o",
            str(task.out_path),
        ]
        if task.title_prefix:
            cmd.extend(["-V", f"title-prefix={task.title_prefix}"])
        if task.has_citations or task.bibliography_path:
            cmd.append("--citeproc")
            if task.bibliography_path:
                cmd.extend(
                    [
                        f"--bibliography={str(task.bibliography_path.resolve())}",
                    ]
                )
            if task.csl_path:
                cmd.extend([f"--csl={str(task.csl_path.resolve())}"])

        for css in css_files:
            cmd.extend(["--css", f"{task.relative_root}{css}"])

        task.out_path.parent.mkdir(parents=True, exist_ok=True)
        res = subprocess.run(cmd, capture_output=True, text=True)
        if res.returncode != 0:
            return task.md_path, False, res.stderr.strip()
        return task.md_path, True, None

    if not task.passphrase:
        return (
            task.md_path,
            False,
            "Cannot compile secure file: No passphrase provided.",
        )

    env = os.environ.copy()
    env["KYKLOI_SECURE_BUILD"] = "1"

    body_cmd = [
        task.pandoc_bin,
        str(task.md_path),
        "--defaults",
        str(task.defaults_yaml),
        "--lua-filter",
        str(task.lua_filter),
        f"--math-method=katex:{task.relative_root}assets/katex/",
    ]
    if task.has_citations or task.bibliography_path:
        body_cmd.append("--citeproc")
        if task.bibliography_path:
            body_cmd.extend([f"--bibliography={str(task.bibliography_path.resolve())}"])
        if task.csl_path:
            body_cmd.extend([f"--csl={str(task.csl_path.resolve())}"])

    body_res = subprocess.run(body_cmd, capture_output=True, text=True, env=env)
    if body_res.returncode != 0:
        return task.md_path, False, f"Body compilation error: {body_res.stderr.strip()}"

    try:
        ciphertext_b64 = encrypt_payload(body_res.stdout, task.passphrase)
    except Exception as e:
        return task.md_path, False, f"Encryption failed: {e}"

    envelope_cmd = [
        task.pandoc_bin,
        str(task.md_path),
        "--defaults",
        str(task.defaults_yaml),
        "--template",
        str(task.template_path),
        f"--math-method=katex:{task.relative_root}assets/katex/",
        "-V",
        f"relative_root={task.relative_root}",
        "-V",
        f"pagetitle={task.doc_title}",
        "-V",
        f"brand_text={task.brand_text}",
        "-V",
        "encrypted=true",
    ]
    if task.title_prefix:
        envelope_cmd.extend(["-V", f"title-prefix={task.title_prefix}"])
    for css in css_files:
        envelope_cmd.extend(["--css", f"{task.relative_root}{css}"])

    envelope_res = subprocess.run(envelope_cmd, capture_output=True, text=True)
    if envelope_res.returncode != 0:
        return (
            task.md_path,
            False,
            f"Envelope generation error: {envelope_res.stderr.strip()}",
        )

    try:
        final_html = envelope_res.stdout.replace(
            "__KYKLOI_ENCRYPTED_PAYLOAD__", ciphertext_b64
        )
        task.out_path.parent.mkdir(parents=True, exist_ok=True)
        tmp_out = task.out_path.with_suffix(task.out_path.suffix + ".tmp")
        with open(tmp_out, "w", encoding="utf-8") as f:
            f.write(final_html)
        tmp_out.replace(task.out_path)
    except OSError as e:
        return task.md_path, False, f"Disk write error: {e}"

    return task.md_path, True, None


def encrypt_blob_worker(task: EncryptBlobTask) -> tuple[Path, bool, Optional[str]]:
    if task.dry_run:
        return task.src_path, True, None

    try:
        encrypt_binary_file(task.src_path, task.dst_path, task.passphrase)
        return task.src_path, True, None
    except Exception as exc:
        return task.src_path, False, str(exc)


def prune_orphans(dst_dir: Path, expected_files: set[Path], dry_run: bool) -> int:
    if not dst_dir.exists():
        return 0

    orphans_removed = 0
    for item in list(dst_dir.rglob("*")):
        if item.is_file() and item.resolve() not in expected_files:
            if not dry_run:
                item.unlink()
            orphans_removed += 1

    for dirpath in sorted(dst_dir.rglob("*"), key=lambda p: len(p.parts), reverse=True):
        if dirpath.is_dir() and not any(dirpath.iterdir()):
            if not dry_run:
                dirpath.rmdir()

    return orphans_removed


def resolve_canonical_file(
    filename_or_path: str,
    canonical_map: dict[str, Path],
    relative_parent: Path,
) -> Optional[Path]:
    """
    Resolves a file reference deterministically:
    1. Checks the database canonical map (case-insensitive filename match anywhere in vault).
    2. Falls back to relative disk path from current note's parent directory.
    """
    clean_name = Path(filename_or_path).name.lower()
    if clean_name in canonical_map:
        candidate = canonical_map[clean_name]
        if candidate.is_file():
            return candidate

    rel_candidate = (relative_parent / filename_or_path).resolve()
    if rel_candidate.is_file():
        return rel_candidate

    return None


def find_vault_bibliography(
    src_root: Path, canonical_map: Optional[dict[str, Path]] = None
) -> Optional[Path]:
    candidates = ["references.bib", "library.bib", "bibliography.bib"]
    if canonical_map:
        for candidate in candidates:
            if candidate in canonical_map:
                p = canonical_map[candidate]
                if p.is_file():
                    return p
    for candidate in candidates:
        p = src_root / candidate
        if p.is_file():
            return p
    for candidate in candidates:
        for found in src_root.rglob(candidate):
            if found.is_file():
                return found
    return None


# ===========================================================================
# 8. PIPELINE ORCHESTRATION (LEDGER INTEGRATED)
# ===========================================================================


def main():
    global SRC, DST, NORM_DB_PATH, SEARCH_DB_FILE, CONFIG_PATH
    args = parse_args()
    if args.src:
        SRC = args.src.resolve()
    if args.dst:
        DST = args.dst.resolve()
        SEARCH_DB_FILE = DST / "search.db"
    if args.db_path:
        NORM_DB_PATH = args.db_path.resolve()
    if args.config_path:
        CONFIG_PATH = args.config_path.resolve()
    log_file_path = Path(args.log_file).resolve() if args.log_file else None
    log = setup_logging(
        subsystem="compiler",
        verbose=args.verbose,
        log_file=log_file_path,
        enable_console=True,
    )

    with timed_step(
        log, "Cryptographic Self-Test (NIST AES-256-GCM KAT)", logging.DEBUG
    ):
        try:
            verify_cryptographic_engine()
            log.info("Cryptographic accelerator active: [%s]", ACTIVE_ENGINE_NAME)
        except RuntimeError as err:
            log.critical("Cryptographic verification failure: %s", err)
            sys.exit(1)

    with timed_step(log, "Pandoc Binary Resolution", logging.DEBUG):
        try:
            pandoc_bin = resolve_pandoc_binary(PROJECT_ROOT)
            log.info("Resolved Pandoc executable: %s", pandoc_bin)
        except FileNotFoundError as err:
            log.critical("Toolchain dependency error: %s", err)
            sys.exit(1)

    for path, desc in [
        (SRC, "Source directory"),
        (DEFAULTS_YAML, "Pandoc defaults configuration"),
        (DEFAULT_TEMPLATE, "Content template"),
        (LUA_FILTER, "Lua link translation filter"),
    ]:
        if not path.exists():
            log.error("Missing required pipeline dependency: %s at %s", desc, path)
            sys.exit(1)

    if not NORM_DB_PATH.is_file():
        log.critical(
            "Vault ledger missing at '%s'. Normalization is required before building.\n"
            "Run: python system/launch.py --normalize (or select option [3] in the control menu).",
            NORM_DB_PATH,
        )
        sys.exit(1)

    with VaultDB(NORM_DB_PATH) as db:
        db.init_schema()
        recover_uncommitted_journal(SRC, db)

        vault_config = load_vault_config(CONFIG_PATH)
        central_bib = find_vault_bibliography(SRC)
        current_global_hash = compute_global_dependencies_hash(
            central_bib, config_file=CONFIG_PATH
        )
        old_global_hash = db.get_meta("__GLOBAL_DEPENDENCIES__")
        global_deps_changed = old_global_hash != current_global_hash

        if global_deps_changed:
            log.info(
                "Core templates/toolchain modified. Triggering full re-compilation."
            )

        with timed_step(log, "Ledger Synchronization & Fast Stat Check"):
            sync_db_with_disk(SRC, db)
            vault_records = list(db.get_all_files().values())
            doc_metadata_map = db.get_all_doc_metadata()
            existing_artifacts = db.get_all_build_artifacts()

        canonical_map: dict[str, Path] = {
            rec.canonical_filename.lower(): (SRC / rec.rel_path).resolve()
            for rec in vault_records
        }
        if not central_bib:
            central_bib = find_vault_bibliography(SRC, canonical_map)

        md_records = [r for r in vault_records if not r.is_media]
        media_records = [r for r in vault_records if r.is_media]
        has_secure_files = any(r.is_secure for r in vault_records)

        passphrase = args.password
        if has_secure_files and not passphrase and not args.dry_run:
            if not sys.stdin.isatty():
                log.error(
                    "Passphrase required for /secure/ notes in non-interactive environment. "
                    "Provide --password or set KYKLOI_ENCRYPT_KEY."
                )
                sys.exit(1)

            try:
                passphrase = getpass.getpass("Enter passphrase for /secure/ notes: ")
            except (OSError, EOFError):
                log.error("Terminal disconnected: Unable to prompt for passphrase.")
                sys.exit(1)

            if not passphrase:
                log.error("Passphrase required for secure notes.")
                sys.exit(1)

        # Defer directory purging until after passphrase acquisition succeeds
        if args.clean:
            if DST.exists() and not args.dry_run:
                shutil.rmtree(DST)
            if not args.dry_run:
                db.clear_build_state()

        DST.mkdir(parents=True, exist_ok=True)

        passphrase_changed = False
        current_key_fingerprint = ""
        if has_secure_files and passphrase:
            current_key_fingerprint = compute_passphrase_fingerprint(passphrase)
            old_key_fingerprint = db.get_meta("__PASSPHRASE_FINGERPRINT__")
            if old_key_fingerprint and old_key_fingerprint != current_key_fingerprint:
                passphrase_changed = True
                log.info(
                    "Passphrase rotation detected. Invalidating encrypted document cache."
                )

        expected_outputs: set[Path] = set()
        compile_tasks: list[CompileTask] = []
        encrypt_blob_tasks: list[EncryptBlobTask] = []
        asset_sync_jobs: list[tuple[Path, Path, Optional[bytes]]] = []
        staged_artifacts: list[BuildArtifactRecord] = []

        # -------------------------------------------------------------------
        # Media & Binary Assets Dispatch
        # -------------------------------------------------------------------
        for rec in media_records:
            src_path = SRC / rec.rel_path
            rel_posix = Path(rec.rel_path)

            if rec.is_secure:
                target = DST / rel_posix.with_name(rel_posix.name + ".enc")
                rel_target_str = target.relative_to(DST).as_posix()
                expected_outputs.add(target.resolve())
                staged_artifacts.append(
                    BuildArtifactRecord(rel_target_str, rec.sha256, "encrypted_blob")
                )

                cached_art = existing_artifacts.get(rel_target_str)
                if (
                    not target.exists()
                    or passphrase_changed
                    or not cached_art
                    or cached_art.source_sha256 != rec.sha256
                ):
                    encrypt_blob_tasks.append(
                        EncryptBlobTask(
                            src_path=src_path,
                            dst_path=target,
                            passphrase=passphrase or "",
                            dry_run=args.dry_run,
                        )
                    )
            else:
                target = DST / rel_posix
                rel_target_str = target.relative_to(DST).as_posix()
                expected_outputs.add(target.resolve())
                staged_artifacts.append(
                    BuildArtifactRecord(rel_target_str, rec.sha256, "media")
                )

                cached_art = existing_artifacts.get(rel_target_str)
                if (
                    not target.exists()
                    or not cached_art
                    or cached_art.source_sha256 != rec.sha256
                ):
                    asset_sync_jobs.append((src_path, target, None))

        # -------------------------------------------------------------------
        # Markdown Documents Dispatch
        # -------------------------------------------------------------------
        for rec in md_records:
            src_path = SRC / rec.rel_path
            rel = Path(rec.rel_path)
            out = DST / rel.with_suffix(".html")
            rel_out_str = out.relative_to(DST).as_posix()
            expected_outputs.add(out.resolve())

            staged_artifacts.append(
                BuildArtifactRecord(
                    rel_out_str,
                    rec.sha256,
                    "encrypted_html" if rec.is_secure else "html",
                )
            )

            depth = len(rel.parent.parts) if rel.parent != Path(".") else 0
            relative_root = ("../" * depth) if depth > 0 else ""

            cached_art = existing_artifacts.get(rel_out_str)
            md_content_changed = (
                not cached_art or cached_art.source_sha256 != rec.sha256
            )

            is_dirty = (
                not out.exists()
                or global_deps_changed
                or md_content_changed
                or (rec.is_secure and passphrase_changed)
            )

            meta = doc_metadata_map.get(rec.canonical_filename)
            doc_title = meta.title if meta else rec.stem.replace("-", " ").title()
            has_cites = meta.has_citations if meta else False

            task_bib = None
            task_csl = None

            if has_cites:
                try:
                    content_preview = src_path.read_text(encoding="utf-8")
                    _, _, _, _, custom_bib, csl_style = extract_frontmatter_metadata(
                        content_preview, rec.stem
                    )
                    if custom_bib:
                        task_bib = resolve_canonical_file(
                            custom_bib, canonical_map, src_path.parent
                        )
                    elif central_bib:
                        task_bib = central_bib

                    if csl_style:
                        task_csl = resolve_canonical_file(
                            csl_style, canonical_map, src_path.parent
                        )
                except (OSError, UnicodeDecodeError):
                    task_bib = central_bib

            if is_dirty:
                compile_tasks.append(
                    CompileTask(
                        md_path=src_path,
                        out_path=out,
                        template_path=DEFAULT_TEMPLATE,
                        relative_root=relative_root,
                        doc_title=doc_title,
                        defaults_yaml=DEFAULTS_YAML,
                        lua_filter=LUA_FILTER,
                        bibliography_path=task_bib,
                        csl_path=task_csl,
                        is_secure=rec.is_secure,
                        passphrase=passphrase,
                        dry_run=args.dry_run,
                        pandoc_bin=pandoc_bin,
                        brand_text=vault_config["brand_text"],
                        title_prefix=vault_config["title_prefix"],
                        has_citations=has_cites,
                    )
                )

        # -------------------------------------------------------------------
        # Search Records Generation
        # -------------------------------------------------------------------
        search_records: list[dict] = []
        for idx, rec in enumerate(md_records):
            raw_url = Path(rec.rel_path).with_suffix(".html").as_posix().lstrip("/")
            clean_url = urllib.parse.quote(raw_url, safe="/")
            meta = doc_metadata_map.get(rec.canonical_filename)
            search_records.append(
                {
                    "id": idx + 1,
                    "title": meta.title if meta else rec.stem.replace("-", " ").title(),
                    "keywords": meta.keywords if meta else "",
                    "date_edtf": meta.date_edtf if meta else "",
                    "url": clean_url,
                }
            )

        expected_outputs.add(SEARCH_DB_FILE.resolve())

        # -------------------------------------------------------------------
        # Pre-compile Alphabetical Lowercase Tag List
        # -------------------------------------------------------------------
        unique_tags: set[str] = set()
        for rec in md_records:
            meta = doc_metadata_map.get(rec.canonical_filename)
            if not meta or not meta.keywords:
                continue
            for token in re.split(r"[,;\s]+", meta.keywords):
                cleaned = token.strip().lstrip("#").strip().lower()
                if cleaned:
                    unique_tags.add(cleaned)

        if unique_tags:
            sorted_tags = sorted(unique_tags)
            tags_html = "\n".join(
                f'                                    <li><a href="#" class="tag-pill" data-tag="{html.escape(t, quote=True)}">#{html.escape(t)}</a></li>'
                for t in sorted_tags
            )
        else:
            tags_html = '                                    <li class="empty-tags-hint" style="list-style: none; color: var(--pico-muted-color); font-size: 0.9rem;">No tags found.</li>'

        # -------------------------------------------------------------------
        # Compile About Tab Content (system/about.md) via Pandoc
        # -------------------------------------------------------------------
        about_md_path = ABOUT_MD_PATH
        if about_md_path.is_file():
            about_cmd = [
                pandoc_bin,
                str(about_md_path),
                "--defaults",
                str(DEFAULTS_YAML),
                "--lua-filter",
                str(LUA_FILTER),
                "--math-method=katex:assets/katex/",
            ]
            res = subprocess.run(about_cmd, capture_output=True, text=True)
            if res.returncode == 0 and res.stdout.strip():
                about_html = res.stdout.strip()
            else:
                log.warning(
                    "Failed to compile system/about.md with Pandoc (%s); using fallback.",
                    res.stderr.strip(),
                )
                about_html = (
                    "<p>Welcome to Kykloi!</p>\n"
                    "<p>Use the search bar above to query titles, keywords, or dates, "
                    "or browse recent items and topics using the tabs above.</p>"
                )
        else:
            about_html = (
                "<p>Welcome to Kykloi!</p>\n"
                "<p>Use the search bar above to query titles, keywords, or dates, "
                "or browse recent items and topics using the tabs above.</p>"
            )

        # -------------------------------------------------------------------
        # Static Assets Sync (UI Functional & Root Icons)
        # -------------------------------------------------------------------
        for folder_name, cat in [("assets", "asset"), ("root", "asset")]:
            src_dir = APP_DIR / folder_name
            if not src_dir.exists():
                continue
            for p in src_dir.rglob("*"):
                if p.is_file() and not is_junk_path(p, src_dir):
                    rel_p = p.relative_to(src_dir)
                    target = DST / (
                        "assets" / rel_p if folder_name == "assets" else rel_p
                    )
                    rel_target_str = target.relative_to(DST).as_posix()
                    expected_outputs.add(target.resolve())

                    is_templated = p.name in ("index.html", "site.webmanifest")
                    if is_templated:
                        raw_text = p.read_text(encoding="utf-8")
                        transformed_text = (
                            raw_text.replace(
                                "{{VAULT_TITLE}}", vault_config["vault_title"]
                            )
                            .replace("{{BRAND_TEXT}}", vault_config["brand_text"])
                            .replace("{{TAGS_LIST}}", tags_html)
                            .replace("{{ABOUT_CONTENT}}", about_html)
                        )
                        transformed_bytes = transformed_text.encode("utf-8")
                        h = hashlib.sha256(transformed_bytes).hexdigest()
                    else:
                        transformed_bytes = None
                        h = compute_file_hash(p)

                    staged_artifacts.append(BuildArtifactRecord(rel_target_str, h, cat))

                    cached_art = existing_artifacts.get(rel_target_str)
                    if (
                        not target.exists()
                        or not cached_art
                        or cached_art.source_sha256 != h
                        or (is_templated and global_deps_changed)
                    ):
                        asset_sync_jobs.append((p, target, transformed_bytes))

        with timed_step(log, "Artifact Pruning", logging.DEBUG):
            orphans_pruned = prune_orphans(
                dst_dir=DST, expected_files=expected_outputs, dry_run=args.dry_run
            )
            if orphans_pruned:
                log.info("Pruned %d orphaned artifact(s) from target.", orphans_pruned)

        if asset_sync_jobs:
            log.info("Synchronizing %d static/media asset(s)...", len(asset_sync_jobs))
            for src_file, target_file, transformed_bytes in asset_sync_jobs:
                if not args.dry_run:
                    target_file.parent.mkdir(parents=True, exist_ok=True)
                    if transformed_bytes is not None:
                        target_file.write_bytes(transformed_bytes)
                    else:
                        shutil.copy2(src_file, target_file)
                log.debug(
                    "Synchronized asset: %s -> %s", src_file.name, target_file.name
                )

        failed = 0
        mp_context = multiprocessing.get_context("spawn")

        if encrypt_blob_tasks:
            log.info("Encrypting %d binary blob(s)...", len(encrypt_blob_tasks))
            with timed_step(
                log, f"Binary Blob Encryption ({len(encrypt_blob_tasks)} items)"
            ):
                with concurrent.futures.ProcessPoolExecutor(
                    max_workers=args.workers, mp_context=mp_context
                ) as executor:
                    futures = [
                        executor.submit(encrypt_blob_worker, t)
                        for t in encrypt_blob_tasks
                    ]
                    for future in concurrent.futures.as_completed(futures):
                        path, ok, err = future.result()
                        if not ok:
                            failed += 1
                            log.error("Failed to encrypt blob %s: %s", path.name, err)
                        else:
                            log.debug("Encrypted binary asset: %s", path.name)

        if compile_tasks:
            log.info("Compiling %d Markdown document(s)...", len(compile_tasks))
            with timed_step(
                log, f"Markdown Compilation ({len(compile_tasks)} documents)"
            ):
                with concurrent.futures.ProcessPoolExecutor(
                    max_workers=args.workers, mp_context=mp_context
                ) as executor:
                    futures = [
                        executor.submit(compile_markdown_worker, t)
                        for t in compile_tasks
                    ]
                    for future in concurrent.futures.as_completed(futures):
                        path, ok, err = future.result()
                        if not ok:
                            failed += 1
                            log.error("Compilation error in %s: %s", path.name, err)
                        else:
                            log.debug("Compiled: %s", path.name)
        else:
            log.info(
                "Document compilation cache hit. All %d documents are up-to-date.",
                len(md_records),
            )

        if failed == 0:
            search_index_needed = (
                not SEARCH_DB_FILE.exists()
                or len(compile_tasks) > 0
                or orphans_pruned > 0
            )
            if search_index_needed:
                build_sqlite_search_index(
                    search_records, SEARCH_DB_FILE, dry_run=args.dry_run
                )

            if not args.dry_run:
                valid_target_paths = {r.target_rel_path for r in staged_artifacts}
                db.upsert_build_artifacts(staged_artifacts)
                db.prune_build_artifacts(valid_target_paths)
                db.set_meta("__GLOBAL_DEPENDENCIES__", current_global_hash)
                if passphrase and current_key_fingerprint:
                    db.set_meta("__PASSPHRASE_FINGERPRINT__", current_key_fingerprint)
                if SEARCH_DB_FILE.exists():
                    db.set_meta("__SEARCH_DB_HASH__", compute_file_hash(SEARCH_DB_FILE))

            log.info("Build pipeline completed successfully.")
        else:
            log.error(
                "Build failed with %d error(s). Ledger build artifacts retained in prior state.",
                failed,
            )
            sys.exit(1)


if __name__ == "__main__":
    try:
        main()
    except KeyboardInterrupt:
        sys.stderr.write("\n[Kykloi] Build process cancelled by user.\n")
        sys.exit(130)
