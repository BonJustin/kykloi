"""
kykloi.normalize.citations - Vault-level citation auditing and diagnostic verification.
Part of Project Kykloi.
"""

from pathlib import Path
from typing import Optional

from kykloi.core.citations import (
    CitationDiagnostic,
    extract_bibtex_keys,
    extract_citation_keys_with_lines,
    extract_embedded_reference_ids,
)
from kykloi.core.frontmatter import extract_frontmatter_metadata
from kykloi.storage.scanner import (
    MARKDOWN_EXTENSIONS,
    ScannedFile,
    VaultScanResult,
)

__all__ = ["audit_citations"]


def audit_citations(
    scan_result: VaultScanResult,
) -> list[CitationDiagnostic]:
    """Validates citations against available bibliography files and embedded references."""
    diagnostics: list[CitationDiagnostic] = []

    # Map all scanned files by canonical filename (lowercase) to ScannedFile
    canonical_map = {f.canonical_filename.lower(): f for f in scan_result.files}

    # Find vault central bibliography candidate anywhere in vault
    central_bib_file: Optional[ScannedFile] = None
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
