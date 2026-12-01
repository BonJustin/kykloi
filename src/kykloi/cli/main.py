"""
kykloi.cli.main - Unified Command Router & Multi-Pipeline Control Plane.
Part of Project Kykloi.
Handles CLI parsing, subcommand dispatch (build, serve, audit, normalize, test, backup, purge, info, config, new),
pipeline discovery, toolchain staging, and interactive TUI orchestration.
"""

import argparse
import os
import sys
from pathlib import Path
from typing import Optional

from kykloi.backup import (
    create_vault_backup,
    prune_previous_backups,
    run_interactive_backup,
)
from kykloi.cli.server import (
    run_server_foreground,
    start_background_server,
)
from kykloi.cli.tui import (
    ensure_build_prerequisites,
    execute_build,
    interactive_menu,
    print_crypto_diagnostics,
)
from kykloi.core.config import (
    load_vault_config,
    save_vault_config,
)
from kykloi.logger import get_logger, setup_logging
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
    TOOLS_DIR,
)
from kykloi.paths import (
    PROJECT_ROOT as ROOT_DIR,
)
from kykloi.pipelines import list_pipelines
from kykloi.storage.db import VaultDB


def ensure_host_pandoc_staged() -> bool:
    """
    Ensures the Pandoc archive for the host system is present in
    system/tools/archives/. If missing, downloads it automatically.
    Gracefully warns if offline or unreachable without halting execution.
    """
    logger = get_logger("launcher")
    try:
        from kykloi.tools import ensure_host_pandoc

        ok, _ = ensure_host_pandoc(
            manifest_path=TOOLS_DIR / "tools-manifest.json",
            archives_dir=TOOLS_DIR / "archives",
            quiet=False,
        )
        if not ok:
            logger.warning(
                "Pandoc archive for host system is not staged and could not be fetched (offline?)."
            )
        return ok
    except Exception as exc:
        logger.warning("Pandoc pre-staging check encountered an error: %s", exc)
        return False


def print_pipeline_list() -> None:
    """Displays all discovered and registered publishing pipelines."""
    pipelines = list_pipelines()
    print("\nAvailable publishing pipelines:")
    if not pipelines:
        print("  (none registered)")
        return
    for name, pipe in sorted(pipelines.items()):
        print(f"  • {name}: {pipe.description}")
    print()


def normalize_cli_args(argv: list[str]) -> list[str]:
    """
    Normalizes legacy CLI arguments and action flags into canonical subcommands.
    Allows backward-compatible invocations (e.g. kykloi --build, kykloi --audit).
    """
    if not argv:
        return argv

    flag_to_subcommand = {
        "--build": "build",
        "--audit": "audit",
        "--normalize": "normalize",
        "--auto-normalize": "normalize",
        "--test": "test",
        "--clean-test": "test",
        "--unit-test": "test",
        "--test-all": "test",
        "--backup": "backup",
        "--purge-cache": "purge",
        "--crypto-info": "info",
        "--new": "new",
        "--config": "config",
        "--set-title": "config",
        "--set-brand": "config",
        "--set-title-prefix": "config",
    }

    first_arg = argv[0]
    if first_arg in flag_to_subcommand and len(argv) > 0:
        cmd = flag_to_subcommand[first_arg]
        remaining = [a for a in argv[1:] if a != first_arg]
        if first_arg == "--auto-normalize":
            remaining.append("--auto")
        elif first_arg == "--unit-test":
            remaining.extend(["--unit"])
        elif first_arg == "--clean-test":
            remaining.extend(["--field", "--clean"])
        elif first_arg == "--test-all":
            remaining.extend(["--all"])
        elif first_arg == "--test":
            remaining.extend(["--field"])
        elif first_arg == "--set-title":
            remaining = ["--title", *remaining]
        elif first_arg == "--set-brand":
            remaining = ["--brand", *remaining]
        elif first_arg == "--set-title-prefix":
            remaining = ["--prefix", *remaining]
        return [cmd, *remaining]
    return argv


def create_parser() -> argparse.ArgumentParser:
    """Constructs the unified CLI argument parser with subcommands and flags."""
    p = argparse.ArgumentParser(
        prog="kykloi",
        description="Project Kykloi - Deterministic Archival Knowledge Management & Publishing Engine.",
    )

    # Multi-pipeline & discovery arguments
    p.add_argument(
        "--pipeline",
        type=str,
        default="html",
        help="Target publishing pipeline slug or 'all' (default: html).",
    )
    p.add_argument(
        "--list-pipelines",
        action="store_true",
        help="List all registered publishing pipelines and exit.",
    )

    # Core operation & server configuration flags
    p.add_argument(
        "--host",
        type=str,
        default="127.0.0.1",
        help="Bind interface for HTTP preview server (default: 127.0.0.1).",
    )
    p.add_argument(
        "--port",
        type=int,
        default=8000,
        help="Base HTTP port for preview server (default: 8000).",
    )
    p.add_argument(
        "--password",
        type=str,
        default=os.environ.get("KYKLOI_ENCRYPT_KEY"),
        help="Passphrase for /secure/ encrypted notes.",
    )
    p.add_argument(
        "--log-file",
        type=str,
        default=None,
        help="Path to persistent log file on disk.",
    )
    p.add_argument(
        "--verbose",
        action="store_true",
        help="Enable granular debug telemetry in console output.",
    )
    p.add_argument(
        "--fetch-all",
        action="store_true",
        help="Download complete multi-platform offline toolchain archives and exit.",
    )
    p.add_argument(
        "--fetch-host",
        action="store_true",
        help="Download offline toolchain archives for host architecture and exit.",
    )
    p.add_argument(
        "--fetch-force",
        action="store_true",
        help="Re-download toolchain archives even if checksums match.",
    )
    p.add_argument(
        "--src",
        type=Path,
        default=None,
        help="Override source content vault directory.",
    )
    p.add_argument(
        "--dst",
        type=Path,
        default=None,
        help="Override distribution output directory.",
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

    # Subcommands
    subparsers = p.add_subparsers(dest="command", help="Available subcommands")

    # 1. build subcommand
    p_build = subparsers.add_parser(
        "build", help="Compile publishing pipelines (e.g. html, all)."
    )
    p_build.add_argument(
        "--pipeline",
        type=str,
        default="html",
        help="Target publishing pipeline slug or 'all' (default: html).",
    )
    p_build.add_argument(
        "--clean",
        action="store_true",
        help="Perform clean rebuild of target output tree.",
    )
    p_build.add_argument(
        "--dry-run",
        action="store_true",
        help="Simulate compilation without writing files or updating ledger.",
    )
    p_build.add_argument(
        "--password",
        type=str,
        default=os.environ.get("KYKLOI_ENCRYPT_KEY"),
        help="Passphrase for /secure/ encrypted notes.",
    )
    p_build.add_argument(
        "--src",
        type=Path,
        default=None,
        help="Override source content directory.",
    )
    p_build.add_argument(
        "--dst",
        type=Path,
        default=None,
        help="Override output destination directory.",
    )
    p_build.add_argument(
        "--db-path",
        type=Path,
        default=None,
        help="Override SQLite ledger path.",
    )
    p_build.add_argument(
        "--config-path",
        type=Path,
        default=None,
        help="Override JSON configuration path.",
    )
    p_build.add_argument(
        "--workers",
        type=int,
        default=None,
        help="Parallel compilation worker processes.",
    )
    p_build.add_argument(
        "--log-file",
        type=str,
        default=None,
        help="Path to persistent log file.",
    )
    p_build.add_argument(
        "--verbose",
        action="store_true",
        help="Enable granular debug telemetry.",
    )

    # 2. serve subcommand
    p_serve = subparsers.add_parser(
        "serve", help="Run local HTTP preview server daemon in foreground."
    )
    p_serve.add_argument(
        "--host",
        type=str,
        default="127.0.0.1",
        help="Bind interface (default: 127.0.0.1).",
    )
    p_serve.add_argument(
        "--port",
        type=int,
        default=8000,
        help="Port to bind (default: 8000).",
    )
    p_serve.add_argument(
        "--dist",
        "--dst",
        dest="dist",
        type=Path,
        default=None,
        help="Distribution output directory to serve (default: dist/).",
    )
    p_serve.add_argument(
        "--log-file",
        type=str,
        default=None,
        help="Path to persistent log file.",
    )
    p_serve.add_argument(
        "--verbose",
        action="store_true",
        help="Enable granular debug telemetry.",
    )

    # 3. audit subcommand
    p_audit = subparsers.add_parser(
        "audit",
        help="Audit vault health, broken references, and un-normalized filenames.",
    )
    p_audit.add_argument(
        "--src",
        type=Path,
        default=None,
        help="Source content vault directory.",
    )
    p_audit.add_argument(
        "--db-path",
        type=Path,
        default=None,
        help="SQLite ledger path.",
    )

    # 4. normalize subcommand
    p_norm = subparsers.add_parser(
        "normalize", help="Normalize vault filenames according to ISO/EDTF rules."
    )
    p_norm.add_argument(
        "--auto",
        "--auto-apply",
        action="store_true",
        dest="auto",
        help="Automatically apply filename renames without interactive prompt.",
    )
    p_norm.add_argument(
        "--src",
        type=Path,
        default=None,
        help="Source content vault directory.",
    )
    p_norm.add_argument(
        "--db-path",
        type=Path,
        default=None,
        help="SQLite ledger path.",
    )

    # 5. test subcommand
    p_test = subparsers.add_parser(
        "test", help="Execute unit, integration, or field test suites."
    )
    p_test.add_argument(
        "target",
        nargs="?",
        default=None,
        choices=["unit", "integration", "all", "field"],
        help="Test scope: 'unit' (default), 'integration', 'all', or 'field'.",
    )
    p_test.add_argument(
        "--unit",
        action="store_true",
        help="Run modular in-memory unit tests.",
    )
    p_test.add_argument(
        "--integration",
        action="store_true",
        help="Run subsystem integration tests.",
    )
    p_test.add_argument(
        "--field",
        action="store_true",
        help="Run operational field test diagnostics suite.",
    )
    p_test.add_argument(
        "--all",
        action="store_true",
        help="Run all modular test suites (unit + integration).",
    )
    p_test.add_argument(
        "--clean",
        action="store_true",
        help="Clean temporary test sandboxes when running field tests.",
    )
    p_test.add_argument(
        "-k",
        "--pattern",
        type=str,
        default="test*.py",
        help="Test file pattern to match (default: 'test*.py').",
    )
    p_test.add_argument(
        "-q",
        "--quiet",
        action="store_true",
        help="Minimal test output.",
    )
    p_test.add_argument(
        "-v",
        "--verbose",
        action="store_true",
        default=False,
        help="Verbose test output.",
    )

    # 6. backup subcommand
    p_backup = subparsers.add_parser(
        "backup", help="Create a timestamped zip archive backup of content/."
    )
    p_backup.add_argument(
        "--dest",
        "--backup-dest",
        dest="backup_dest",
        type=str,
        default=None,
        help="Destination directory for backup archive (default: backups/).",
    )
    p_backup.add_argument(
        "--name",
        "--backup-name",
        dest="backup_name",
        type=str,
        default=None,
        help="Optional explicit archive filename (default: timestamped).",
    )
    p_backup.add_argument(
        "--prune-old",
        action="store_true",
        help="Delete previous backups from destination after creating new archive.",
    )
    p_backup.add_argument(
        "--src",
        type=Path,
        default=None,
        help="Override source content vault directory.",
    )

    # 7. purge subcommand
    subparsers.add_parser(
        "purge", help="Clean ephemeral runtime caches and temporary binaries."
    )

    # 8. info subcommand
    subparsers.add_parser(
        "info",
        help="Display active cryptographic acceleration engine and environment diagnostics.",
    )

    # 9. config subcommand
    p_config = subparsers.add_parser(
        "config", help="Inspect or update vault identity configuration."
    )
    p_config.add_argument(
        "--title",
        "--set-title",
        dest="title",
        type=str,
        default=None,
        help="Update vault title in system/config.json.",
    )
    p_config.add_argument(
        "--brand",
        "--set-brand",
        dest="brand",
        type=str,
        default=None,
        help="Update vault brand / monogram in system/config.json.",
    )
    p_config.add_argument(
        "--prefix",
        "--title-prefix",
        "--set-title-prefix",
        dest="prefix",
        type=str,
        default=None,
        help="Update browser note title prefix in system/config.json.",
    )
    p_config.add_argument(
        "--config-path",
        type=Path,
        default=None,
        help="Override JSON configuration path.",
    )

    # 10. new subcommand
    p_new = subparsers.add_parser(
        "new", help="Scaffold a new archival note with valid frontmatter and timestamp."
    )
    p_new.add_argument(
        "--src",
        type=Path,
        default=None,
        help="Source content vault directory.",
    )

    return p


def main(argv: Optional[list[str]] = None) -> None:
    """Main CLI entry point."""
    raw_args = list(sys.argv[1:] if argv is None else argv)
    normalized_args = normalize_cli_args(raw_args)

    parser = create_parser()
    args = parser.parse_args(normalized_args)

    # Global listing & toolchain download flags
    if getattr(args, "list_pipelines", False):
        print_pipeline_list()
        sys.exit(0)

    if getattr(args, "fetch_all", False) or getattr(args, "fetch_host", False):
        from kykloi.tools import fetch_binaries

        target_all = bool(args.fetch_all)
        scope = "complete multi-platform" if target_all else "host"
        print(f"[Kykloi] Downloading {scope} offline toolchain archives...")
        code = fetch_binaries(all_platforms=target_all, force=args.fetch_force)
        sys.exit(code)

    match args.command:
        case "build":
            log_file_path = (
                Path(args.log_file).resolve()
                if getattr(args, "log_file", None)
                else None
            )
            setup_logging(
                subsystem="launcher",
                verbose=getattr(args, "verbose", False),
                log_file=log_file_path,
                enable_console=True,
            )

            ensure_host_pandoc_staged()

            src_dir = args.src.resolve() if getattr(args, "src", None) else CONTENT_DIR
            db_file = (
                args.db_path.resolve()
                if getattr(args, "db_path", None)
                else NORM_DB_PATH
            )
            effective_pipe = getattr(args, "pipeline", "html") or "html"
            dry_run = getattr(args, "dry_run", False)

            if not dry_run:
                ok, effective_pw = ensure_build_prerequisites(
                    getattr(args, "password", None),
                    content_dir=src_dir,
                    db_path=db_file,
                )
                if not ok:
                    sys.exit(1)
            else:
                effective_pw = getattr(args, "password", None)

            code = execute_build(
                clean=getattr(args, "clean", False),
                passphrase=effective_pw,
                log_file=args.log_file,
                pipeline_name=effective_pipe,
                dry_run=dry_run,
                src=args.src,
                dst=getattr(args, "dst", None),
                db_path=getattr(args, "db_path", None),
                config_path=getattr(args, "config_path", None),
                workers=getattr(args, "workers", None),
                verbose=getattr(args, "verbose", False),
            )
            sys.exit(code)

        case "serve":
            log_file_path = (
                Path(args.log_file).resolve()
                if getattr(args, "log_file", None)
                else None
            )
            setup_logging(
                subsystem="server",
                verbose=getattr(args, "verbose", False),
                log_file=log_file_path,
                enable_console=True,
            )
            dist_dir = getattr(args, "dist", None) or getattr(args, "dst", None)
            dist_path = dist_dir.resolve() if dist_dir else DIST_DIR
            run_server_foreground(args.host, args.port, dist_dir=dist_path)
            sys.exit(0)

        case "audit":
            src_dir = args.src.resolve() if getattr(args, "src", None) else CONTENT_DIR
            db_file = (
                args.db_path.resolve()
                if getattr(args, "db_path", None)
                else NORM_DB_PATH
            )
            code, _, _ = run_audit(src_dir, db_file)
            sys.exit(code)

        case "normalize":
            src_dir = args.src.resolve() if getattr(args, "src", None) else CONTENT_DIR
            db_file = (
                args.db_path.resolve()
                if getattr(args, "db_path", None)
                else NORM_DB_PATH
            )
            auto_apply = getattr(args, "auto", False)
            code = run_normalization_pipeline(
                src_dir,
                db_file,
                auto_apply=auto_apply,
            )
            sys.exit(code)

        case "test":
            target = getattr(args, "target", None)
            if getattr(args, "field", False) or target == "field":
                from kykloi.test_runner import execute_field_test_suite

                code = execute_field_test_suite(
                    auto_cleanup=getattr(args, "clean", False)
                )
                sys.exit(code)

            if getattr(args, "integration", False) or target == "integration":
                scope = "integration"
            elif getattr(args, "all", False) or target == "all":
                scope = "all"
            else:
                scope = "unit"

            from kykloi.test_runner import run_modular_test_suite

            verbosity = 1 if getattr(args, "quiet", False) else 2
            code = run_modular_test_suite(
                scope=scope,
                pattern=getattr(args, "pattern", "test*.py"),
                verbosity=verbosity,
            )
            sys.exit(code)

        case "backup":
            backup_dest = getattr(args, "backup_dest", None)
            backup_name = getattr(args, "backup_name", None)
            prune_old = getattr(args, "prune_old", False)
            src_dir = args.src.resolve() if getattr(args, "src", None) else CONTENT_DIR

            if backup_dest:
                dest = Path(os.path.expanduser(backup_dest)).resolve()
                print(f"Creating automated backup in {dest}...")
                try:
                    zip_p, sha_p, count, _ = create_vault_backup(
                        content_dir=src_dir,
                        output_dir=dest,
                        archive_name=backup_name,
                    )
                    print(f"[+] Archive created: {zip_p} ({count} files)")
                    print(f"[+] SHA-256 sidecar: {sha_p}")
                    if prune_old:
                        pruned = prune_previous_backups(
                            dest, exclude_paths={zip_p, sha_p}
                        )
                        print(f"[+] Pruned {len(pruned)} previous backup artifact(s).")
                    sys.exit(0)
                except Exception as err:
                    print(f"[-] Automated backup failed: {err}", file=sys.stderr)
                    sys.exit(1)
            else:
                ok = run_interactive_backup(
                    content_dir=src_dir,
                    default_backup_dir=ROOT_DIR / "backups",
                )
                sys.exit(0 if ok else 1)

        case "purge":
            from kykloi.paths import purge_ephemeral_runtimes

            purged = purge_ephemeral_runtimes()
            for p in purged:
                print(f"Purged: {p}")
            print("Ephemeral caches and vault state cleared.")
            sys.exit(0)

        case "info":
            print_crypto_diagnostics()
            sys.exit(0)

        case "config":
            cfg_path = getattr(args, "config_path", None)
            cfg = load_vault_config(cfg_path) if cfg_path else load_vault_config()

            title = getattr(args, "title", None)
            brand = getattr(args, "brand", None)
            prefix = getattr(args, "prefix", None)

            if title is not None or brand is not None or prefix is not None:
                new_title = (
                    title if title is not None else cfg.get("vault_title", "Κύκλοι")
                )
                new_brand = (
                    brand if brand is not None else cfg.get("brand_text", "JmB²")
                )
                new_prefix = (
                    prefix if prefix is not None else cfg.get("title_prefix", "")
                )
                if cfg_path:
                    save_vault_config(
                        new_title, new_brand, new_prefix, config_path=cfg_path
                    )
                else:
                    save_vault_config(new_title, new_brand, new_prefix)
                print(
                    f"[+] Updated identity configuration: title='{new_title}', brand='{new_brand}', prefix='{new_prefix}'"
                )
            else:
                print("Vault Configuration:")
                print(f"  Title:        {cfg.get('vault_title', 'Κύκλοι')}")
                print(f"  Brand:        {cfg.get('brand_text', 'JmB²')}")
                print(f"  Title Prefix: {cfg.get('title_prefix', '')}")
            sys.exit(0)

        case "new":
            target_src = (
                args.src.resolve() if getattr(args, "src", None) else CONTENT_DIR
            )
            scaffold_new_document(target_src)
            sys.exit(0)

        case None:
            if not sys.stdin.isatty():
                parser.print_help()
                sys.exit(0)

            # Default Interactive Control Plane (TTY only)
            log_file_path = (
                Path(args.log_file).resolve()
                if getattr(args, "log_file", None)
                else None
            )
            logger = setup_logging(
                subsystem="launcher",
                verbose=getattr(args, "verbose", False),
                log_file=log_file_path,
                enable_console=True,
            )

            # Ensure host Pandoc archive is staged by default
            ensure_host_pandoc_staged()

            # Recover any uncommitted mutation journal from a previously interrupted session
            norm_db = (
                args.db_path.resolve()
                if getattr(args, "db_path", None)
                else NORM_DB_PATH
            )
            src_content = (
                args.src.resolve() if getattr(args, "src", None) else CONTENT_DIR
            )

            if norm_db.exists():
                try:
                    with VaultDB(norm_db) as db:
                        db.init_schema()
                        recover_uncommitted_journal(src_content, db)
                except Exception as exc:
                    logger.debug("Startup journal recovery check encountered: %s", exc)

            try:
                dist_dir = (
                    args.dst.resolve() if getattr(args, "dst", None) else DIST_DIR
                )
                server, port, vault_url = start_background_server(
                    args.host, args.port, dist_dir=dist_dir
                )
                logger.info(
                    "Vault daemon online at %s (bound to port %d)", vault_url, port
                )
            except Exception as err:
                logger.critical("Local static server failed to bind: %s", err)
                sys.exit(1)

            try:
                interactive_menu(vault_url, args.password, log_file=args.log_file)
            finally:
                logger.info("Shutting down vault server daemon...")
                server.shutdown()
                server.server_close()
                logger.info("Daemon cleanly terminated.")


__all__ = [
    "create_parser",
    "ensure_host_pandoc_staged",
    "main",
    "normalize_cli_args",
    "print_pipeline_list",
]


if __name__ == "__main__":
    main()
