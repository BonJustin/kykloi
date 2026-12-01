"""
kykloi.cli.tui - Interactive ANSI Terminal Control Plane & Maintenance Menu.
Part of Project Kykloi.
Provides hierarchical interactive workflows for vault management, archival backups,
cryptographic configuration, toolchain staging, and static website generation.
"""

import getpass
import os
import sys
import webbrowser
from pathlib import Path
from typing import Optional

from kykloi.backup import run_interactive_backup
from kykloi.cli.server import set_compiling_state
from kykloi.core.config import (
    load_vault_config,
    save_vault_config,
)
from kykloi.core.logger import get_logger
from kykloi.crypto import ACTIVE_ENGINE_NAME, _resolve_active_crypto_engine
from kykloi.normalize.cli import (
    recover_uncommitted_journal,
    run_audit,
    run_normalization_pipeline,
    scaffold_new_document,
)
from kykloi.paths import (
    CONFIG_PATH,
    CONTENT_DIR,
    DIST_DIR,
    NORM_DB_PATH,
    TOOLS_DIR,
    purge_ephemeral_runtimes,
)
from kykloi.paths import (
    PROJECT_ROOT as ROOT_DIR,
)
from kykloi.pipelines import get_pipeline, list_pipelines
from kykloi.storage.db import VaultDB
from kykloi.storage.scanner import is_junk_path

# Terminal ANSI Color & Style Palette
RESET = "\033[0m"
BOLD = "\033[1m"
DIM = "\033[2m"

COLOR_MAIN = "\033[1;34m"  # Bold Blue for Main Menu banner & art
COLOR_SUB = "\033[38;5;208m"  # Vibrant Orange for all Submenu banners
COLOR_NUM = "\033[1;32m"  # Bold Green for option numbers [0]-[9]
COLOR_TEXT = "\033[1;37m"  # Crisp Bold White for option labels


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


def print_crypto_diagnostics() -> None:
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


def configure_identity_interactive() -> None:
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
    print("    Rebuild site to apply identity changes to HTML distribution.\n")


def display_vault_status_summary() -> None:
    """Prints a detailed scorecard of files, links, citations, and artifacts in vault-index.db."""
    if not NORM_DB_PATH.exists():
        print("\n[!] Vault database not found at:", NORM_DB_PATH)
        print("    Run an Audit or Build to scan and initialize the ledger.\n")
        return

    try:
        with VaultDB(NORM_DB_PATH) as db:
            db.init_schema()
            recover_uncommitted_journal(CONTENT_DIR, db)
            files = db.get_all_files()
            notes = [f for f in files.values() if not f.is_media]
            media = [f for f in files.values() if f.is_media]
            links = db.get_all_links()
            docs_meta = db.get_all_doc_metadata()
            artifacts = db.get_all_artifacts(pipeline="html")
            secure_notes = [f for f in notes if "secure" in Path(f.rel_path).parts]
            secure_media = [f for f in media if "secure" in Path(f.rel_path).parts]

        log_path = ROOT_DIR / "logs" / "broken-links.log"
        broken_status = (
            "Generated" if log_path.is_file() else "None (No audit recorded)"
        )

        print(
            f"\n{COLOR_SUB}====================== VAULT STATUS SUMMARY ======================{RESET}"
        )
        print(f"  {DIM}Content Root:{RESET}    {CONTENT_DIR}")
        print(f"  {DIM}SQLite Ledger:{RESET}   {NORM_DB_PATH}")
        print(f"  {COLOR_SUB}{'-' * 66}{RESET}")
        print(
            f"  {DIM}Archival Notes:{RESET}  {len(notes)} ({len(secure_notes)} encrypted in /secure/)"
        )
        print(
            f"  {DIM}Media Assets:{RESET}    {len(media)} ({len(secure_media)} encrypted in /secure/)"
        )
        print(f"  {DIM}Total Cataloged:{RESET} {len(files)} items")
        print(f"  {DIM}Indexed Links:{RESET}   {len(links)} cross-references")
        print(f"  {DIM}Frontmatter:{RESET}     {len(docs_meta)} documents parsed")
        print(f"  {DIM}HTML Artifacts:{RESET}  {len(artifacts)} cached in ledger")
        print(f"  {COLOR_SUB}{'-' * 66}{RESET}")
        print(f"  {DIM}Health Audit:{RESET}    {broken_status}")
        print(
            f"{COLOR_SUB}=================================================================={RESET}\n"
        )
    except Exception as exc:
        print(f"\n[!] Failed to inspect vault ledger: {exc}\n")


def print_menu_header(
    title: str,
    is_main: bool,
    vault_url: str,
    session_password: Optional[str],
    width: int = 74,
) -> None:
    """Renders consistent, colorized telemetry banner across main and submenus."""
    vault_ready = (DIST_DIR / "index.html").is_file()
    status_str = f"Vault: Ready ({vault_url})" if vault_ready else "Vault: Not Compiled"
    pw_status = "Set" if session_password else "Not Set"
    is_fallback = "Pure-Python" in ACTIVE_ENGINE_NAME
    crypto_tag = f"{ACTIVE_ENGINE_NAME} [SLOW]" if is_fallback else ACTIVE_ENGINE_NAME
    ledger_tag = get_ledger_status_tag()

    color = COLOR_MAIN if is_main else COLOR_SUB
    pad_total = max(0, width - len(title) - 2)
    pad_left = pad_total // 2
    pad_right = pad_total - pad_left
    banner_top = f"{'=' * pad_left} {title} {'=' * pad_right}"

    print(f"\n{color}{banner_top}{RESET}")
    print(f"  {DIM}Status:{RESET}     {status_str}")
    print(
        f"  {DIM}Passphrase:{RESET} [{pw_status}]  |  "
        f"{DIM}Ledger:{RESET} [{ledger_tag}]  |  "
        f"{DIM}Crypto:{RESET} [{crypto_tag}]"
    )
    print(f"{color}{'=' * width}{RESET}")


def print_option(key: str, label: str) -> None:
    """Renders single menu line with bold green index and bold white text."""
    print(f"  {COLOR_NUM}[{key}]{RESET} {COLOR_TEXT}{label}{RESET}")


def menu_vault_content(
    vault_url: str,
    session_password: Optional[str],
    log_file: Optional[str] = None,
) -> Optional[str]:
    """Submenu 1: Vault & Content Management."""
    logger = get_logger("menu")

    while True:
        print_menu_header(
            "KYKLOI > VAULT & CONTENT MANAGEMENT",
            is_main=False,
            vault_url=vault_url,
            session_password=session_password,
        )
        print_option("1", "New Markdown Document")
        print_option("2", "Audit Vault Health (Read-Only)")
        print_option("3", "Normalize Filenames & Heal Internal Links")
        print_option("4", "Vault Status Summary")
        print_option("0", "Back to Main Menu")
        print(f"{COLOR_SUB}{'=' * 74}{RESET}")

        try:
            choice = input(f"{COLOR_NUM}Select an option [0-4]: {RESET}").strip()
        except (KeyboardInterrupt, EOFError):
            print()
            break

        if choice == "1":
            try:
                scaffold_new_document(CONTENT_DIR)
            except KeyboardInterrupt:
                logger.warning("\nDocument scaffolding cancelled.")
        elif choice == "2":
            logger.info("Executing comprehensive vault health audit...")
            try:
                run_audit(CONTENT_DIR, NORM_DB_PATH)
            except KeyboardInterrupt:
                logger.warning("\nAudit interrupted by user.")
        elif choice == "3":
            logger.info("Initiating filename normalization & link healing...")
            try:
                run_normalization_pipeline(CONTENT_DIR, NORM_DB_PATH, auto_apply=False)
            except KeyboardInterrupt:
                logger.warning("\nNormalization interrupted by user.")
        elif choice == "4":
            display_vault_status_summary()
        elif choice == "0":
            break
        else:
            logger.warning("Unrecognized option: %s", choice)

    return session_password


def menu_backups(
    vault_url: str,
    session_password: Optional[str],
    log_file: Optional[str] = None,
) -> Optional[str]:
    """Submenu 2: Vault Backups & Storage."""
    logger = get_logger("menu")

    while True:
        print_menu_header(
            "KYKLOI > VAULT BACKUPS & STORAGE",
            is_main=False,
            vault_url=vault_url,
            session_password=session_password,
        )
        print_option("1", "Backup Vault to ZIP")
        print_option("2", "Purge Caches & Temp Files")
        print_option("0", "Back to Main Menu")
        print(f"{COLOR_SUB}{'=' * 74}{RESET}")

        try:
            choice = input(f"{COLOR_NUM}Select an option [0-2]: {RESET}").strip()
        except (KeyboardInterrupt, EOFError):
            print()
            break

        if choice == "1":
            logger.info("Initiating archival backup workflow...")
            try:
                run_interactive_backup(
                    content_dir=CONTENT_DIR,
                    default_backup_dir=ROOT_DIR / "backups",
                )
            except KeyboardInterrupt:
                logger.warning("\nBackup workflow interrupted by user.")
        elif choice == "2":
            logger.info("Purging ephemeral caches and temporary runtimes...")
            purged = purge_ephemeral_runtimes()
            if purged:
                for p in purged:
                    print(f"  [+] Purged: {p}")
                print("\nEphemeral caches and temporary files cleared.")
            else:
                print("\nNo ephemeral caches found to purge.")
        elif choice == "0":
            break
        else:
            logger.warning("Unrecognized option: %s", choice)

    return session_password


def menu_security(
    vault_url: str,
    session_password: Optional[str],
    log_file: Optional[str] = None,
) -> Optional[str]:
    """Submenu 3: Security & Cryptography."""
    logger = get_logger("menu")

    while True:
        print_menu_header(
            "KYKLOI > SECURITY & CRYPTOGRAPHY",
            is_main=False,
            vault_url=vault_url,
            session_password=session_password,
        )
        print_option("1", "Set / Update Secure Passphrase")
        print_option("2", "Clear Passphrase")
        print_option("3", "Cryptography Acceleration Status")
        print_option("0", "Back to Main Menu")
        print(f"{COLOR_SUB}{'=' * 74}{RESET}")

        try:
            choice = input(f"{COLOR_NUM}Select an option [0-3]: {RESET}").strip()
        except (KeyboardInterrupt, EOFError):
            print()
            break

        if choice == "1":
            try:
                pw = getpass.getpass(
                    "Enter passphrase for /secure/ notes (leave empty to cancel): "
                )
                pw_clean = pw.strip()
                if pw_clean:
                    session_password = pw_clean
                    os.environ["KYKLOI_ENCRYPT_KEY"] = pw_clean
                    logger.info("Passphrase stored in active session memory.")
                else:
                    logger.info("Passphrase update cancelled.")
            except (KeyboardInterrupt, EOFError):
                print()
                logger.warning("Passphrase input aborted by user.")
        elif choice == "2":
            session_password = None
            os.environ.pop("KYKLOI_ENCRYPT_KEY", None)
            logger.info("Passphrase cleared from active session memory.")
        elif choice == "3":
            print_crypto_diagnostics()
        elif choice == "0":
            break
        else:
            logger.warning("Unrecognized option: %s", choice)

    return session_password


def menu_toolchain(
    vault_url: str,
    session_password: Optional[str],
    log_file: Optional[str] = None,
) -> Optional[str]:
    """Submenu 4: Toolchain & Diagnostics."""
    logger = get_logger("menu")

    while True:
        print_menu_header(
            "KYKLOI > TOOLCHAIN & DIAGNOSTICS",
            is_main=False,
            vault_url=vault_url,
            session_password=session_password,
        )
        print_option("1", "Verify Toolchain Integrity")
        print_option("2", "Download Multi-Platform Toolchain")
        print_option("3", "Run Field Test Suite")
        print_option("4", "Run Modular Unit & Integration Tests")
        print_option("0", "Back to Main Menu")
        print(f"{COLOR_SUB}{'=' * 74}{RESET}")

        try:
            choice = input(f"{COLOR_NUM}Select an option [0-4]: {RESET}").strip()
        except (KeyboardInterrupt, EOFError):
            print()
            break

        if choice == "1":
            logger.info("Auditing offline toolchain checksum integrity...")
            try:
                from kykloi.tools.verify_manifest import verify_manifest_checksums

                manifest_file = TOOLS_DIR / "tools-manifest.json"
                archives_path = TOOLS_DIR / "archives"
                verify_manifest_checksums(manifest_file, archives_path, quiet=False)
            except Exception as exc:
                logger.error("Toolchain verification encountered an error: %s", exc)
        elif choice == "2":
            print("\n================ OFFLINE TOOLCHAIN DOWNLOAD ================")
            print(
                "  Stages offline Python and Pandoc binaries in src/kykloi/tools/archives/"
            )
            print(
                "  for all OS platforms (~330 MB) to enable carrying Kykloi as an offline appliance."
            )
            print("============================================================")
            try:
                ans = input("Proceed with complete download? [Y/n]: ").strip().lower()
            except (KeyboardInterrupt, EOFError):
                ans = "n"

            if ans in ("", "y", "yes"):
                from kykloi.tools import fetch_binaries

                code = fetch_binaries(all_platforms=True)
                if code == 0:
                    logger.info("Complete multi-platform toolchain verified and ready.")
                else:
                    logger.warning("One or more toolchain archives failed to download.")
        elif choice == "3":
            logger.info("Executing comprehensive operational field test diagnostics...")
            try:
                from kykloi.test_runner import execute_field_test_suite

                execute_field_test_suite(auto_cleanup=True)
            except KeyboardInterrupt:
                logger.warning("\nField tests interrupted by user.")
            except Exception as exc:
                logger.error("Field test execution failed: %s", exc)
        elif choice == "4":
            logger.info("Executing modular unit and integration test suites...")
            try:
                from kykloi.test_runner import run_modular_test_suite

                run_modular_test_suite(scope="all", verbosity=2)
            except KeyboardInterrupt:
                logger.warning("\nModular test execution interrupted by user.")
            except Exception as exc:
                logger.error("Modular test runner failed: %s", exc)
        elif choice == "0":
            break
        else:
            logger.warning("Unrecognized option: %s", choice)

    return session_password


def menu_website(
    vault_url: str,
    session_password: Optional[str],
    log_file: Optional[str] = None,
) -> Optional[str]:
    """Submenu 5: Static Website Generation."""
    logger = get_logger("menu")

    while True:
        print_menu_header(
            "KYKLOI > STATIC WEBSITE GENERATION",
            is_main=False,
            vault_url=vault_url,
            session_password=session_password,
        )
        print_option("1", "Set Identity (Banner & Titles)")
        print_option("2", "Build Site (Incremental)")
        print_option("3", "Purge & Rebuild Site (Complete)")
        print_option("4", "Dry Run Build Site")
        print_option("5", "Open in Default Browser")
        print_option("0", "Back to Main Menu")
        print(f"{COLOR_SUB}{'=' * 74}{RESET}")

        try:
            choice = input(f"{COLOR_NUM}Select an option [0-5]: {RESET}").strip()
        except (KeyboardInterrupt, EOFError):
            print()
            break

        if choice == "1":
            configure_identity_interactive()
        elif choice in ("2", "3"):
            clean = choice == "3"
            ok, session_password = ensure_build_prerequisites(session_password)
            if ok:
                execute_build(
                    clean=clean,
                    passphrase=session_password,
                    log_file=log_file,
                    pipeline_name="html",
                )
        elif choice == "4":
            logger.info("Executing dry-run site compilation...")
            execute_build(
                clean=False,
                passphrase=session_password,
                log_file=log_file,
                pipeline_name="html",
                dry_run=True,
            )
        elif choice == "5":
            vault_ready = (DIST_DIR / "index.html").is_file()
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
        elif choice == "0":
            break
        else:
            logger.warning("Unrecognized option: %s", choice)

    return session_password


def interactive_menu(
    vault_url: str,
    initial_password: Optional[str],
    log_file: Optional[str] = None,
) -> None:
    """Main interactive terminal control loop for Project Kykloi."""
    session_password = initial_password
    logger = get_logger("menu")

    while True:
        print_menu_header(
            "KYKLOI - MAIN",
            is_main=True,
            vault_url=vault_url,
            session_password=session_password,
        )
        print_option("1", "Vault & Content Management")
        print_option("2", "Vault Backups & Storage")
        print_option("3", "Security & Cryptography")
        print_option("4", "Toolchain & Diagnostics")
        print_option("5", "Static Website Generation")
        print_option("0", "Exit")
        print(f"{COLOR_MAIN}{'=' * 74}{RESET}")

        try:
            choice = input(f"{COLOR_NUM}Select an option [0-5]: {RESET}").strip()
        except (KeyboardInterrupt, EOFError):
            print("\n")
            break

        if choice == "1":
            session_password = menu_vault_content(vault_url, session_password, log_file)
        elif choice == "2":
            session_password = menu_backups(vault_url, session_password, log_file)
        elif choice == "3":
            session_password = menu_security(vault_url, session_password, log_file)
        elif choice == "4":
            session_password = menu_toolchain(vault_url, session_password, log_file)
        elif choice == "5":
            session_password = menu_website(vault_url, session_password, log_file)
        elif choice == "0":
            break
        else:
            logger.warning("Unrecognized option: %s", choice)
