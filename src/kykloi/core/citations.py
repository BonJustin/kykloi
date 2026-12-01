"""
kykloi.core.citations - BibTeX & citation key scanners and audit diagnostics.
Part of Project Kykloi.
"""

import re
from dataclasses import dataclass
from pathlib import Path

from kykloi.core.frontmatter import (
    extract_frontmatter_lines,
    parse_frontmatter_dict,
)
from kykloi.core.markdown import mask_code_and_delimiters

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


def audit_citations(scan_result):
    """Deprecated: audit_citations has moved to kykloi.normalize.citations."""
    import warnings

    warnings.warn(
        "'audit_citations' has moved from 'kykloi.core.citations' to 'kykloi.normalize.citations'.",
        DeprecationWarning,
        stacklevel=2,
    )
    from kykloi.normalize.citations import audit_citations as _impl

    return _impl(scan_result)


__all__ = [
    "CITATION_PATTERN",
    "BIB_ENTRY_PATTERN",
    "CITEKEY_PATTERN",
    "CitationDiagnostic",
    "extract_bibtex_keys",
    "extract_citation_keys_with_lines",
    "extract_embedded_reference_ids",
    "audit_citations",
]
