"""
kykloi.normalize.slugify - Deprecated compatibility shim.

@deprecated: Import from `kykloi.core.slugify` directly. This module is retained
for backwards compatibility with external scripts and will be removed in a future version.
"""

from kykloi.core.slugify import (
    COLLAPSE_HYPHENS,
    COLLAPSE_UNDERSCORES,
    FORBIDDEN_CHARS_PATTERN,
    PUNCTUATION_SEPARATOR_PATTERN,
    RESERVED_STEMS,
    STEM_PATTERN,
    is_valid_stem,
    sanitize_path_segments,
    slugify_stem,
)

__all__ = [
    "COLLAPSE_HYPHENS",
    "COLLAPSE_UNDERSCORES",
    "FORBIDDEN_CHARS_PATTERN",
    "PUNCTUATION_SEPARATOR_PATTERN",
    "RESERVED_STEMS",
    "STEM_PATTERN",
    "is_valid_stem",
    "sanitize_path_segments",
    "slugify_stem",
]
