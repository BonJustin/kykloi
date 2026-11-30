"""
kykloi.pipelines.html_ssg - Self-contained HTML Static Site Generator publishing pipeline.
Part of Project Kykloi.
"""

from typing import TYPE_CHECKING

from .compiler import (
    CompileTask,
    EncryptBlobTask,
    compile_markdown_worker,
    encrypt_blob_worker,
    find_vault_bibliography,
    prune_orphans,
    resolve_canonical_file,
)
from .search import build_sqlite_search_index

if TYPE_CHECKING:
    from .pipeline import HtmlSSGPipeline, main


def __getattr__(name: str):
    if name in ("HtmlSSGPipeline", "main"):
        from .pipeline import HtmlSSGPipeline, main

        return HtmlSSGPipeline if name == "HtmlSSGPipeline" else main
    raise AttributeError(f"module {__name__!r} has no attribute {name!r}")


__all__ = [
    "HtmlSSGPipeline",
    "CompileTask",
    "EncryptBlobTask",
    "compile_markdown_worker",
    "encrypt_blob_worker",
    "prune_orphans",
    "resolve_canonical_file",
    "find_vault_bibliography",
    "build_sqlite_search_index",
    "main",
]
