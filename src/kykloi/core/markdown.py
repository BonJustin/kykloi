"""
kykloi.core.markdown - Markdown code masking and parsing primitives.
Part of Project Kykloi.
"""

import re

__all__ = ["mask_inline_code_spans", "mask_code_and_delimiters"]


def mask_inline_code_spans(text: str) -> str:
    """
    Scans a single line and replaces contents of inline code spans with whitespace.
    Strictly adheres to CommonMark delimiter matching without regex backtracking.
    """
    out = []
    i = 0
    n = len(text)
    while i < n:
        if text[i] == "`":
            start = i
            while i < n and text[i] == "`":
                i += 1
            delim_len = i - start
            delim = "`" * delim_len
            end = text.find(delim, i)
            if end != -1:
                total_len = (end + delim_len) - start
                out.append(" " * total_len)
                i = end + delim_len
            else:
                out.append(text[start:i])
        else:
            out.append(text[i])
            i += 1
    return "".join(out)


def mask_code_and_delimiters(content: str) -> str:
    """
    Replaces contents of fenced code blocks, inline code spans, and HTML comments
    with spaces while retaining exact string character length and newline positions.
    """
    chars = list(content)

    # 1. Mask fenced code blocks (``` or ~~~)
    lines = content.splitlines(keepends=True)
    pos = 0
    in_fenced = False
    fence_char = ""
    fence_len = 0

    for line in lines:
        stripped = line.strip()
        line_len = len(line)
        if not in_fenced:
            if stripped.startswith("```") or stripped.startswith("~~~"):
                f_char = stripped[0]
                m = re.match(r"^[`~]+", stripped)
                if m and len(m.group(0)) >= 3:
                    in_fenced = True
                    fence_char = f_char
                    fence_len = len(m.group(0))
        else:
            # Mask inner lines completely except newline
            for p in range(pos, pos + line_len):
                if chars[p] not in ("\r", "\n"):
                    chars[p] = " "
            if stripped.startswith(fence_char * fence_len):
                in_fenced = False
        pos += line_len

    # 2. Mask HTML comments (<!-- ... -->)
    comment_pattern = re.compile(r"<!--[\s\S]*?-->")
    for cm in comment_pattern.finditer("".join(chars)):
        for p in range(cm.start(), cm.end()):
            if chars[p] not in ("\r", "\n"):
                chars[p] = " "

    # 3. Mask inline code spans per line
    masked_text = "".join(chars)
    final_lines = []
    for line in masked_text.splitlines(keepends=True):
        final_lines.append(mask_inline_code_spans(line))

    return "".join(final_lines)
