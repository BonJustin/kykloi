"""
kykloi.pipelines.html_ssg.search - SQLite FTS5 Full-Text Search Index Generator.
Part of Project Kykloi.
"""

import sqlite3
from pathlib import Path

from kykloi.core.logger import get_logger


def build_sqlite_search_index(
    records: list[dict], out_path: Path, dry_run: bool
) -> None:
    """Builds an optimized SQLite FTS5 index for full-text vault searching."""
    if dry_run:
        return

    out_path.parent.mkdir(parents=True, exist_ok=True)
    tmp_path = out_path.with_suffix(".tmp.db")
    if tmp_path.exists():
        tmp_path.unlink()

    try:
        conn = sqlite3.connect(tmp_path)
        cursor = conn.cursor()
        cursor.execute("PRAGMA page_size = 4096;")
        cursor.execute("PRAGMA journal_mode = OFF;")
        cursor.execute("PRAGMA synchronous = OFF;")

        cursor.execute(
            """
            CREATE VIRTUAL TABLE docs_fts USING fts5(
                title,
                keywords,
                date_edtf,
                url UNINDEXED,
                tokenize='porter unicode61'
            );
            """
        )

        cursor.executemany(
            """
            INSERT INTO docs_fts (title, keywords, date_edtf, url)
            VALUES (?, ?, ?, ?);
            """,
            [
                (
                    r.get("title", ""),
                    r.get("keywords", ""),
                    r.get("date_edtf", ""),
                    r.get("url", ""),
                )
                for r in records
            ],
        )

        conn.commit()
        cursor.execute("INSERT INTO docs_fts(docs_fts) VALUES('optimize');")
        conn.commit()
        cursor.execute("VACUUM;")
        conn.close()

        tmp_path.replace(out_path)
        get_logger("search").info(
            "Generated search index: %d record(s) indexed (%d bytes) at %s",
            len(records),
            out_path.stat().st_size,
            out_path.name,
        )

    except Exception:
        if tmp_path.exists():
            tmp_path.unlink()
        raise


__all__ = ["build_sqlite_search_index"]
