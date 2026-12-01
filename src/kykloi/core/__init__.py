"""
kykloi.core - Core domain models, metadata extractors, and formatting utilities.
Part of Project Kykloi.
"""

from .citations import (
    BIB_ENTRY_PATTERN,
    CITATION_PATTERN,
    CITEKEY_PATTERN,
    CitationDiagnostic,
    extract_bibtex_keys,
    extract_citation_keys_with_lines,
    extract_embedded_reference_ids,
)
from .config import (
    DEFAULT_CONFIG,
    load_vault_config,
    save_vault_config,
)
from .frontmatter import (
    extract_frontmatter_lines,
    extract_frontmatter_metadata,
    parse_frontmatter_dict,
    parse_yaml_block,
    parse_yaml_scalar,
    split_flow_items,
)
from .logger import (
    AnsiColorFormatter,
    get_logger,
    setup_logging,
    timed_step,
)
from .markdown import mask_code_and_delimiters, mask_inline_code_spans
from .slugify import (
    is_valid_stem,
    sanitize_path_segments,
    slugify_stem,
)

__all__ = [
    # Frontmatter & YAML
    "split_flow_items",
    "parse_yaml_scalar",
    "extract_frontmatter_lines",
    "parse_yaml_block",
    "parse_frontmatter_dict",
    "extract_frontmatter_metadata",
    # Citations
    "CITATION_PATTERN",
    "BIB_ENTRY_PATTERN",
    "CITEKEY_PATTERN",
    "CitationDiagnostic",
    "extract_bibtex_keys",
    "extract_citation_keys_with_lines",
    "extract_embedded_reference_ids",
    # Markdown & Delimiters
    "mask_code_and_delimiters",
    "mask_inline_code_spans",
    # Slugify & Path Sanitization
    "is_valid_stem",
    "slugify_stem",
    "sanitize_path_segments",
    # Logging
    "AnsiColorFormatter",
    "get_logger",
    "setup_logging",
    "timed_step",
    # Configuration
    "DEFAULT_CONFIG",
    "load_vault_config",
    "save_vault_config",
]


def __getattr__(name: str):
    if name == "audit_citations":
        from kykloi.normalize.citations import audit_citations

        return audit_citations
    raise AttributeError(f"module {__name__!r} has no attribute {name!r}")
