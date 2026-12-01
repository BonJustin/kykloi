"""
system/tools - Offline Appliance Toolchain and Verification Subsystem.
Part of Project Kykloi.
"""

from .fetch_tools import (
    ARCHIVES_DIR,
    MANIFEST_PATH,
    compute_sha256,
    detect_host_targets,
    download_file,
    ensure_host_pandoc,
    fetch_binaries,
)
from .pandoc import (
    MIN_PANDOC_VERSION,
    compute_file_hash,
    probe_pandoc_version,
    resolve_pandoc_binary,
)
from .verify_manifest import verify_manifest_checksums

__all__ = [
    "ARCHIVES_DIR",
    "MANIFEST_PATH",
    "MIN_PANDOC_VERSION",
    "compute_file_hash",
    "compute_sha256",
    "detect_host_targets",
    "download_file",
    "ensure_host_pandoc",
    "fetch_binaries",
    "probe_pandoc_version",
    "resolve_pandoc_binary",
    "verify_manifest_checksums",
]
