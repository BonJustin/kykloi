"""
system/normalize/scanner.py - Backwards compatibility shim for kykloi.storage.scanner.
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
