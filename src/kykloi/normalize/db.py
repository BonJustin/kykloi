"""
system/normalize/db.py - Backwards compatibility shim for kykloi.storage.db.
"""

from kykloi.storage.db import (
    SCHEMA_SQL,
    SCHEMA_VERSION,
    BuildArtifactRecord,
    DocMetadataRecord,
    FileRecord,
    JournalRecord,
    LinkRecord,
    VaultDB,
)

__all__ = [
    "SCHEMA_VERSION",
    "SCHEMA_SQL",
    "FileRecord",
    "LinkRecord",
    "DocMetadataRecord",
    "BuildArtifactRecord",
    "JournalRecord",
    "VaultDB",
]
