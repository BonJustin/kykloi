"""
kykloi.storage - Persistent Ledger, Filesystem Scanning, and Incremental Cache Engine.
Part of Project Kykloi.
"""

from .db import (
    SCHEMA_SQL,
    SCHEMA_VERSION,
    BuildArtifactRecord,
    DocMetadataRecord,
    FileRecord,
    JournalRecord,
    LinkRecord,
    VaultDB,
)
from .scanner import (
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
    # Ledger
    "SCHEMA_VERSION",
    "SCHEMA_SQL",
    "FileRecord",
    "LinkRecord",
    "DocMetadataRecord",
    "BuildArtifactRecord",
    "JournalRecord",
    "VaultDB",
    # Scanner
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
