"""
kykloi.cli - Control plane, interactive TUI, server daemon, and command router.
Part of Project Kykloi.
"""

from typing import TYPE_CHECKING, Any

from .server import (
    KykloiVaultHandler,
    ThreadedServer,
    run_server_foreground,
    start_background_server,
)
from .tui import interactive_menu

if TYPE_CHECKING:
    from .main import main


def main(*args: Any, **kwargs: Any) -> Any:
    """Delegates to kykloi.cli.main.main without eagerly importing it in __init__."""
    from .main import main as _main

    return _main(*args, **kwargs)


__all__ = [
    "KykloiVaultHandler",
    "ThreadedServer",
    "interactive_menu",
    "main",
    "run_server_foreground",
    "start_background_server",
]
