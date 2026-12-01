"""
kykloi.cli.tui - Interactive ANSI Terminal Control Plane & Maintenance Menu.
Part of Project Kykloi.
Provides interactive pipeline selection, vault health checks, note scaffolding,
passphrase session caching, and identity configuration.
"""

import getpass
import os
import sys
import webbrowser
from pathlib import Path
from typing import Optional

from kykloi.backup import run_interactive_backup
from kykloi.build import (
    ACTIVE_ENGINE_NAME,
    CONFIG_PATH,
    _resolve_active_crypto_engine,
)
from kykloi.cli.server import set_compiling_state
from kykloi.core.config import (
    load_vault_config,
    save_vault_config,
)
from kykloi.logger import get_logger
from kykloi.normalize.cli import (
    recover_uncommitted_journal,
    run_audit,
    run_normalization_pipeline,
    scaffold_new_document,
)
from kykloi.paths import (
    CONTENT_DIR,
    DIST_DIR,
    NORM_DB_PATH,
)
from kykloi.paths import (
    PROJECT_ROOT as ROOT_DIR,
)
from kykloi.pipelines import get_pipeline, list_pipelines
from kykloi.storage.db import VaultDB
from kykloi.storage.scanner import is_junk_path


def vault_has_secure_content(content_dir: Path = CONTENT_DIR) -> bool:
    """Checks whether the content tree contains any files under a 'secure' folder."""
    if not content_dir.exists():
        return False
    for path in content_dir.rglob("*"):
        if (
            path.is_file()
            and not is_junk_path(path, content_dir)
            and "secure" in path.relative_to(content_dir).parts
        ):
            return True
    return False


def ensure_build_prerequisites(
    session_password: Optional[str],
    content_dir: Path = CONTENT_DIR,
    db_path: Path = NORM_DB_PATH,
) -> tuple[bool, Optional[str]]:
    """
    Verifies that ledger normalization and security credentials are satisfied before compilation.
    Returns (can_proceed, effective_passphrase).
    """
    logger = get_logger("launcher")

    # 1. Run audit recipe first
    code, norm_plan, broken_links = run_audit(content_dir, db_path)

    # 2. If un-normalized filenames exist, prompt user to normalize them
    if norm_plan.has_changes:
        logger.warning("Un-normalized filenames detected.")
        try:
            ans = input("Normalize filenames on disk now? [Y/n]: ").strip().lower()
        except (KeyboardInterrupt, EOFError):
            print()
            return False, session_password

        if ans in ("", "y", "yes"):
            norm_code = run_normalization_pipeline(
                content_dir, db_path, auto_apply=True
            )
            if norm_code != 0:
                logger.error("Normalization failed. Build halted.")
                return False, session_password
        else:
            logger.error(
                "Compilation halted: Un-normalized filenames must be reconciled."
            )
            return False, session_password

    # 3. If broken links exist, notify and prompt user
    if broken_links:
        logger.warning("Vault contains %d broken reference(s).", len(broken_links))
        try:
            ans = (
                input("Proceed with site compilation despite broken links? [Y/n]: ")
                .strip()
                .lower()
            )
        except (KeyboardInterrupt, EOFError):
            print()
            return False, session_password

        if ans not in ("", "y", "yes"):
            logger.info("Compilation cancelled to allow link correction.")
            return False, session_password

    # 4. Secure passphrase acquisition
    effective_pw = session_password
    if vault_has_secure_content(content_dir) and not effective_pw:
        try:
            pw = getpass.getpass("Enter passphrase for /secure/ notes: ")
            effective_pw = pw.strip() or None
            if not effective_pw:
                logger.error("Passphrase required to compile secure vault documents.")
                return False, None
        except (KeyboardInterrupt, EOFError):
            print()
            logger.warning("Passphrase entry cancelled.")
            return False, session_password

    return True, effective_pw


def execute_build(
    clean: bool = False,
    passphrase: Optional[str] = None,
    log_file: Optional[str] = None,
    pipeline_name: str = "html",
    dry_run: bool = False,
    src: Optional[Path] = None,
    dst: Optional[Path] = None,
    db_path: Optional[Path] = None,
    config_path: Optional[Path] = None,
    workers: Optional[int] = None,
    verbose: bool = False,
) -> int:
    """
    Executes a build for one or all registered publishing pipelines, managing
    HTTP backpressure state (IS_COMPILING) and error reporting.
    """
    logger = get_logger("launcher")
    effective_src = src.resolve() if src else CONTENT_DIR
    effective_dst = dst.resolve() if dst else DIST_DIR
    effective_db = db_path.resolve() if db_path else NORM_DB_PATH
    effective_cfg = config_path.resolve() if config_path else CONFIG_PATH
    log_f = Path(log_file).resolve() if log_file else None

    if passphrase:
        os.environ["KYKLOI_ENCRYPT_KEY"] = passphrase

    set_compiling_state(True)
    try:
        available = list_pipelines()

        if pipeline_name == "all":
            if not available:
                logger.error("No publishing pipelines registered.")
                return 1

            all_ok = True
            for name, pipeline in available.items():
                logger.info("Executing pipeline: %s", name)
                cfg = load_vault_config(effective_cfg)
                with VaultDB(effective_db) as db:
                    res = pipeline.build(
                        content_dir=effective_src,
                        dist_dir=effective_dst,
                        db=db,
                        config=cfg,
                        dry_run=dry_run,
                        clean=clean,
                        passphrase=passphrase,
                        log_file=log_f,
                        workers=workers,
                        verbose=verbose,
                        config_path=effective_cfg,
                    )
                    if not res.success:
                        logger.error("Pipeline '%s' failed: %s", name, res.error)
                        all_ok = False
                    else:
                        logger.info(
                            "Pipeline '%s' completed successfully (%d artifacts in %.1fms).",
                            name,
                            res.artifacts_built,
                            res.duration_ms,
                        )
            return 0 if all_ok else 1
        else:
            pipeline = get_pipeline(pipeline_name)
            if pipeline is None:
                logger.error(
                    "Unknown pipeline '%s'. Available pipelines: %s",
                    pipeline_name,
                    ", ".join(available.keys()),
                )
                return 1

            logger.info(
                "Executing pipeline: %s (%s)", pipeline.name, pipeline.description
            )
            cfg = load_vault_config(effective_cfg)
            with VaultDB(effective_db) as db:
                res = pipeline.build(
                    content_dir=effective_src,
                    dist_dir=effective_dst,
                    db=db,
                    config=cfg,
                    dry_run=dry_run,
                    clean=clean,
                    passphrase=passphrase,
                    log_file=log_f,
                    workers=workers,
                    verbose=verbose,
                    config_path=effective_cfg,
                )
                if res.success:
                    logger.info(
                        "Pipeline '%s' completed successfully (%d artifacts in %.1fms).",
                        pipeline.name,
                        res.artifacts_built,
                        res.duration_ms,
                    )
                    return 0
                else:
                    logger.error("Pipeline '%s' failed: %s", pipeline.name, res.error)
                    return 1
    except KeyboardInterrupt:
        logger.warning("\nBuild cancelled by user.")
        return 130
    except Exception as exc:
        logger.error("Compilation encountered an unexpected error: %s", exc)
        return 1
    finally:
        set_compiling_state(False)


def get_ledger_status_tag() -> str:
    """Returns a short textual status tag summarizing vault index state."""
    if not NORM_DB_PATH.exists():
        return "Uninitialized"
    try:
        with VaultDB(NORM_DB_PATH) as db:
            db.init_schema()
            recover_uncommitted_journal(CONTENT_DIR, db)
            files = db.get_all_files().values()
            docs = sum(1 for f in files if not f.is_media)
            media = sum(1 for f in files if f.is_media)
            return f"Indexed ({docs} notes, {media} assets)"
    except Exception:
        return "Degraded"


def print_crypto_diagnostics():
    """Prints diagnostic telemetry for active cryptographic acceleration engine."""
    engine_name, _ = _resolve_active_crypto_engine()
    is_pure_python = "Pure-Python" in engine_name

    print("\n================== KYKLOI CRYPTOGRAPHIC STATUS ==================")
    print(f"  Current Engine:     {engine_name}")
    print(
        f"  Execution Mode:     {'BASELINE FALLBACK (Unaccelerated)' if is_pure_python else 'HARDWARE ACCELERATED'}"
    )
    print(f"  Active Interpreter: {sys.executable}")
    print("=================================================================")

    if is_pure_python:
        print("\n[!] Pure-Python fallback is active. Build operations on large secure")
        print("    media files will experience reduced throughput (~1 MB/s).\n")
    else:
        print("\n[+] System is fully optimized. Cryptographic operations will use")
        print("    native C-ABI / hardware intrinsics (AES-NI / NEON).\n")


def configure_identity_interactive():
    """Interactive wizard to update vault title, brand monogram, and browser tab prefix."""
    config = load_vault_config()
    print("\n================== CONFIGURE VAULT IDENTITY ==================")
    print("  Press Enter to retain the current value in brackets.")
    print("==============================================================")

    cur_title = config.get("vault_title", "Κύκλοι")
    try:
        new_title = input(f"  Vault Title [{cur_title}]: ").strip()
    except (KeyboardInterrupt, EOFError):
        print()
        return

    cur_brand = config.get("brand_text", "JmB²")
    try:
        new_brand = input(f"  Brand / Header Monogram [{cur_brand}]: ").strip()
    except (KeyboardInterrupt, EOFError):
        print()
        return

    cur_prefix = config.get("title_prefix", "")
    prefix_display = cur_prefix if cur_prefix else "(none)"
    try:
        new_prefix = input(f"  Note Tab Prefix [{prefix_display}]: ").strip()
    except (KeyboardInterrupt, EOFError):
        print()
        return

    final_title = new_title if new_title else cur_title
    final_brand = new_brand if new_brand else cur_brand
    final_prefix = new_prefix if new_prefix else cur_prefix

    save_vault_config(final_title, final_brand, final_prefix)
    print(f"\n[+] Saved identity configuration to {CONFIG_PATH.name}.")
    print("    Run [1] Build Vault or [2] Rebuild Site to apply changes.\n")


def interactive_menu(
    vault_url: str,
    initial_password: Optional[str],
    log_file: Optional[str] = None,
):
    """Main interactive terminal control loop for Project Kykloi."""
    session_password = initial_password
    logger = get_logger("menu")

    while True:
        vault_ready = (DIST_DIR / "index.html").is_file()
        status_line = (
            f"Vault: Ready ({vault_url})" if vault_ready else "Vault: Not Compiled"
        )
        pw_status = "Set" if session_password else "Not Set"

        is_fallback = "Pure-Python" in ACTIVE_ENGINE_NAME
        crypto_tag = (
            f"{ACTIVE_ENGINE_NAME} [SLOW]" if is_fallback else ACTIVE_ENGINE_NAME
        )
        ledger_tag = get_ledger_status_tag()
        pipelines = list_pipelines()
        pipeline_keys = list(pipelines.keys())
        pipeline_tag = ", ".join(pipeline_keys) if pipeline_keys else "none"

        print("\n==================== KYKLOI CONTROL PLANE ====================")
        print(f"  Status:     {status_line}")
        print(f"  Pipelines:  [{pipeline_tag}]")
        print(f"  Passphrase: [{pw_status}]")
        print(f"  Ledger:     [{ledger_tag}]")
        print(f"  Crypto:     [{crypto_tag}]")
        print("==============================================================")
        print("  [1] Build Vault (Static Site)")
        print("  [2] Rebuild Site (Clean Purge)")
        print("  [3] Audit Vault Health (Dead Links & Filename Check)")
        print("  [4] Normalize Vault Filenames (Renames On Disk)")
        print("  [5] Scaffold New Archival Note")
        print("  [6] Set / Update Secure Passphrase")
        print("  [7] Open Vault in Default Browser")
        print("  [8] Cryptographic Acceleration Diagnostics")
        print("  [9] Create Archival Vault Backup (.zip)")
        print(" [10] Configure Vault Identity (Title & Brand)")
        print(" [11] Pre-Package Portable Toolchain (Download Multi-Platform Archives)")
        print("  [0] Exit")
        print("==============================================================")

        try:
            choice = input("Select an option [0-11]: ").strip()
        except (KeyboardInterrupt, EOFError):
            print("\n")
            break

        if choice in ("1", "2"):
            clean = choice == "2"
            chosen_pipeline = "html"

            print("\nAvailable publishing pipelines:")
            for p_name, p_inst in pipelines.items():
                print(f"  • {p_name}: {p_inst.description}")

            if len(pipelines) > 1:
                try:
                    pipe_input = (
                        input(
                            "\nEnter pipeline to build [default: html, 'all' for all]: "
                        )
                        .strip()
                        .lower()
                    )
                    if pipe_input:
                        chosen_pipeline = pipe_input
                except (KeyboardInterrupt, EOFError):
                    print()
                    continue

            ok, session_password = ensure_build_prerequisites(session_password)
            if ok:
                execute_build(
                    clean=clean,
                    passphrase=session_password,
                    log_file=log_file,
                    pipeline_name=chosen_pipeline,
                )
        elif choice == "3":
            logger.info("Executing comprehensive vault audit...")
            try:
                run_audit(CONTENT_DIR, NORM_DB_PATH)
            except KeyboardInterrupt:
                logger.warning("\nAudit interrupted by user.")
        elif choice == "4":
            logger.info("Initiating filename normalization...")
            try:
                run_normalization_pipeline(CONTENT_DIR, NORM_DB_PATH, auto_apply=False)
            except KeyboardInterrupt:
                logger.warning("\nNormalization interrupted by user.")
        elif choice == "5":
            try:
                scaffold_new_document(CONTENT_DIR)
            except KeyboardInterrupt:
                logger.warning("\nNote scaffolding cancelled.")
        elif choice == "6":
            try:
                pw = getpass.getpass(
                    "Enter passphrase for /secure/ notes (leave empty to clear): "
                )
                session_password = pw.strip() or None
                if session_password:
                    logger.info("Passphrase stored in active session memory.")
                else:
                    logger.info("Passphrase cleared.")
            except (KeyboardInterrupt, EOFError):
                print()
                logger.warning("Passphrase input aborted by user.")
        elif choice == "7":
            if not vault_ready:
                logger.warning("Vault is not compiled.")
                try:
                    ans = input("Compile vault now? [Y/n]: ").strip().lower()
                except (KeyboardInterrupt, EOFError):
                    ans = "n"

                if ans in ("", "y", "yes"):
                    ok, session_password = ensure_build_prerequisites(session_password)
                    if (
                        ok
                        and execute_build(
                            clean=False,
                            passphrase=session_password,
                            log_file=log_file,
                            pipeline_name="html",
                        )
                        == 0
                    ):
                        logger.info("Opening browser target: %s", vault_url)
                        webbrowser.open(vault_url)
            else:
                logger.info("Opening browser target: %s", vault_url)
                webbrowser.open(vault_url)
        elif choice == "8":
            print_crypto_diagnostics()
        elif choice == "9":
            logger.info("Initiating archival backup workflow...")
            try:
                run_interactive_backup(
                    content_dir=CONTENT_DIR,
                    default_backup_dir=ROOT_DIR / "backups",
                )
            except KeyboardInterrupt:
                logger.warning("\nBackup workflow interrupted by user.")
        elif choice == "10":
            configure_identity_interactive()
        elif choice == "11":
            print("\n================ OFFLINE TOOLCHAIN DOWNLOAD ================")
            print(
                "  Stages offline Python and Pandoc binaries in system/tools/archives/"
            )
            print(
                "  to enable carrying Kykloi across different systems on external storage."
            )
            print("============================================================")
            print(
                "  [1] Download complete multi-platform toolchain (All OS targets, ~330 MB)"
            )
            print("  [2] Download host toolchain only (Current OS target, ~50 MB)")
            print("  [0] Cancel")
            try:
                sub_choice = input("Select an option [0-2]: ").strip()
            except (KeyboardInterrupt, EOFError):
                print()
                continue
            if sub_choice == "1":
                from kykloi.tools import fetch_binaries

                code = fetch_binaries(all_platforms=True)
                if code == 0:
                    logger.info("Complete multi-platform toolchain verified and ready.")
                else:
                    logger.warning("One or more toolchain archives failed to download.")
            elif sub_choice == "2":
                from kykloi.tools import fetch_binaries

                code = fetch_binaries(all_platforms=False)
                if code == 0:
                    logger.info("Host toolchain verified and ready.")
                else:
                    logger.warning("Host toolchain archive failed to download.")
        elif choice == "0":
            break
        else:
            logger.warning("Unrecognized menu option: %s", choice)


__all__ = [
    "configure_identity_interactive",
    "ensure_build_prerequisites",
    "execute_build",
    "get_ledger_status_tag",
    "interactive_menu",
    "print_crypto_diagnostics",
    "vault_has_secure_content",
]
