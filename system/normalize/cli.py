"""
system/normalize/cli.py - Filename Normalizer, Ledger Sync, and Vault Diagnostics.
Strict Zero-Mutation Archival Standard: Never alters the text inside user Markdown files.
"""

import argparse
import datetime
import json
import os
import re
import sys
import time
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, Optional

SCRIPT_DIR = Path(__file__).resolve().parent
PROJECT_ROOT = SCRIPT_DIR.parent.parent
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))

from system.normalize.db import DocMetadataRecord, FileRecord, VaultDB

try:
    from system.logger import get_logger
except ImportError:
    from logger import get_logger
from system.normalize.engine import ActionType, DiffPlan, compute_diff
from system.normalize.graph import (
    BrokenLinkDiagnostic,
    LinkHealingPlan,
    LinkPatch,
    mask_code_and_delimiters,
    parse_markdown_links,
    plan_link_healing,
    to_link_records,
)
from system.normalize.scanner import (
    MARKDOWN_EXTENSIONS,
    ScannedFile,
    VaultScanResult,
    scan_vault,
)
from system.normalize.slugify import slugify_stem

CITATION_PATTERN = re.compile(
    r"(?:\[@[a-zA-Z0-9_:.#$%&-]+|(?<!\w)@[a-zA-Z0-9_:.#$%&-]+)"
)

BIB_ENTRY_PATTERN = re.compile(
    r"@(?:article|book|inproceedings|conference|techreport|manual|misc|phdthesis|mastersthesis|unpublished|booklet|incollection|inbook)\s*\{\s*([a-zA-Z0-9_:.#$%&-]+)\s*,",
    re.IGNORECASE,
)

CITEKEY_PATTERN = re.compile(r"(?:\[\s*[-]?@|(?<!\w)@)([a-zA-Z0-9_:.#$%&-]+)")


@dataclass(frozen=True)
class CitationDiagnostic:
    source_rel_path: str
    line_number: int
    citekey: str
    reason: str


def extract_bibtex_keys(bib_path: Path) -> set[str]:
    """Extracts BibTeX citation keys from a bibliography file."""
    try:
        content = bib_path.read_text(encoding="utf-8", errors="replace")
        return set(BIB_ENTRY_PATTERN.findall(content))
    except OSError:
        return set()


def extract_citation_keys_with_lines(content: str) -> list[tuple[str, int]]:
    """Extracts (citekey, line_number) from markdown content with code blocks masked."""
    masked = mask_code_and_delimiters(content)
    results: list[tuple[str, int]] = []
    for line_no, line in enumerate(masked.splitlines(), start=1):
        for m in CITEKEY_PATTERN.finditer(line):
            key = m.group(1).rstrip(".,;:!?)]")
            if key:
                results.append((key, line_no))
    return results


# Terminal ANSI Color Constants
RESET = "\033[0m"
BOLD = "\033[1m"
DIM = "\033[2m"
GREEN = "\033[32m"
YELLOW = "\033[33m"
RED = "\033[31m"
CYAN = "\033[36m"
MAGENTA = "\033[35m"


class ContentBoundaryError(RuntimeError):
    """Raised when an operation attempts to target files outside content_root."""


def assert_within_content_root(target_path: Path, content_root: Path):
    """Enforces boundary invariant: operations must stay strictly inside content_root."""
    try:
        target_path.resolve().relative_to(content_root.resolve())
    except ValueError:
        raise ContentBoundaryError(
            f"Security Violation: Target path '{target_path}' lies outside vault root '{content_root}'."
        )


@dataclass
class NormalizationPlan:
    """Discrete list of physical disk renames staged for user review."""

    disk_renames: list[tuple[Path, Path, str]] = field(
        default_factory=list
    )  # (src_abs, dst_abs, reason)

    @property
    def has_changes(self) -> bool:
        return bool(self.disk_renames)


def build_normalization_plan(
    content_root: Path, diff_plan: DiffPlan
) -> NormalizationPlan:
    """Collects physical disk renames needed to normalize invalid file stems or paths."""
    content_root = content_root.resolve()
    plan = NormalizationPlan()

    for action in diff_plan.actions:
        if action.action_type in (
            ActionType.SANITIZE_STEM,
            ActionType.SANITIZE_PATH,
            ActionType.RESOLVE_COLLISION,
        ):
            if (
                action.src_rel_path
                and action.dst_rel_path
                and action.src_rel_path != action.dst_rel_path
            ):
                src_abs = (content_root / action.src_rel_path).resolve()
                dst_abs = (content_root / action.dst_rel_path).resolve()

                assert_within_content_root(src_abs, content_root)
                assert_within_content_root(dst_abs, content_root)

                if src_abs.exists():
                    plan.disk_renames.append((src_abs, dst_abs, action.reason))

    return plan


def execute_normalization_plan(plan: NormalizationPlan) -> bool:
    """Executes staged disk renames in-place with directory creation and case-safety."""
    for src, dst, _ in plan.disk_renames:
        if src == dst or not src.exists():
            continue
        dst.parent.mkdir(parents=True, exist_ok=True)

        # Case-only rename safety for case-insensitive filesystems (macOS/Windows)
        if src.parent == dst.parent and src.name.lower() == dst.name.lower():
            tmp = dst.parent / f".norm_case_tmp_{os.urandom(4).hex()}_{dst.name}"
            src.rename(tmp)
            tmp.rename(dst)
        else:
            src.rename(dst)

    return True


def apply_file_patches(file_abs: Path, patches: list[LinkPatch]) -> None:
    """Applies character-slice substitutions in descending order using atomic temp file replacement."""
    if not patches:
        return

    content = file_abs.read_text(encoding="utf-8")
    sorted_patches = sorted(patches, key=lambda p: p.start_char, reverse=True)

    for patch in sorted_patches:
        content = (
            content[: patch.start_char] + patch.new_target + content[patch.end_char :]
        )

    tmp_path = file_abs.with_name(f".tmp_patch_{os.urandom(6).hex()}_{file_abs.name}")
    tmp_path.write_text(content, encoding="utf-8")
    os.replace(tmp_path, file_abs)


def execute_link_healing_plan(content_root: Path, healing_plan: LinkHealingPlan) -> int:
    """Applies all staged link patches across affected Markdown documents."""
    patched_count = 0
    content_root = content_root.resolve()

    for rel_path, patches in healing_plan.patches_by_file.items():
        if not patches:
            continue
        file_abs = content_root / rel_path
        if file_abs.is_file():
            apply_file_patches(file_abs, patches)
            patched_count += len(patches)

    return patched_count


def prune_empty_directories(content_root: Path):
    """Recursively removes empty directory branches left behind after file renames."""
    content_root = content_root.resolve()
    for root, dirs, _ in os.walk(content_root, topdown=False):
        for d in dirs:
            dir_path = (Path(root) / d).resolve()
            if dir_path == content_root:
                continue
            try:
                assert_within_content_root(dir_path, content_root)
                if not any(dir_path.iterdir()):
                    dir_path.rmdir()
            except (OSError, ContentBoundaryError):
                pass


def split_flow_items(text: str) -> list[str]:
    """Splits flow collections by comma, preserving nested quotes, brackets, and braces."""
    parts = []
    current = []
    in_quote = None
    depth_bracket = 0
    depth_brace = 0
    for ch in text:
        if in_quote:
            current.append(ch)
            if ch == in_quote:
                in_quote = None
        elif ch in ('"', "'"):
            in_quote = ch
            current.append(ch)
        elif ch == "[":
            depth_bracket += 1
            current.append(ch)
        elif ch == "]":
            depth_bracket -= 1
            current.append(ch)
        elif ch == "{":
            depth_brace += 1
            current.append(ch)
        elif ch == "}":
            depth_brace -= 1
            current.append(ch)
        elif ch == "," and depth_bracket == 0 and depth_brace == 0:
            part = "".join(current).strip()
            if part:
                parts.append(part)
            current = []
        else:
            current.append(ch)
    part = "".join(current).strip()
    if part:
        parts.append(part)
    return parts


def parse_yaml_scalar(val: str) -> Any:
    """Parses scalar values (strings, quotes, numbers, booleans, flow collections)."""
    val = val.strip()
    if not val:
        return ""
    if (val.startswith('"') and val.endswith('"')) or (
        val.startswith("'") and val.endswith("'")
    ):
        if len(val) >= 2:
            inner = val[1:-1]
            if val.startswith('"'):
                inner = (
                    inner.replace('\\"', '"')
                    .replace("\\n", "\n")
                    .replace("\\t", "\t")
                    .replace("\\\\", "\\")
                )
            else:
                inner = inner.replace("''", "'")
            return inner
        return ""
    if val in ("true", "True", "TRUE"):
        return True
    if val in ("false", "False", "FALSE"):
        return False
    if val in ("null", "Null", "NULL", "~"):
        return None
    if val.startswith("[") and val.endswith("]"):
        inner = val[1:-1].strip()
        if not inner:
            return []
        return [parse_yaml_scalar(p) for p in split_flow_items(inner)]
    if val.startswith("{") and val.endswith("}"):
        inner = val[1:-1].strip()
        if not inner:
            return {}
        res = {}
        for p in split_flow_items(inner):
            if ":" in p:
                k, v = p.split(":", 1)
                res[k.strip().strip("'\"")] = parse_yaml_scalar(v.strip())
        return res
    try:
        if val.isdigit() or (val.startswith("-") and val[1:].isdigit()):
            return int(val)
        return float(val)
    except ValueError:
        pass
    return val


def extract_frontmatter_lines(text: str) -> list[tuple[int, str]]:
    """Extracts non-empty, non-comment lines with indentation from YAML frontmatter."""
    clean_text = text.lstrip("\ufeff")
    if not clean_text.startswith("---"):
        return []
    lines = clean_text.splitlines()
    parsed_lines = []
    for line in lines[1:]:
        stripped = line.strip()
        if stripped in ("---", "..."):
            break
        if not stripped or stripped.startswith("#"):
            continue
        indent = len(line) - len(line.lstrip())
        parsed_lines.append((indent, stripped))
    return parsed_lines


def parse_yaml_block(lines: list[tuple[int, str]], start_idx: int) -> tuple[Any, int]:
    """Recursively parses an indentation block into nested dicts or lists."""
    if start_idx >= len(lines):
        return {}, start_idx

    base_indent = lines[start_idx][0]
    first_text = lines[start_idx][1]

    # Sequence / List Block
    if first_text.startswith("- ") or first_text == "-":
        result_list = []
        idx = start_idx
        while idx < len(lines):
            indent, text = lines[idx]
            if indent < base_indent:
                break
            if indent == base_indent and (text.startswith("- ") or text == "-"):
                after_dash = text[2:].strip() if text.startswith("- ") else ""
                idx += 1

                # Mapping inside list item (e.g. "- id: turing1936")
                if (
                    after_dash
                    and ":" in after_dash
                    and not (
                        after_dash.startswith('"')
                        or after_dash.startswith("'")
                        or after_dash.startswith("[")
                    )
                ):
                    k, v = after_dash.split(":", 1)
                    k = k.strip().strip("'\"")
                    v = v.strip()
                    item_dict = {}

                    if v in ("|", ">"):
                        sub_lines = []
                        while idx < len(lines) and lines[idx][0] > indent:
                            sub_lines.append(lines[idx][1])
                            idx += 1
                        item_dict[k] = (
                            "\n".join(sub_lines) if v == "|" else " ".join(sub_lines)
                        )
                    elif v:
                        item_dict[k] = parse_yaml_scalar(v)
                    else:
                        if idx < len(lines) and lines[idx][0] > indent:
                            sub_val, idx = parse_yaml_block(lines, idx)
                            item_dict[k] = sub_val
                        else:
                            item_dict[k] = ""

                    # Collect remaining sibling attributes of this item
                    while idx < len(lines) and lines[idx][0] > base_indent:
                        sub_indent, sub_text = lines[idx]
                        if (
                            sub_indent > base_indent
                            and ":" in sub_text
                            and not (sub_text.startswith("- ") or sub_text == "-")
                        ):
                            sk, sv = sub_text.split(":", 1)
                            sk = sk.strip().strip("'\"")
                            sv = sv.strip()
                            idx += 1
                            if sv in ("|", ">"):
                                sub_lines = []
                                while idx < len(lines) and lines[idx][0] > sub_indent:
                                    sub_lines.append(lines[idx][1])
                                    idx += 1
                                item_dict[sk] = (
                                    "\n".join(sub_lines)
                                    if sv == "|"
                                    else " ".join(sub_lines)
                                )
                            elif sv:
                                item_dict[sk] = parse_yaml_scalar(sv)
                            else:
                                if idx < len(lines) and lines[idx][0] > sub_indent:
                                    sub_val, idx = parse_yaml_block(lines, idx)
                                    item_dict[sk] = sub_val
                                else:
                                    item_dict[sk] = ""
                        else:
                            break
                    result_list.append(item_dict)
                elif after_dash:
                    result_list.append(parse_yaml_scalar(after_dash))
                else:
                    if idx < len(lines) and lines[idx][0] > base_indent:
                        sub_val, idx = parse_yaml_block(lines, idx)
                        result_list.append(sub_val)
                    else:
                        result_list.append("")
            else:
                break
        return result_list, idx

    # Mapping / Dict Block
    result_dict = {}
    idx = start_idx
    while idx < len(lines):
        indent, text = lines[idx]
        if indent < base_indent:
            break
        if indent == base_indent:
            if ":" in text and not (text.startswith("- ") or text == "-"):
                k, v = text.split(":", 1)
                k = k.strip().strip("'\"")
                v = v.strip()
                idx += 1
                if v in ("|", ">"):
                    sub_lines = []
                    while idx < len(lines) and lines[idx][0] > base_indent:
                        sub_lines.append(lines[idx][1])
                        idx += 1
                    result_dict[k] = (
                        "\n".join(sub_lines) if v == "|" else " ".join(sub_lines)
                    )
                elif v:
                    result_dict[k] = parse_yaml_scalar(v)
                else:
                    if idx < len(lines) and lines[idx][0] > base_indent:
                        sub_val, idx = parse_yaml_block(lines, idx)
                        result_dict[k] = sub_val
                    else:
                        result_dict[k] = ""
            else:
                idx += 1
        else:
            break
    return result_dict, idx


def parse_frontmatter_dict(text: str) -> dict:
    """Parses YAML frontmatter using deterministic indentation-aware hierarchy."""
    lines = extract_frontmatter_lines(text)
    if not lines:
        return {}
    parsed, _ = parse_yaml_block(lines, 0)
    return parsed if isinstance(parsed, dict) else {}


def extract_frontmatter_metadata(
    content: str, stem: str
) -> tuple[str, str, str, bool, Optional[str], Optional[str]]:
    parsed = parse_frontmatter_dict(content)
    title = str(parsed.get("title", "")).strip()
    date_edtf = str(parsed.get("date_edtf") or parsed.get("date", "")).strip()

    keywords_val = parsed.get("keywords", "")
    if isinstance(keywords_val, list):
        keywords = " ".join(str(k).strip() for k in keywords_val)
    elif isinstance(keywords_val, str):
        keywords = keywords_val.strip()
    else:
        keywords = ""

    # Mask code blocks and inline code spans to eliminate false positives
    masked_content = mask_code_and_delimiters(content)

    custom_bib = parsed.get("bibliography")
    if isinstance(custom_bib, list) and custom_bib:
        custom_bib = str(custom_bib[0]).strip()
    elif isinstance(custom_bib, str):
        custom_bib = custom_bib.strip()
    else:
        custom_bib = None

    csl_style = parsed.get("csl")
    if isinstance(csl_style, str):
        csl_style = csl_style.strip()
    else:
        csl_style = None

    has_citations = bool(
        CITATION_PATTERN.search(masked_content)
        or custom_bib
        or csl_style
        or ("references" in parsed)
    )

    if not title:
        clean_stem = stem
        ts_match = re.match(r"^(\d{8}|\d{12}|\d{14})[-_\s]+(.+)$", clean_stem)
        if ts_match:
            clean_stem = ts_match.group(2)
        title = clean_stem.replace("-", " ").replace("_", " ").title()

    return title, date_edtf, keywords, has_citations, custom_bib, csl_style


def sync_db_with_disk(content_root: Path, db: VaultDB):
    """Atomically refreshes the SQLite ledger to match physical disk state."""
    scan_res = scan_vault(content_root, db)
    current_paths = {f.rel_path for f in scan_res.files}
    current_canonicals = {f.canonical_filename for f in scan_res.files}
    canonical_to_rel = {f.canonical_filename: f.rel_path for f in scan_res.files}

    existing_db_files = db.get_all_files()
    paths_to_delete = [
        rel_path
        for rel_path in existing_db_files.keys()
        if rel_path not in current_paths
    ]
    if paths_to_delete:
        db.delete_files_by_paths_batch(paths_to_delete)

    files_to_upsert = [
        FileRecord(
            id=None,
            canonical_filename=f.canonical_filename,
            stem=f.stem,
            ext=f.ext,
            rel_path=f.rel_path,
            sha256=f.sha256,
            mtime=f.mtime,
            mtime_ns=f.mtime_ns,
            size=f.size,
            is_media=f.is_media,
            is_secure=f.is_secure,
        )
        for f in scan_res.files
    ]
    db.upsert_files_batch(files_to_upsert)

    metadata_to_upsert: list[DocMetadataRecord] = []
    links_by_source: dict[str, list] = {}

    for f in scan_res.files:
        if not f.is_media and f.ext in MARKDOWN_EXTENSIONS:
            try:
                content = f.abs_path.read_text(encoding="utf-8")
                extracted = parse_markdown_links(content, f.canonical_filename)
                all_links = to_link_records(
                    extracted,
                    target_rel_map=canonical_to_rel,
                    current_canonicals=current_canonicals,
                )
                links_by_source[f.canonical_filename] = all_links

                title, date_edtf, keywords, has_cites, _, _ = (
                    extract_frontmatter_metadata(content, f.stem)
                )
                metadata_to_upsert.append(
                    DocMetadataRecord(
                        canonical_filename=f.canonical_filename,
                        title=title,
                        date_edtf=date_edtf,
                        keywords=keywords,
                        has_citations=has_cites,
                    )
                )
            except (OSError, UnicodeDecodeError):
                pass

    if metadata_to_upsert:
        db.upsert_doc_metadata_batch(metadata_to_upsert)
    if links_by_source:
        db.replace_all_links_batch(links_by_source)


def audit_security_boundaries(
    scan_result: VaultScanResult,
) -> list[tuple[str, str, int, str]]:
    """Validates media isolation boundaries between secure and public contexts."""
    violations = []
    canonical_map = {f.canonical_filename: f for f in scan_result.files}
    stem_map = {f.stem: f for f in scan_result.files if not f.is_media}

    for f in scan_result.files:
        if f.is_media or f.ext not in MARKDOWN_EXTENSIONS:
            continue

        try:
            content = f.abs_path.read_text(encoding="utf-8")
            links = parse_markdown_links(content, f.canonical_filename)
            for link in links:
                target_file = canonical_map.get(link.target_canonical)
                if not target_file:
                    target_file = stem_map.get(link.target_stem)

                if not target_file:
                    continue

                if (
                    link.is_image or target_file.is_media
                ) and target_file.is_secure != f.is_secure:
                    s_ctx = "SECURE" if f.is_secure else "PUBLIC"
                    t_ctx = "SECURE" if target_file.is_secure else "PUBLIC"
                    violations.append(
                        (
                            f.rel_path,
                            target_file.rel_path,
                            link.line_number,
                            f"{s_ctx} document embeds {t_ctx} media asset",
                        )
                    )
        except (OSError, UnicodeDecodeError):
            pass

    return violations


def recover_uncommitted_journal(content_root: Path, db: VaultDB) -> bool:
    """
    Recovers from an interrupted normalization session recorded in the mutation journal.
    Rolls forward any uncommitted physical operations and re-synchronizes the ledger.
    Returns True if an interrupted session was recovered, False otherwise.
    """
    journal = db.get_uncommitted_journal()
    if not journal or journal.id is None:
        return False

    content_root = content_root.resolve()
    logger = get_logger("recovery")
    logger.warning(
        "Interrupted mutation session discovered: %s (Stage: %s, Created: %s). Initiating roll-forward recovery...",
        journal.session_id,
        journal.stage,
        journal.created_at,
    )

    try:
        if journal.stage == "COMMITTED":
            db.clear_committed_journals()
            logger.info("Cleared dangling committed journal (%s).", journal.session_id)
            return True

        # Phase A: Complete any pending file renames
        if journal.stage in ("STAGED", "RENAMED"):
            try:
                renames = json.loads(journal.file_renames_json)
            except Exception as e:
                logger.error("Failed to parse file_renames_json during recovery: %s", e)
                renames = []

            for src_str, dst_str in renames:
                src_path = Path(src_str)
                dst_path = Path(dst_str)
                if src_path.exists() and not dst_path.exists():
                    assert_within_content_root(src_path, content_root)
                    assert_within_content_root(dst_path, content_root)
                    dst_path.parent.mkdir(parents=True, exist_ok=True)
                    if (
                        src_path.parent == dst_path.parent
                        and src_path.name.lower() == dst_path.name.lower()
                    ):
                        tmp = (
                            dst_path.parent
                            / f".norm_case_tmp_{os.urandom(4).hex()}_{dst_path.name}"
                        )
                        src_path.rename(tmp)
                        tmp.rename(dst_path)
                    else:
                        src_path.rename(dst_path)
                    logger.info(
                        "Recovered file rename: %s -> %s", src_path.name, dst_path.name
                    )

            prune_empty_directories(content_root)
            db.update_journal_stage(journal.id, "RENAMED")

        # Phase B: Complete link healing if needed
        if journal.stage in ("STAGED", "RENAMED"):
            scan_result = scan_vault(content_root, db)
            boundary_violations = audit_security_boundaries(scan_result)
            canonical_to_final = {
                f.canonical_filename: f.rel_path for f in scan_result.files
            }
            healing_plan, _ = plan_link_healing(
                content_root=content_root,
                scanned_files=scan_result.files,
                relocation_map={},
                canonical_to_final_rel=canonical_to_final,
                boundary_violations=boundary_violations,
            )
            if healing_plan.has_patches:
                execute_link_healing_plan(content_root, healing_plan)
                logger.info(
                    "Recovered in-place link updates across %d files.",
                    len(healing_plan.patches_by_file),
                )

            db.update_journal_stage(journal.id, "PATCHED")

        # Phase C: Finalize ledger synchronization and commit journal
        sync_db_with_disk(content_root, db)
        db.update_journal_stage(journal.id, "COMMITTED")
        db.clear_committed_journals()
        logger.info(
            "Successfully recovered and committed interrupted session %s.",
            journal.session_id,
        )
        return True

    except Exception as exc:
        logger.critical("Crash recovery encountered an unexpected error: %s", exc)
        return False


def extract_embedded_reference_ids(content: str) -> set[str]:
    """Extracts reference IDs declared under frontmatter 'references:' block."""
    parsed = parse_frontmatter_dict(content)
    refs = parsed.get("references")
    ids = set()
    if isinstance(refs, list):
        for entry in refs:
            if isinstance(entry, dict) and "id" in entry:
                ids.add(str(entry["id"]).strip())
            elif isinstance(entry, str) and entry.startswith("id:"):
                ids.add(entry.split(":", 1)[1].strip().strip("'\""))

    if not ids:
        lines = extract_frontmatter_lines(content)
        frontmatter_text = "\n".join(text for _, text in lines)
        if "references:" in frontmatter_text:
            for m in re.finditer(
                r"^\s*(?:-\s+)?id:\s*['\"]?([a-zA-Z0-9_:.#$%&-]+)['\"]?\s*$",
                frontmatter_text,
                re.MULTILINE,
            ):
                ids.add(m.group(1).strip())
    return ids


def audit_citations(
    scan_result: VaultScanResult,
) -> list[CitationDiagnostic]:
    """Validates citations against available bibliography files and embedded references."""
    diagnostics: list[CitationDiagnostic] = []

    # Map all scanned files by canonical filename (lowercase) to ScannedFile
    canonical_map = {f.canonical_filename.lower(): f for f in scan_result.files}

    # Find vault central bibliography candidate anywhere in vault
    central_bib_file = None
    for cand in ["references.bib", "library.bib", "bibliography.bib"]:
        if cand in canonical_map:
            central_bib_file = canonical_map[cand]
            break

    # Cache parsed bib keys by canonical filename
    bib_keys_cache: dict[str, set[str]] = {}

    def get_keys_for_bib(scanned_bib: ScannedFile) -> set[str]:
        if scanned_bib.canonical_filename not in bib_keys_cache:
            bib_keys_cache[scanned_bib.canonical_filename] = extract_bibtex_keys(
                scanned_bib.abs_path
            )
        return bib_keys_cache[scanned_bib.canonical_filename]

    central_keys = get_keys_for_bib(central_bib_file) if central_bib_file else set()

    for f in scan_result.files:
        if f.is_media or f.ext not in MARKDOWN_EXTENSIONS:
            continue
        try:
            content = f.abs_path.read_text(encoding="utf-8")
        except (OSError, UnicodeDecodeError):
            continue

        title, date_edtf, keywords, has_cites, custom_bib, csl_style = (
            extract_frontmatter_metadata(content, f.stem)
        )
        if not has_cites:
            continue

        embedded_keys = extract_embedded_reference_ids(content)
        active_bib_keys: set[str] = set(embedded_keys)

        bib_source_parts = []
        if embedded_keys:
            bib_source_parts.append("embedded references")

        if custom_bib:
            clean_custom = Path(custom_bib).name.lower()
            if clean_custom in canonical_map:
                target_bib = canonical_map[clean_custom]
                active_bib_keys.update(get_keys_for_bib(target_bib))
                bib_source_parts.append(target_bib.rel_path)
            else:
                direct_path = (f.abs_path.parent / custom_bib).resolve()
                if direct_path.is_file():
                    active_bib_keys.update(extract_bibtex_keys(direct_path))
                    bib_source_parts.append(custom_bib)
                else:
                    diagnostics.append(
                        CitationDiagnostic(
                            source_rel_path=f.rel_path,
                            line_number=1,
                            citekey=custom_bib,
                            reason=f"Custom bibliography '{custom_bib}' declared in frontmatter not found.",
                        )
                    )
        elif central_bib_file:
            active_bib_keys.update(central_keys)
            bib_source_parts.append(central_bib_file.rel_path)

        bib_source_name = " and ".join(bib_source_parts) if bib_source_parts else "none"

        in_text_cites = extract_citation_keys_with_lines(content)
        if in_text_cites and not active_bib_keys and not custom_bib:
            for key, line_no in in_text_cites:
                diagnostics.append(
                    CitationDiagnostic(
                        source_rel_path=f.rel_path,
                        line_number=line_no,
                        citekey=key,
                        reason="No bibliography file or embedded references found in repository.",
                    )
                )
        elif in_text_cites and active_bib_keys:
            for key, line_no in in_text_cites:
                if key not in active_bib_keys:
                    diagnostics.append(
                        CitationDiagnostic(
                            source_rel_path=f.rel_path,
                            line_number=line_no,
                            citekey=key,
                            reason=f"Key '@{key}' not found in {bib_source_name}.",
                        )
                    )

    return diagnostics


def print_audit_report(
    norm_plan: NormalizationPlan,
    boundary_violations: list[tuple[str, str, int, str]],
    broken_links: list[BrokenLinkDiagnostic],
    collisions: dict[str, list[str]],
    scan_time_ms: float,
    citation_diagnostics: Optional[list[CitationDiagnostic]] = None,
):
    """Outputs an ANSI-colorized diagnostic scorecard of the vault state."""
    print(f"\n{BOLD}{CYAN}=== Kykloi Vault Audit & Health Report ==={RESET}")
    print(f"{DIM}Scan duration: {scan_time_ms:.2f} ms{RESET}\n")

    has_issues = False

    # 1. Filename Sanitization Requirements
    if norm_plan.has_changes:
        has_issues = True
        print(
            f"{BOLD}{YELLOW}Un-normalized Filenames Requiring Normalization ({len(norm_plan.disk_renames)}):{RESET}"
        )
        for src, dst, reason in norm_plan.disk_renames:
            print(f"  {YELLOW}[RENAME]{RESET} {src.name} -> {BOLD}{dst.name}{RESET}")
            print(f"           {DIM}Target: {dst}{RESET}")
        print()

    # 2. Filename Collisions
    if collisions:
        has_issues = True
        print(
            f"{BOLD}{RED}CRITICAL: Stem Collisions Detected ({len(collisions)}):{RESET}"
        )
        for fname, paths in collisions.items():
            print(f"  {RED}[COLLISION]{RESET} '{fname}':")
            for p in paths:
                print(f"    - {p}")
        print()

    # 3. Security Boundary Violations
    if boundary_violations:
        has_issues = True
        print(
            f"{BOLD}{RED}CRITICAL: Security Boundary Violations ({len(boundary_violations)}):{RESET}"
        )
        for src, tgt, line, reason in boundary_violations:
            print(f"  {RED}[BOUNDARY]{RESET} {src}:{line} -> {tgt} ({reason})")
        print()

    # 4. Broken Link Diagnostics
    if broken_links:
        has_issues = True
        print(
            f"{BOLD}{MAGENTA}Broken References Requiring Author Attention ({len(broken_links)}):{RESET}"
        )
        for diag in broken_links:
            print(
                f"  {MAGENTA}[BROKEN LINK]{RESET} {diag.source_rel_path}:{diag.line_number}"
            )
            print(f"                Target:   {diag.raw_target}")
            if diag.suggested_fix:
                print(f"                {GREEN}Fix with: {diag.suggested_fix}{RESET}")
            else:
                print(f"                {RED}Status:   {diag.reason}{RESET}")
        print()

    # 5. Unanchored Citations
    if citation_diagnostics:
        has_issues = True
        print(
            f"{BOLD}{YELLOW}Unanchored Citations Requiring Author Attention ({len(citation_diagnostics)}):{RESET}"
        )
        for diag in citation_diagnostics:
            print(
                f"  {YELLOW}[UNANCHORED CITATION]{RESET} {diag.source_rel_path}:{diag.line_number}"
            )
            print(f"                Citekey:  @{diag.citekey}")
            print(f"                Status:   {diag.reason}")
        print()

    if not has_issues:
        print(
            f"{GREEN}[+] Vault is in pristine archival health. Zero anomalies detected.{RESET}\n"
        )


def scaffold_new_document(content_root: Path) -> Path | None:
    """Interactive wizard for generating archival notes with valid slugs and frontmatter."""
    print(f"\n{BOLD}{CYAN}=== Create New Archival Document ==={RESET}")
    try:
        title = input(f"{BOLD}Document Title: {RESET}").strip()
        if not title:
            print(f"{YELLOW}Operation cancelled: Title cannot be empty.{RESET}")
            return None

        sub_dir = input(
            f"{BOLD}Subdirectory relative to content/ (press Enter for root): {RESET}"
        ).strip()
        is_secure_input = (
            input(f"{BOLD}Is this document encrypted /secure/? [y/N]: {RESET}")
            .strip()
            .lower()
        )
        is_secure = is_secure_input in ("y", "yes")

        date_stamp = datetime.datetime.now().strftime("%Y%m%d%H%M%S")
        slug_title = slugify_stem(title)
        filename = f"{date_stamp}-{slug_title}.md"

        target_dir = content_root
        if is_secure:
            target_dir = target_dir / "secure"
        if sub_dir:
            target_dir = target_dir / sub_dir

        target_dir.mkdir(parents=True, exist_ok=True)
        file_path = target_dir / filename

        if file_path.exists():
            print(f"{RED}Error: File '{file_path}' already exists.{RESET}")
            return None

        today_edtf = datetime.date.today().isoformat()
        frontmatter = f"""---
title: "{title}"
date_edtf: "{today_edtf}"
keywords: []
---

# {title}

"""
        file_path.write_text(frontmatter, encoding="utf-8")
        print(
            f"\n{GREEN}[+] Created document: {file_path.relative_to(content_root)}{RESET}\n"
        )
        return file_path

    except (KeyboardInterrupt, EOFError):
        print(f"\n{YELLOW}Aborted by user.{RESET}")
        return None


def write_broken_links_report(
    boundary_violations: list[tuple[str, str, int, str]],
    broken_links: list[BrokenLinkDiagnostic],
    quarantined: list[tuple[str, str]],
    collisions: dict[str, list[str]],
    log_path: Path,
):
    """Writes a comprehensive diagnostic report to logs/broken-links.log."""
    log_path.parent.mkdir(parents=True, exist_ok=True)
    stamp = datetime.datetime.now(datetime.timezone.utc).isoformat()
    lines = [
        "=" * 80,
        "                    KYKLOI VAULT AUDIT & BROKEN REFERENCES",
        "=" * 80,
        f"Timestamp (UTC): {stamp}",
        f"Total Boundary Violations: {len(boundary_violations)}",
        f"Total Broken / Dead References: {len(broken_links)}",
        f"Total Quarantined Discontinuities: {len(quarantined)}",
        f"Total Stem Collisions: {len(collisions)}",
        "",
    ]

    # Section 1: Security Boundary Violations
    lines.append("-" * 80)
    lines.append(
        "1. SECURITY BOUNDARY VIOLATIONS (Action Required: Relocate asset or update link)"
    )
    lines.append("-" * 80)
    if boundary_violations:
        for idx, (src, tgt, line, reason) in enumerate(boundary_violations, 1):
            lines.append(f"[BOUNDARY-{idx:02d}]")
            lines.append(f"  Source Note:   {src} (Line {line})")
            lines.append(f"  Target Asset:  {tgt}")
            lines.append(f"  Violation:     {reason}")
            lines.append(
                "  Remediation:   Ensure markdown document and embedded media share the same security profile."
            )
            lines.append("")
    else:
        lines.append("  None detected.")
        lines.append("")

    # Section 2: Quarantined Discontinuities
    lines.append("-" * 80)
    lines.append(
        "2. QUARANTINED UNRESOLVED DISCONTINUITIES (Case 6: Path, Name & Content Changed)"
    )
    lines.append("-" * 80)
    if quarantined:
        for idx, (db_p, disk_p) in enumerate(quarantined, 1):
            lines.append(f"[QUARANTINE-{idx:02d}]")
            lines.append(f"  Unmatched DB Record:   {db_p}")
            lines.append(f"  Unmatched Disk File:   {disk_p}")
            lines.append(
                "  Status:                Ambiguous identity. File content, path, and name were all altered."
            )
            lines.append(
                "  Remediation:           Verify file identity and update links manually if needed."
            )
            lines.append("")
    else:
        lines.append("  None detected.")
        lines.append("")

    # Section 3: Dead Links
    lines.append("-" * 80)
    lines.append("3. MISSING ASSETS & DEAD REFERENCES (404 Not Found)")
    lines.append("-" * 80)
    dead_links = [d for d in broken_links if d.category == "DEAD_LINK"]
    if dead_links:
        for idx, diag in enumerate(dead_links, 1):
            lines.append(f"[DEAD-LINK-{idx:02d}]")
            lines.append(
                f"  Source Note:   {diag.source_rel_path} (Line {diag.line_number})"
            )
            lines.append(f"  Raw Target:    {diag.raw_target}")
            lines.append(f"  Reason:        {diag.reason}")
            if diag.suggested_fix:
                lines.append(f"  Suggested Fix: {diag.suggested_fix}")
            lines.append(
                "  Remediation:   Supply the missing file or remove/update the Markdown link."
            )
            lines.append("")
    else:
        lines.append("  None detected.")
        lines.append("")

    # Section 4: Stem Collisions
    lines.append("-" * 80)
    lines.append("4. STEM COLLISIONS (Files with identical canonical filenames)")
    lines.append("-" * 80)
    if collisions:
        for fname, paths in collisions.items():
            lines.append(f"[COLLISION] '{fname}':")
            for p in paths:
                lines.append(f"  - {p}")
            lines.append(
                "  Remediation: Disambiguate file names to maintain globally unique stems."
            )
            lines.append("")
    else:
        lines.append("  None detected.")
        lines.append("")

    lines.append("=" * 80)
    log_path.write_text("\n".join(lines), encoding="utf-8")


def run_audit(
    content_root: Path, db_path: Path
) -> tuple[int, NormalizationPlan, list[BrokenLinkDiagnostic]]:
    """Runs a complete read-only health audit of the vault and writes logs/broken-links.log."""
    t0 = time.perf_counter()
    with VaultDB(db_path) as db:
        db.init_schema()
        recover_uncommitted_journal(content_root, db)
        scan_result = scan_vault(content_root, db)
        boundary_violations = audit_security_boundaries(scan_result)
        diff_plan = compute_diff(scan_result, db)
        norm_plan = build_normalization_plan(content_root, diff_plan)

        healing_plan, diagnostics = plan_link_healing(
            content_root=content_root,
            scanned_files=scan_result.files,
            relocation_map=diff_plan.relocation_map,
            canonical_to_final_rel=diff_plan.canonical_to_final_rel,
            boundary_violations=boundary_violations,
        )

        broken_links_log_path = PROJECT_ROOT / "logs" / "broken-links.log"
        write_broken_links_report(
            boundary_violations=boundary_violations,
            broken_links=diagnostics,
            quarantined=diff_plan.quarantined_discontinuities,
            collisions=diff_plan.collisions,
            log_path=broken_links_log_path,
        )

        scan_time_ms = (time.perf_counter() - t0) * 1000.0
        citation_diagnostics = audit_citations(scan_result)

        print_audit_report(
            norm_plan=norm_plan,
            boundary_violations=boundary_violations,
            broken_links=diagnostics,
            collisions=diff_plan.collisions,
            scan_time_ms=scan_time_ms,
            citation_diagnostics=citation_diagnostics,
        )

        has_critical = bool(
            boundary_violations or diff_plan.collisions or norm_plan.has_changes
        )
        exit_code = (
            1 if has_critical else (2 if (diagnostics or citation_diagnostics) else 0)
        )
        return exit_code, norm_plan, diagnostics


def run_normalization_pipeline(
    content_root: Path,
    db_path: Path,
    auto_apply: bool = False,
) -> int:
    """Normalizes filenames on disk, applies in-place link healing, and updates the SQLite ledger."""
    content_root = content_root.resolve()
    db_path = db_path.resolve()

    if not content_root.exists() or not content_root.is_dir():
        print(
            f"{RED}[FATAL] Content directory not found: {content_root}{RESET}",
            file=sys.stderr,
        )
        return 1

    with VaultDB(db_path) as db:
        db.init_schema()
        recover_uncommitted_journal(content_root, db)
        scan_result = scan_vault(content_root, db)
        boundary_violations = audit_security_boundaries(scan_result)
        diff_plan = compute_diff(scan_result, db)
        norm_plan = build_normalization_plan(content_root, diff_plan)

        healing_plan, diagnostics = plan_link_healing(
            content_root=content_root,
            scanned_files=scan_result.files,
            relocation_map=diff_plan.relocation_map,
            canonical_to_final_rel=diff_plan.canonical_to_final_rel,
            boundary_violations=boundary_violations,
        )

        broken_links_log_path = PROJECT_ROOT / "logs" / "broken-links.log"
        write_broken_links_report(
            boundary_violations=boundary_violations,
            broken_links=diagnostics,
            quarantined=diff_plan.quarantined_discontinuities,
            collisions=diff_plan.collisions,
            log_path=broken_links_log_path,
        )

        if not norm_plan.has_changes and not healing_plan.has_patches:
            sync_db_with_disk(content_root, db)
            return 0

        if norm_plan.has_changes:
            print(
                f"\n{BOLD}{YELLOW}Planned Filename Normalizations ({len(norm_plan.disk_renames)} files):{RESET}"
            )
            for src, dst, _ in norm_plan.disk_renames:
                print(
                    f"  {src.relative_to(content_root)} -> {BOLD}{dst.relative_to(content_root)}{RESET}"
                )
            print()

        if healing_plan.has_patches:
            print(
                f"\n{BOLD}{CYAN}Planned In-Place Link Updates ({healing_plan.total_patch_count} links in {len(healing_plan.patches_by_file)} files):{RESET}"
            )
            for rel_p, patches in healing_plan.patches_by_file.items():
                print(f"  {BOLD}{rel_p}:{RESET}")
                for patch in patches:
                    print(
                        f"    {DIM}{patch.old_target}{RESET} -> {GREEN}{patch.new_target}{RESET}"
                    )
            print()

        if not auto_apply:
            if not sys.stdin.isatty():
                print(
                    f"{RED}[ERROR] Non-interactive environment. Use --auto-apply.{RESET}",
                    file=sys.stderr,
                )
                return 1

            try:
                answer = (
                    input(
                        f"{BOLD}Apply these renames and link updates on disk now? [y/N]: {RESET}"
                    )
                    .strip()
                    .lower()
                )
            except (KeyboardInterrupt, EOFError):
                print(f"\n{YELLOW}Aborted by user.{RESET}")
                return 1

            if answer not in ("y", "yes"):
                print(f"{YELLOW}Operation cancelled. Files remain unchanged.{RESET}")
                return 0

        # Phase 1: Write-ahead journal
        session_id = f"norm_{os.urandom(6).hex()}_{int(time.time())}"
        renames_json = json.dumps(
            [(str(s), str(d)) for s, d, _ in norm_plan.disk_renames]
        )
        patches_json = json.dumps(
            {
                k: [
                    {
                        "start": p.start_char,
                        "end": p.end_char,
                        "new": p.new_target,
                        "old": p.old_target,
                    }
                    for p in v
                ]
                for k, v in healing_plan.patches_by_file.items()
            }
        )
        jid = db.record_journal(
            session_id=session_id,
            stage="STAGED",
            file_renames_json=renames_json,
            content_patches_json=patches_json,
            created_at=datetime.datetime.now(datetime.timezone.utc).isoformat(),
        )

        # Phase 2: Physical renames
        execute_normalization_plan(norm_plan)
        db.update_journal_stage(jid, "RENAMED")
        prune_empty_directories(content_root)

        # Phase 3: In-place link healing
        if healing_plan.has_patches:
            execute_link_healing_plan(content_root, healing_plan)
            db.update_journal_stage(jid, "PATCHED")

        # Phase 4: Synchronize database and commit journal
        sync_db_with_disk(content_root, db)
        db.update_journal_stage(jid, "COMMITTED")
        db.clear_committed_journals()

        print(
            f"{GREEN}[SUCCESS] Vault normalized, links healed, and ledger updated.{RESET}\n"
        )
        return 0


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Deterministic Content Normalizer & Vault Diagnostics for Project Kykloi."
    )
    parser.add_argument(
        "--vault-dir",
        type=Path,
        default=PROJECT_ROOT / "content",
        help="Path to content vault directory (default: content/)",
    )
    parser.add_argument(
        "--db-path",
        type=Path,
        default=SCRIPT_DIR / "vault-index.db",
        help="Path to SQLite ledger (default: system/normalize/vault-index.db)",
    )
    parser.add_argument(
        "--audit",
        action="store_true",
        help="Run read-only vault health check, diagnosing filenames, broken links, and boundaries.",
    )
    parser.add_argument(
        "--normalize",
        action="store_true",
        help="Interactively normalize invalid file stems and directory names on disk.",
    )
    parser.add_argument(
        "--auto-apply",
        action="store_true",
        help="Automatically apply filename normalizations without confirmation prompts.",
    )
    parser.add_argument(
        "--new",
        action="store_true",
        help="Scaffold a new note with valid slug, frontmatter, and EDTF timestamp.",
    )
    return parser.parse_args()


def main():
    args = parse_args()
    if args.new:
        scaffold_new_document(args.vault_dir)
        sys.exit(0)

    if args.audit:
        code, _, _ = run_audit(args.vault_dir, args.db_path)
        sys.exit(code)

    if args.normalize:
        code = run_normalization_pipeline(
            args.vault_dir, args.db_path, auto_apply=args.auto_apply
        )
        sys.exit(code)

    # Default action if invoked directly without flags: run audit
    code, _, _ = run_audit(args.vault_dir, args.db_path)
    sys.exit(code)


if __name__ == "__main__":
    main()
