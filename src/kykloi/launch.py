#!/usr/bin/env python3
"""
kykloi.launch - Compatibility Shim for Project Kykloi Launcher.
Part of Project Kykloi.
Delegates execution to kykloi.cli.main.
"""

from kykloi.cli.main import main
from kykloi.cli.server import (
    KykloiVaultHandler,
    ThreadedServer,
    start_background_server,
)
from kykloi.cli.tui import (
    configure_identity_interactive,
    ensure_build_prerequisites,
    execute_build,
    interactive_menu,
    print_crypto_diagnostics,
)

__all__ = [
    "KykloiVaultHandler",
    "ThreadedServer",
    "configure_identity_interactive",
    "ensure_build_prerequisites",
    "execute_build",
    "interactive_menu",
    "main",
    "print_crypto_diagnostics",
    "start_background_server",
]

if __name__ == "__main__":
    main()
