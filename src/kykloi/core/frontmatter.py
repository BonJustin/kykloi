"""
kykloi.core.frontmatter - Zero-dependency YAML parser and frontmatter extraction engine.
Part of Project Kykloi.
"""

import re
from typing import Any, Optional

from kykloi.normalize.graph import mask_code_and_delimiters

_CITATION_PATTERN = None


def _get_citation_pattern():
    global _CITATION_PATTERN
    if _CITATION_PATTERN is None:
        from kykloi.core.citations import CITATION_PATTERN

        _CITATION_PATTERN = CITATION_PATTERN
    return _CITATION_PATTERN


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
    """Extracts title, EDTF date, keywords, citation presence, and bibliography styling."""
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

    cite_pat = _get_citation_pattern()
    has_citations = bool(
        cite_pat.search(masked_content)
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


__all__ = [
    "split_flow_items",
    "parse_yaml_scalar",
    "extract_frontmatter_lines",
    "parse_yaml_block",
    "parse_frontmatter_dict",
    "extract_frontmatter_metadata",
]
