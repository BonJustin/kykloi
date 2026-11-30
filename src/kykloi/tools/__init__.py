"""
system/tools - Offline Appliance Toolchain and Verification Subsystem.
Part of Project Kykloi.
"""

import importlib.util
import sys
from pathlib import Path

from .pandoc import (
    MIN_PANDOC_VERSION,
    probe_pandoc_version,
    resolve_pandoc_binary,
)

_SCRIPT_PATH = Path(__file__).resolve().parent / "fetch-tools.py"
_SPEC = importlib.util.spec_from_file_location("kykloi.tools.fetch_tools", _SCRIPT_PATH)
if _SPEC is None or _SPEC.loader is None:
    raise ImportError(f"Cannot load module spec from {_SCRIPT_PATH}")
_MODULE = importlib.util.module_from_spec(_SPEC)
sys.modules["kykloi.tools.fetch_tools"] = _MODULE
sys.modules["system.tools.fetch_tools"] = _MODULE
_SPEC.loader.exec_module(_MODULE)

ARCHIVES_DIR = _MODULE.ARCHIVES_DIR
MANIFEST_PATH = _MODULE.MANIFEST_PATH
compute_sha256 = _MODULE.compute_sha256
detect_host_targets = _MODULE.detect_host_targets
download_file = _MODULE.download_file
ensure_host_pandoc = _MODULE.ensure_host_pandoc
fetch_binaries = _MODULE.fetch_binaries

__all__ = [
    "ARCHIVES_DIR",
    "MANIFEST_PATH",
    "MIN_PANDOC_VERSION",
    "compute_sha256",
    "detect_host_targets",
    "download_file",
    "ensure_host_pandoc",
    "fetch_binaries",
    "probe_pandoc_version",
    "resolve_pandoc_binary",
]
