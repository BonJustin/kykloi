package pipeline_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/BonJustin/wyrdgewin/internal/pipeline"
	"github.com/BonJustin/wyrdgewin/internal/vault"

	_ "modernc.org/sqlite"
)

func TestBuildSearchIndex_Success(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "dist", "search.db")

	docs := []pipeline.SearchDocument{
		{
			Title:    "General Relativity and Gravitation",
			Keywords: "physics gravity spacetime einstein",
			DateEDTF: "2026-01-15",
			URL:      "physics/relativity.html",
		},
		{
			Title:    "Quantum Field Theory",
			Keywords: "physics particle quantum mechanics",
			DateEDTF: "2026-02-10",
			URL:      "physics/qft.html",
		},
		{
			Title:    "Ancient Greek Philology",
			Keywords: "linguistics greek classics",
			DateEDTF: "2025-11-01",
			URL:      "humanities/greek.html",
		},
	}

	if err := pipeline.BuildSearchIndex(docs, dbPath); err != nil {
		t.Fatalf("BuildSearchIndex failed: %v", err)
	}

	info, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("search.db not found on disk: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("search.db is empty")
	}

	// Verify database can be queried using standard SQLite FTS5 syntax matching search_worker.js
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("opening generated search.db: %v", err)
	}
	defer db.Close()

	// 1. Query keyword match (exact worker query: SELECT title, url, date_edtf FROM docs_fts WHERE docs_fts MATCH ? ORDER BY rank)
	queryFTS := "SELECT title, url, date_edtf FROM docs_fts WHERE docs_fts MATCH ? ORDER BY rank;"
	rows, err := db.Query(queryFTS, "gravity")
	if err != nil {
		t.Fatalf("executing FTS5 match query: %v", err)
	}
	defer rows.Close()

	var matches []pipeline.SearchDocument
	for rows.Next() {
		var doc pipeline.SearchDocument
		if err := rows.Scan(&doc.Title, &doc.URL, &doc.DateEDTF); err != nil {
			t.Fatal(err)
		}
		matches = append(matches, doc)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	if len(matches) != 1 {
		t.Fatalf("expected 1 match for 'gravity', got %d", len(matches))
	}
	if matches[0].Title != "General Relativity and Gravitation" {
		t.Errorf("unexpected title: %q", matches[0].Title)
	}
	if matches[0].URL != "physics/relativity.html" {
		t.Errorf("unexpected url: %q", matches[0].URL)
	}

	// 2. Query recent documents (exact worker query: SELECT title, url, date_edtf FROM docs_fts ORDER BY (date_edtf != '') DESC, date_edtf DESC, rowid DESC LIMIT 50)
	queryRecent := "SELECT title, url, date_edtf FROM docs_fts ORDER BY (date_edtf != '') DESC, date_edtf DESC, rowid DESC LIMIT 50;"
	rRows, err := db.Query(queryRecent)
	if err != nil {
		t.Fatalf("executing recent query: %v", err)
	}
	defer rRows.Close()

	var recents []pipeline.SearchDocument
	for rRows.Next() {
		var doc pipeline.SearchDocument
		if err := rRows.Scan(&doc.Title, &doc.URL, &doc.DateEDTF); err != nil {
			t.Fatal(err)
		}
		recents = append(recents, doc)
	}
	if err := rRows.Err(); err != nil {
		t.Fatal(err)
	}

	if len(recents) != 3 {
		t.Fatalf("expected 3 recent documents, got %d", len(recents))
	}
	// 2026-02-10 should be first, then 2026-01-15, then 2025-11-01
	if recents[0].Title != "Quantum Field Theory" {
		t.Errorf("expected newest first ('Quantum Field Theory'), got %q", recents[0].Title)
	}
	if recents[1].Title != "General Relativity and Gravitation" {
		t.Errorf("expected second ('General Relativity and Gravitation'), got %q", recents[1].Title)
	}
}

func TestExtractSearchDocuments(t *testing.T) {
	files := []vault.ScannedFile{
		{
			RelPath:           "notes/20261214-research.md",
			CanonicalFilename: "20261214-research.md",
			Stem:              "20261214-research",
			Ext:               ".md",
			IsMedia:           false,
		},
		{
			RelPath:           "media/diagram.png",
			CanonicalFilename: "diagram.png",
			Stem:              "diagram",
			Ext:               ".png",
			IsMedia:           true, // Should be ignored
		},
		{
			RelPath:           "no-meta.md",
			CanonicalFilename: "no-meta.md",
			Stem:              "no-meta",
			Ext:               ".md",
			IsMedia:           false,
		},
	}

	metaMap := map[string]vault.NoteMetadata{
		"20261214-research.md": {
			Title:    "Custom Research Title",
			Keywords: []string{"tag1", "tag2"},
			DateEDTF: "2026-12-14",
		},
	}

	docs := pipeline.ExtractSearchDocuments(files, metaMap)

	if len(docs) != 2 {
		t.Fatalf("expected 2 documents (media skipped), got %d", len(docs))
	}

	if docs[0].Title != "Custom Research Title" {
		t.Errorf("expected custom title, got %q", docs[0].Title)
	}
	if docs[0].Keywords != "tag1 tag2" {
		t.Errorf("expected 'tag1 tag2', got %q", docs[0].Keywords)
	}
	if docs[0].URL != "notes/20261214-research.html" {
		t.Errorf("expected URL ending in .html, got %q", docs[0].URL)
	}

	// Document without metadata should derive title from stem
	if docs[1].Title != "No Meta" {
		t.Errorf("expected derived title 'No Meta', got %q", docs[1].Title)
	}
	if docs[1].URL != "no-meta.html" {
		t.Errorf("expected 'no-meta.html', got %q", docs[1].URL)
	}
}
