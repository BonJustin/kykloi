"""
kykloi.tools.pandoc - Cross-platform Pandoc runtime discovery and binary orchestration.
Part of Project Kykloi.
"""

import hashlib
import json
import os
import platform
import re
import shutil
import subprocess
from pathlib import Path

from kykloi.logger import get_logger
from kykloi.paths import TOOLS_DIR

MIN_PANDOC_VERSION = (3, 0)


def compute_file_hash(path: Path) -> str:
    """Computes SHA-256 digest of a binary file on disk."""
    hasher = hashlib.sha256()
    try:
        with open(path, "rb") as f:
            while chunk := f.read(65536):
                hasher.update(chunk)
        return hasher.hexdigest()
    except OSError:
        return ""


def probe_pandoc_version(executable: str | Path) -> tuple[int, ...] | None:
    """
    Safely probes a Pandoc binary for its semantic version tuple.
    Returns (major, minor, ...) or None if invalid or unexecutable.
    """
    try:
        res = subprocess.run(
            [str(executable), "--version"],
            capture_output=True,
            text=True,
            timeout=3,
        )
        if res.returncode != 0:
            return None
        first_line = res.stdout.splitlines()[0] if res.stdout else ""
        match = re.search(
            r"pandoc(?:\.exe)?\s+(\d+(?:\.\d+)+)", first_line, re.IGNORECASE
        )
        if match:
            return tuple(int(x) for x in match.group(1).split("."))
    except Exception:
        return None
    return None


def resolve_pandoc_binary(root_dir: Path) -> str:
    """
    Locates an operational, verified Pandoc executable meeting MIN_PANDOC_VERSION.
    Prioritizes verified cached bundles or host binaries; falls back to offline archive extraction.
    """
    system = platform.system().lower()
    machine = platform.machine().lower()
    arch = (
        "x86_64"
        if machine in ("x86_64", "amd64")
        else ("arm64" if machine in ("arm64", "aarch64") else machine)
    )
    target = f"{'macos' if system == 'darwin' else system}-{arch}"
    pandoc_target = "windows-x86_64" if target == "windows-arm64" else target

    archives_dir = TOOLS_DIR / "archives"
    manifest_path = TOOLS_DIR / "tools-manifest.json"
    log = get_logger("pandoc")
    force_fallback = os.environ.get("KYKLOI_FORCE_FALLBACK") == "1"

    if system == "windows":
        base_runtime = Path(
            os.environ.get("TEMP", os.environ.get("LOCALAPPDATA", "C:\\Temp"))
        )
        runtime_dir = base_runtime / f"kykloi_pandoc_{pandoc_target}"
        pandoc_bin = runtime_dir / "pandoc.exe"
    else:

        def _probe_exec(target_dir: Path) -> bool:
            try:
                target_dir.mkdir(parents=True, exist_ok=True)
                probe = target_dir / f".probe_{os.getpid()}"
                probe.write_text("#!/bin/sh\nexit 0\n", encoding="utf-8")
                probe.chmod(0o700)
                res = subprocess.run([str(probe)], capture_output=True)
                probe.unlink(missing_ok=True)
                return res.returncode == 0
            except Exception:
                return False

        candidates = []
        if "KYKLOI_RUNTIME_DIR" in os.environ:
            candidates.append(Path(os.environ["KYKLOI_RUNTIME_DIR"]))

        xdg_cache = os.environ.get("XDG_CACHE_HOME")
        if xdg_cache:
            candidates.append(Path(xdg_cache) / "kykloi")
        elif Path.home().exists():
            candidates.append(Path.home() / ".cache" / "kykloi")

        candidates.append(Path("/var/tmp/kykloi"))
        candidates.append(Path("/tmp/kykloi"))

        valid_base = next((c for c in candidates if _probe_exec(c)), None)
        if valid_base is None:
            if not force_fallback:
                sys_pandoc = shutil.which("pandoc")
                if sys_pandoc:
                    ver = probe_pandoc_version(sys_pandoc)
                    if ver and ver >= MIN_PANDOC_VERSION:
                        return sys_pandoc
            raise PermissionError(
                "Execution boundary restriction: Cannot locate a writable, executable directory "
                "to extract bundled Pandoc (all probed cache and temp mounts enforce 'noexec'). "
                "Remediation: Install Pandoc natively via host package manager or define an "
                "executable target via export KYKLOI_RUNTIME_DIR='/path/to/exec_dir'."
            )

        runtime_dir = valid_base / f"runtime_{pandoc_target}"
        pandoc_bin = runtime_dir / "bin" / "pandoc"

    stamp_file = runtime_dir / ".verified_sha256"

    if (
        pandoc_bin.is_file()
        and stamp_file.is_file()
        and (system == "windows" or os.access(pandoc_bin, os.X_OK))
    ):
        return str(pandoc_bin.resolve())

    # Probe host system for native compliant Pandoc before uncompressing archives
    if not force_fallback:
        pandoc_candidates = [
            shutil.which("pandoc"),
            "/opt/homebrew/bin/pandoc",
            "/usr/local/bin/pandoc",
            "/opt/local/bin/pandoc",
            "/usr/pkg/bin/pandoc",
            str(
                Path(os.environ.get("ProgramFiles", "C:\\Program Files"))
                / "Pandoc"
                / "pandoc.exe"
            ),
            str(
                Path(os.environ.get("ProgramFiles(x86)", "C:\\Program Files (x86)"))
                / "Pandoc"
                / "pandoc.exe"
            ),
            str(Path(os.environ.get("LOCALAPPDATA", "")) / "Pandoc" / "pandoc.exe"),
            str(Path.home() / ".local" / "bin" / "pandoc"),
        ]

        for candidate in pandoc_candidates:
            if candidate and os.path.isfile(candidate):
                if system == "windows" or os.access(candidate, os.X_OK):
                    cand_ver = probe_pandoc_version(candidate)
                    min_ver_str = ".".join(str(x) for x in MIN_PANDOC_VERSION)
                    if cand_ver and cand_ver >= MIN_PANDOC_VERSION:
                        log.debug(
                            "Selected compliant host Pandoc %s at %s",
                            ".".join(str(x) for x in cand_ver),
                            candidate,
                        )
                        return str(Path(candidate).resolve())
                    elif cand_ver:
                        log.warning(
                            "Host Pandoc at %s is version %s (minimum required is %s); falling back to bundled archive.",
                            candidate,
                            ".".join(str(x) for x in cand_ver),
                            min_ver_str,
                        )
                    else:
                        log.debug(
                            "Host Pandoc candidate at %s failed version probe; ignoring.",
                            candidate,
                        )
    else:
        log.info("Host Pandoc probing bypassed [--force-fallback requested].")

    if not manifest_path.is_file():
        raise FileNotFoundError(f"Tools manifest missing at {manifest_path}")

    try:
        with open(manifest_path, "r", encoding="utf-8") as mf:
            tools_manifest = json.load(mf)
        target_info = tools_manifest["tools"]["pandoc"]["targets"][pandoc_target]
        archive_name = target_info["archive"]
        expected_hash = target_info["sha256"]
    except (KeyError, json.JSONDecodeError) as err:
        raise ValueError(
            f"Failed to read Pandoc manifest definition for {pandoc_target}: {err}"
        )

    archive_path = archives_dir / archive_name
    ext = "zip" if archive_name.endswith(".zip") else "tar.gz"

    if not archive_path.is_file():
        log.info(
            "Pandoc archive %s not found in archives; attempting retrieval...",
            archive_name,
        )
        try:
            from kykloi.tools import ensure_host_pandoc

            ok, fetched = ensure_host_pandoc(
                manifest_path=manifest_path,
                archives_dir=archives_dir,
                quiet=False,
            )
            if ok and fetched:
                archive_path = fetched
        except Exception as exc:
            log.warning("Automatic retrieval of Pandoc archive failed: %s", exc)

    if archive_path.is_file():
        log.info("Verifying integrity checksum for %s...", archive_path.name)
        actual_hash = compute_file_hash(archive_path)
        if actual_hash != expected_hash:
            raise ValueError(
                f"SHA-256 mismatch for {archive_path.name}:\n"
                f"  Expected: {expected_hash}\n"
                f"  Actual:   {actual_hash}"
            )

        log.info(
            "Extracting isolated Pandoc runtime: %s -> %s",
            archive_path.name,
            runtime_dir,
        )
        runtime_dir.mkdir(parents=True, exist_ok=True)

        if ext == "zip":
            import zipfile

            with zipfile.ZipFile(archive_path, "r") as zf:
                for member in zf.namelist():
                    filename = Path(member).name
                    if filename in ("pandoc", "pandoc.exe"):
                        target_file = (
                            (runtime_dir / "bin" / filename)
                            if system != "windows"
                            else (runtime_dir / filename)
                        )
                        target_file.parent.mkdir(parents=True, exist_ok=True)
                        with zf.open(member) as src, open(target_file, "wb") as dst:
                            shutil.copyfileobj(src, dst)
                        target_file.chmod(0o755)
                        if system == "darwin":
                            subprocess.run(
                                [
                                    "xattr",
                                    "-dr",
                                    "com.apple.quarantine",
                                    str(runtime_dir),
                                ],
                                capture_output=True,
                            )
                        stamp_file.write_text(actual_hash, encoding="utf-8")
                        return str(target_file.resolve())
        else:
            import tarfile

            with tarfile.open(archive_path, "r:gz") as tf:
                for member in tf.getmembers():
                    filename = Path(member.name).name
                    if filename == "pandoc":
                        target_file = runtime_dir / "bin" / "pandoc"
                        target_file.parent.mkdir(parents=True, exist_ok=True)
                        src = tf.extractfile(member)
                        if src:
                            with open(target_file, "wb") as dst:
                                shutil.copyfileobj(src, dst)
                            target_file.chmod(0o755)
                            if system == "darwin":
                                subprocess.run(
                                    [
                                        "xattr",
                                        "-dr",
                                        "com.apple.quarantine",
                                        str(runtime_dir),
                                    ],
                                    capture_output=True,
                                )
                            stamp_file.write_text(actual_hash, encoding="utf-8")
                            return str(target_file.resolve())

    if not force_fallback:
        sys_pandoc = shutil.which("pandoc")
        if sys_pandoc:
            ver = probe_pandoc_version(sys_pandoc)
            if ver and ver >= MIN_PANDOC_VERSION:
                return sys_pandoc

    raise FileNotFoundError(
        f"Pandoc executable not found on host and archive missing at {archive_path}.\n"
        f"Remediation: Install Pandoc via your system package manager or run: "
        f"python3 system/tools/fetch-tools.py --host-only"
    )


__all__ = [
    "MIN_PANDOC_VERSION",
    "compute_file_hash",
    "probe_pandoc_version",
    "resolve_pandoc_binary",
]
