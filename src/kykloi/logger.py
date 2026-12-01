"""
kykloi.logger - Backwards-compatibility shim for kykloi.core.logger.
Part of Project Kykloi.
"""

from kykloi.core.logger import (
    DEFAULT_LOG_FILE,
    DEFAULT_MAX_BYTES,
    DEFAULT_PRUNE_RATIO,
    AnsiColorFormatter,
    HalfPruningFileHandler,
    PlainFileFormatter,
    get_logger,
    setup_logging,
    timed_step,
)

__all__ = [
    "DEFAULT_LOG_FILE",
    "DEFAULT_MAX_BYTES",
    "DEFAULT_PRUNE_RATIO",
    "AnsiColorFormatter",
    "HalfPruningFileHandler",
    "PlainFileFormatter",
    "get_logger",
    "setup_logging",
    "timed_step",
]
