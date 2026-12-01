"""Legacy backward-compatibility shim. Delegates to kykloi.cli.main."""

from kykloi.paths import CONFIG_PATH

from .build import main

__all__ = [
    "CONFIG_PATH",
    "main",
]
