"""
kykloi.pipelines.html_ssg.compiler - Task definitions and worker processes for HTML SSG compilation.
Part of Project Kykloi.
"""

import os
import subprocess
from dataclasses import dataclass
from pathlib import Path
from typing import Optional

from kykloi.crypto import encrypt_binary_file, encrypt_payload


@dataclass(frozen=True)
class CompileTask:
    md_path: Path
    out_path: Path
    template_path: Path
    relative_root: str
    doc_title: str
    defaults_yaml: Path
    lua_filter: Path
    bibliography_path: Optional[Path]
    is_secure: bool
    passphrase: Optional[str]
    dry_run: bool
    pandoc_bin: str
    brand_text: str = "JmB²"
    title_prefix: str = ""
    has_citations: bool = False
    csl_path: Optional[Path] = None


@dataclass(frozen=True)
class EncryptBlobTask:
    src_path: Path
    dst_path: Path
    passphrase: str
    dry_run: bool


def compile_markdown_worker(task: CompileTask) -> tuple[Path, bool, Optional[str]]:
    """Compiles a single Markdown file to HTML via Pandoc with optional AES-256-GCM envelope."""
    if task.dry_run:
        return task.md_path, True, None

    css_files = ["assets/css/pico.css", "assets/css/style.css"]

    if not task.is_secure:
        cmd = [
            task.pandoc_bin,
            str(task.md_path),
            "--defaults",
            str(task.defaults_yaml),
            "--template",
            str(task.template_path),
            "--lua-filter",
            str(task.lua_filter),
            "-V",
            f"relative_root={task.relative_root}",
            "-V",
            f"pagetitle={task.doc_title}",
            "-V",
            f"brand_text={task.brand_text}",
            f"--math-method=katex:{task.relative_root}assets/katex/",
            "-o",
            str(task.out_path),
        ]
        if task.title_prefix:
            cmd.extend(["-V", f"title-prefix={task.title_prefix}"])
        if task.has_citations or task.bibliography_path:
            cmd.append("--citeproc")
            if task.bibliography_path:
                cmd.extend(
                    [
                        f"--bibliography={str(task.bibliography_path.resolve())}",
                    ]
                )
            if task.csl_path:
                cmd.extend([f"--csl={str(task.csl_path.resolve())}"])

        for css in css_files:
            cmd.extend(["--css", f"{task.relative_root}{css}"])

        task.out_path.parent.mkdir(parents=True, exist_ok=True)
        res = subprocess.run(cmd, capture_output=True, text=True)
        if res.returncode != 0:
            return task.md_path, False, res.stderr.strip()
        return task.md_path, True, None

    if not task.passphrase:
        return (
            task.md_path,
            False,
            "Cannot compile secure file: No passphrase provided.",
        )

    env = os.environ.copy()
    env["KYKLOI_SECURE_BUILD"] = "1"

    body_cmd = [
        task.pandoc_bin,
        str(task.md_path),
        "--defaults",
        str(task.defaults_yaml),
        "--lua-filter",
        str(task.lua_filter),
        f"--math-method=katex:{task.relative_root}assets/katex/",
    ]
    if task.has_citations or task.bibliography_path:
        body_cmd.append("--citeproc")
        if task.bibliography_path:
            body_cmd.extend([f"--bibliography={str(task.bibliography_path.resolve())}"])
        if task.csl_path:
            body_cmd.extend([f"--csl={str(task.csl_path.resolve())}"])

    body_res = subprocess.run(body_cmd, capture_output=True, text=True, env=env)
    if body_res.returncode != 0:
        return task.md_path, False, f"Body compilation error: {body_res.stderr.strip()}"

    try:
        ciphertext_b64 = encrypt_payload(body_res.stdout, task.passphrase)
    except Exception as e:
        return task.md_path, False, f"Encryption failed: {e}"

    envelope_cmd = [
        task.pandoc_bin,
        str(task.md_path),
        "--defaults",
        str(task.defaults_yaml),
        "--template",
        str(task.template_path),
        f"--math-method=katex:{task.relative_root}assets/katex/",
        "-V",
        f"relative_root={task.relative_root}",
        "-V",
        f"pagetitle={task.doc_title}",
        "-V",
        f"brand_text={task.brand_text}",
        "-V",
        "encrypted=true",
    ]
    if task.title_prefix:
        envelope_cmd.extend(["-V", f"title-prefix={task.title_prefix}"])
    for css in css_files:
        envelope_cmd.extend(["--css", f"{task.relative_root}{css}"])

    envelope_res = subprocess.run(envelope_cmd, capture_output=True, text=True)
    if envelope_res.returncode != 0:
        return (
            task.md_path,
            False,
            f"Envelope generation error: {envelope_res.stderr.strip()}",
        )

    try:
        final_html = envelope_res.stdout.replace(
            "__KYKLOI_ENCRYPTED_PAYLOAD__", ciphertext_b64
        )
        task.out_path.parent.mkdir(parents=True, exist_ok=True)
        tmp_out = task.out_path.with_suffix(task.out_path.suffix + ".tmp")
        with open(tmp_out, "w", encoding="utf-8") as f:
            f.write(final_html)
        tmp_out.replace(task.out_path)
    except OSError as e:
        return task.md_path, False, f"Disk write error: {e}"

    return task.md_path, True, None


def encrypt_blob_worker(task: EncryptBlobTask) -> tuple[Path, bool, Optional[str]]:
    """Encrypts an individual binary media asset."""
    if task.dry_run:
        return task.src_path, True, None

    try:
        encrypt_binary_file(task.src_path, task.dst_path, task.passphrase)
        return task.src_path, True, None
    except Exception as exc:
        return task.src_path, False, str(exc)


def prune_orphans(dst_dir: Path, expected_files: set[Path], dry_run: bool) -> int:
    """Removes stale artifacts in dist/ that no longer map to source files."""
    if not dst_dir.exists():
        return 0

    orphans_removed = 0
    for item in list(dst_dir.rglob("*")):
        if item.is_file() and item.resolve() not in expected_files:
            if not dry_run:
                item.unlink()
            orphans_removed += 1

    for dirpath in sorted(dst_dir.rglob("*"), key=lambda p: len(p.parts), reverse=True):
        if dirpath.is_dir() and not any(dirpath.iterdir()):
            if not dry_run:
                dirpath.rmdir()

    return orphans_removed


def resolve_canonical_file(
    filename_or_path: str,
    canonical_map: dict[str, Path],
    relative_parent: Path,
) -> Optional[Path]:
    """
    Resolves a file reference deterministically:
    1. Checks the database canonical map (case-insensitive filename match anywhere in vault).
    2. Falls back to relative disk path from current note's parent directory.
    """
    clean_name = Path(filename_or_path).name.lower()
    if clean_name in canonical_map:
        candidate = canonical_map[clean_name]
        if candidate.is_file():
            return candidate

    rel_candidate = (relative_parent / filename_or_path).resolve()
    if rel_candidate.is_file():
        return rel_candidate

    return None


def find_vault_bibliography(
    src_root: Path, canonical_map: Optional[dict[str, Path]] = None
) -> Optional[Path]:
    """Locates the central bibliography file across the vault."""
    candidates = ["references.bib", "library.bib", "bibliography.bib"]
    if canonical_map:
        for candidate in candidates:
            if candidate in canonical_map:
                p = canonical_map[candidate]
                if p.is_file():
                    return p
    for candidate in candidates:
        p = src_root / candidate
        if p.is_file():
            return p
    for candidate in candidates:
        for found in src_root.rglob(candidate):
            if found.is_file():
                return found
    return None


__all__ = [
    "CompileTask",
    "EncryptBlobTask",
    "compile_markdown_worker",
    "encrypt_blob_worker",
    "prune_orphans",
    "resolve_canonical_file",
    "find_vault_bibliography",
]
