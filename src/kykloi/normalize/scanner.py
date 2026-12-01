"""
kykloi.normalize.scanner - Deprecated compatibility shim.

@deprecated: Import from `kykloi.storage.scanner` directly. This module is retained
for backwards compatibility with external scripts and will be removed in a future version.
"""

from kykloi.storage.scanner import (
    JUNK_DIR_NAMES,
    JUNK_FILE_EXTENSIONS,
    MARKDOWN_EXTENSIONS,
    ScannedFile,
    VaultScanResult,
    compute_file_sha256,
    is_junk_path,
    is_secure_rel_path,
    scan_vault,
)

__all__ = [
    "JUNK_DIR_NAMES",
    "JUNK_FILE_EXTENSIONS",
    "MARKDOWN_EXTENSIONS",
    "ScannedFile",
    "VaultScanResult",
    "compute_file_sha256",
    "is_junk_path",
    "is_secure_rel_path",
    "scan_vault",
]
