"""
system/normalize/slugify.py - Backwards compatibility shim for kykloi.core.slugify.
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
