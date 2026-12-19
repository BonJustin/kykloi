// Package pipeline provides static site publishing and client search index compilation.
package pipeline

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BonJustin/wyrdgewin/internal/vault"

	_ "modernc.org/sqlite"
)

// SearchDocument represents a note indexed in the client-side FTS5 search index.
type SearchDocument struct {
	Title    string `json:"title"`
	Keywords string `json:"keywords"`
	DateEDTF string `json:"date_edtf"`
	URL      string `json:"url"`
}

// BuildSearchIndex compiles an optimized SQLite FTS5 database at outPath
// using the 'porter unicode61' tokenizer for in-browser client querying via SQLite WASM.
// Writes initially to a temporary file before performing an atomic rename.
func BuildSearchIndex(docs []SearchDocument, outPath string) error {
	absOut, err := filepath.Abs(outPath)
	if err != nil {
		return fmt.Errorf("resolving search db path: %w", err)
	}

	outDir := filepath.Dir(absOut)
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return fmt.Errorf("creating search db dir: %w", err)
	}

	tmpPath := filepath.Join(outDir, fmt.Sprintf(".tmp_search_%d.db", time.Now().UnixNano()))
	defer func() {
		_ = os.Remove(tmpPath)
	}()

	db, err := sql.Open("sqlite", tmpPath)
	if err != nil {
		return fmt.Errorf("opening temp search db %q: %w", tmpPath, err)
	}

	setupPragmas := []string{
		"PRAGMA page_size = 4096;",
		"PRAGMA journal_mode = OFF;",
		"PRAGMA synchronous = OFF;",
	}
	for _, p := range setupPragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return fmt.Errorf("executing pragma %q: %w", p, err)
		}
	}

	createFTS5 := `
CREATE VIRTUAL TABLE docs_fts USING fts5(
    title,
    keywords,
    date_edtf,
    url UNINDEXED,
    tokenize='porter unicode61'
);
`
	if _, err := db.Exec(createFTS5); err != nil {
		_ = db.Close()
		return fmt.Errorf("creating docs_fts virtual table: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		_ = db.Close()
		return fmt.Errorf("beginning insert transaction: %w", err)
	}

	stmt, err := tx.Prepare("INSERT INTO docs_fts (title, keywords, date_edtf, url) VALUES (?, ?, ?, ?);")
	if err != nil {
		_ = tx.Rollback()
		_ = db.Close()
		return fmt.Errorf("preparing insert statement: %w", err)
	}

	for _, doc := range docs {
		if _, err := stmt.Exec(doc.Title, doc.Keywords, doc.DateEDTF, doc.URL); err != nil {
			_ = stmt.Close()
			_ = tx.Rollback()
			_ = db.Close()
			return fmt.Errorf("inserting search doc %q: %w", doc.Title, err)
		}
	}

	if err := stmt.Close(); err != nil {
		_ = tx.Rollback()
		_ = db.Close()
		return fmt.Errorf("closing statement: %w", err)
	}

	if err := tx.Commit(); err != nil {
		_ = db.Close()
		return fmt.Errorf("committing insert transaction: %w", err)
	}

	// Optimize FTS5 b-tree segments for read performance
	if _, err := db.Exec("INSERT INTO docs_fts(docs_fts) VALUES('optimize');"); err != nil {
		_ = db.Close()
		return fmt.Errorf("optimizing fts5 index: %w", err)
	}

	// Reclaim free pages and pack database file
	if _, err := db.Exec("VACUUM;"); err != nil {
		_ = db.Close()
		return fmt.Errorf("vacuuming search db: %w", err)
	}

	if err := db.Close(); err != nil {
		return fmt.Errorf("closing temp search db: %w", err)
	}

	if err := os.Rename(tmpPath, absOut); err != nil {
		return fmt.Errorf("promoting search db to %q: %w", absOut, err)
	}

	return nil
}

// ExtractSearchDocuments converts vault scan results and metadata records
// into SearchDocument structs ready for indexing.
func ExtractSearchDocuments(files []vault.ScannedFile, metaMap map[string]vault.NoteMetadata) []SearchDocument {
	docs := make([]SearchDocument, 0, len(files))

	for _, f := range files {
		// Only index markdown documents
		if f.IsMedia {
			continue
		}

		relHTML := strings.TrimSuffix(f.RelPath, f.Ext) + ".html"
		cleanURL := escapeURLPath(relHTML)

		title := vault.TitleFromStem(f.Stem)
		keywords := ""
		dateEDTF := ""

		if meta, ok := metaMap[f.CanonicalFilename]; ok {
			if strings.TrimSpace(meta.Title) != "" {
				title = strings.TrimSpace(meta.Title)
			}
			if len(meta.Keywords) > 0 {
				keywords = strings.Join(meta.Keywords, " ")
			}
			dateEDTF = strings.TrimSpace(meta.DateEDTF)
		}

		docs = append(docs, SearchDocument{
			Title:    title,
			Keywords: keywords,
			DateEDTF: dateEDTF,
			URL:      cleanURL,
		})
	}

	return docs
}

func escapeURLPath(relPath string) string {
	parts := strings.Split(filepath.ToSlash(relPath), "/")
	escapedParts := make([]string, len(parts))
	for i, p := range parts {
		escapedParts[i] = url.PathEscape(p)
	}
	return strings.Join(escapedParts, "/")
}
