"""
kykloi.normalize.db - Deprecated compatibility shim.

@deprecated: Import from `kykloi.storage.db` directly. This module is retained
for backwards compatibility with external scripts and will be removed in a future version.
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
