"""
kykloi/paths.py - Centralized path resolution for Project Kykloi.
Provides deterministic resolution of workspace root and subsystem paths.
"""

from __future__ import annotations

import os
import shutil
import sys
from pathlib import Path


def find_project_root(anchor: Path | None = None) -> Path:
    """
    Locates the workspace root directory.
    Priority:
      1. KYKLOI_WORKSPACE environment variable
      2. Upward traversal from anchor (or cwd) searching for pyproject.toml
      3. Fallback to package parent directory (ancestor of src/kykloi)
    """
    if "KYKLOI_WORKSPACE" in os.environ:
        p = Path(os.environ["KYKLOI_WORKSPACE"]).resolve()
        if p.is_dir():
            return p

    start = (anchor or Path.cwd()).resolve()
    for candidate in [start, *start.parents]:
        if (candidate / "pyproject.toml").is_file() or (candidate / "content").is_dir():
            return candidate

    # Fallback: src/kykloi -> src -> project root
    return Path(__file__).resolve().parent.parent.parent


PACKAGE_DIR = Path(__file__).resolve().parent
PROJECT_ROOT = find_project_root(PACKAGE_DIR)
CONTENT_DIR = PROJECT_ROOT / "content"
DIST_DIR = PROJECT_ROOT / "dist"
LOGS_DIR = PROJECT_ROOT / "logs"
BACKUPS_DIR = PROJECT_ROOT / "backups"
NORM_DB_PATH = PACKAGE_DIR / "normalize" / "vault-index.db"
CONFIG_PATH = PACKAGE_DIR / "config.json"
ABOUT_MD_PATH = PACKAGE_DIR / "about.md"
BUILD_DIR = PACKAGE_DIR / "build"
TOOLS_DIR = PACKAGE_DIR / "tools"


def purge_ephemeral_runtimes() -> list[str]:
    """Purges extracted runtime caches in temporary directories."""
    cleaned: list[str] = []
    candidates: list[Path] = []

    if sys.platform == "win32":
        temp_dir = Path(
            os.environ.get("TEMP", os.environ.get("LOCALAPPDATA", "C:\\Temp"))
        )
        candidates.extend(temp_dir.glob("kykloi_runtime_*"))
        candidates.extend(temp_dir.glob("kykloi_pandoc_*"))
    else:
        for base in [
            Path(os.environ.get("XDG_CACHE_HOME", Path.home() / ".cache")) / "kykloi",
            Path("/var/tmp/kykloi"),
            Path("/tmp/kykloi"),
        ]:
            if base.exists():
                candidates.append(base)

    for item in candidates:
        try:
            if item.is_dir():
                shutil.rmtree(item)
                cleaned.append(str(item))
            elif item.is_file():
                item.unlink()
                cleaned.append(str(item))
        except OSError:
            pass

    return cleaned
