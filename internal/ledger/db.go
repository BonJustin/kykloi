// Package ledger manages the SQLite persistence layer for Kykloi.
// It stores the master file registry, link dependency graph, document metadata,
// pipeline-tagged build artifacts, and the mutation journal for crash recovery.
package ledger

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/BonJustin/kykloi/internal/vault"

	_ "modernc.org/sqlite"
)

const (
	// SchemaVersion defines the database schema compatibility version.
	SchemaVersion = "5.0"

	schemaSQL = `
PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL;

CREATE TABLE IF NOT EXISTS meta (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    canonical_filename TEXT UNIQUE NOT NULL COLLATE NOCASE,
    stem TEXT NOT NULL COLLATE NOCASE,
    ext TEXT NOT NULL COLLATE NOCASE,
    rel_path TEXT UNIQUE NOT NULL COLLATE NOCASE,
    sha256 TEXT NOT NULL,
    mtime REAL NOT NULL,
    mtime_ns INTEGER NOT NULL,
    size INTEGER NOT NULL,
    is_media INTEGER NOT NULL DEFAULT 0,
    is_secure INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_files_canonical ON files(canonical_filename);
CREATE INDEX IF NOT EXISTS idx_files_stem ON files(stem);
CREATE INDEX IF NOT EXISTS idx_files_sha256 ON files(sha256);
CREATE INDEX IF NOT EXISTS idx_files_rel_path ON files(rel_path);

CREATE TABLE IF NOT EXISTS links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    source_canonical TEXT NOT NULL COLLATE NOCASE,
    target_canonical TEXT NOT NULL COLLATE NOCASE,
    target_rel_path TEXT NOT NULL DEFAULT '',
    raw_target TEXT NOT NULL,
    line_number INTEGER,
    start_char INTEGER NOT NULL DEFAULT 0,
    end_char INTEGER NOT NULL DEFAULT 0,
    is_image INTEGER NOT NULL DEFAULT 0,
    is_broken INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY(source_canonical) REFERENCES files(canonical_filename) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_links_target ON links(target_canonical);
CREATE INDEX IF NOT EXISTS idx_links_source ON links(source_canonical);
CREATE INDEX IF NOT EXISTS idx_links_broken ON links(is_broken);

CREATE TABLE IF NOT EXISTS doc_metadata (
    canonical_filename TEXT PRIMARY KEY COLLATE NOCASE,
    title TEXT NOT NULL,
    date_edtf TEXT NOT NULL,
    keywords TEXT NOT NULL,
    has_citations INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY(canonical_filename) REFERENCES files(canonical_filename) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS build_artifacts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    pipeline TEXT NOT NULL DEFAULT 'html',
    rel_path TEXT NOT NULL COLLATE NOCASE,
    src_sha256 TEXT NOT NULL,
    global_deps_hash TEXT NOT NULL DEFAULT '',
    artifact_type TEXT NOT NULL,
    built_at REAL NOT NULL DEFAULT 0.0,
    UNIQUE(pipeline, rel_path)
);

CREATE INDEX IF NOT EXISTS idx_artifacts_pipeline ON build_artifacts(pipeline);

CREATE TABLE IF NOT EXISTS mutation_journal (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id TEXT NOT NULL,
    stage TEXT NOT NULL CHECK(stage IN ('STAGED', 'RENAMED', 'PATCHED', 'COMMITTED')),
    file_renames_json TEXT NOT NULL,
    content_patches_json TEXT NOT NULL,
    created_at TEXT NOT NULL
);
`
)

// DB represents a thread-safe connection to the Kykloi ledger database.
type DB struct {
	path string
	sql  *sql.DB
	mu   sync.RWMutex
}

// FileRecord represents a physical file tracked in the ledger.
type FileRecord struct {
	ID                int64     `json:"id"`
	CanonicalFilename string    `json:"canonical_filename"`
	Stem              string    `json:"stem"`
	Ext               string    `json:"ext"`
	RelPath           string    `json:"rel_path"`
	SHA256            string    `json:"sha256"`
	ModTime           time.Time `json:"mod_time"`
	ModTimeNs         int64     `json:"mod_time_ns"`
	Size              int64     `json:"size"`
	IsMedia           bool      `json:"is_media"`
	IsSecure          bool      `json:"is_secure"`
}

// LinkRecord represents an extracted CommonMark hyperlink or embedded image.
type LinkRecord struct {
	ID              int64  `json:"id"`
	SourceCanonical string `json:"source_canonical"`
	TargetCanonical string `json:"target_canonical"`
	TargetRelPath   string `json:"target_rel_path"`
	RawTarget       string `json:"raw_target"`
	LineNumber      int    `json:"line_number"`
	StartChar       int    `json:"start_char"`
	EndChar         int    `json:"end_char"`
	IsImage         bool   `json:"is_image"`
	IsBroken        bool   `json:"is_broken"`
}

// DocMetadataRecord contains parsed frontmatter metadata for notes.
type DocMetadataRecord struct {
	CanonicalFilename string   `json:"canonical_filename"`
	Title             string   `json:"title"`
	DateEDTF          string   `json:"date_edtf"`
	Keywords          []string `json:"keywords"`
	HasCitations      bool     `json:"has_citations"`
}

// BuildArtifactRecord stores incremental build cache state across pipelines.
type BuildArtifactRecord struct {
	ID             int64     `json:"id"`
	Pipeline       string    `json:"pipeline"`
	RelPath        string    `json:"rel_path"`
	SrcSHA256      string    `json:"src_sha256"`
	GlobalDepsHash string    `json:"global_deps_hash"`
	ArtifactType   string    `json:"artifact_type"`
	BuiltAt        time.Time `json:"built_at"`
}

// JournalRecord represents a staged or recovered mutation journal entry.
type JournalRecord struct {
	ID                 int64  `json:"id"`
	SessionID          string `json:"session_id"`
	Stage              string `json:"stage"` // STAGED, RENAMED, PATCHED, COMMITTED
	FileRenamesJSON    string `json:"file_renames_json"`
	ContentPatchesJSON string `json:"content_patches_json"`
	CreatedAt          string `json:"created_at"`
}

// -----------------------------------------------------------------------------
// Database Lifecycle & Connection Management
// -----------------------------------------------------------------------------

// Open initializes or connects to a SQLite ledger database at dbPath.
// It applies WAL mode, enables foreign keys, and initializes/migrates the schema.
func Open(dbPath string) (*DB, error) {
	absPath, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, fmt.Errorf("resolving db path: %w", err)
	}

	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("creating db parent dir: %w", err)
	}

	dsn := fmt.Sprintf("%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", absPath)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("opening sqlite database: %w", err)
	}

	// Single-writer configuration for SQLite WAL stability
	conn.SetMaxOpenConns(1)

	db := &DB{
		path: absPath,
		sql:  conn,
	}

	if err := db.initSchema(); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("initializing schema: %w", err)
	}

	return db, nil
}

// Close closes the underlying SQLite database connection.
func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if db.sql == nil {
		return nil
	}
	err := db.sql.Close()
	db.sql = nil
	return err
}

// Path returns the absolute filesystem path to the database file.
func (db *DB) Path() string {
	return db.path
}

// initSchema applies PRAGMAs, validates the schema version, and creates tables.
func (db *DB) initSchema() error {
	// Enable WAL mode & synchronous = NORMAL
	if _, err := db.sql.Exec("PRAGMA journal_mode = WAL;"); err != nil {
		return fmt.Errorf("setting journal_mode WAL: %w", err)
	}
	if _, err := db.sql.Exec("PRAGMA synchronous = NORMAL;"); err != nil {
		return fmt.Errorf("setting synchronous NORMAL: %w", err)
	}
	if _, err := db.sql.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		return fmt.Errorf("setting foreign_keys ON: %w", err)
	}

	// Check if meta table exists
	var tableCount int
	err := db.sql.QueryRow(
		"SELECT count(*) FROM sqlite_master WHERE type='table' AND name='meta';",
	).Scan(&tableCount)
	if err != nil {
		return fmt.Errorf("checking meta table existence: %w", err)
	}

	var currentVersion string
	if tableCount > 0 {
		var val string
		err := db.sql.QueryRow("SELECT value FROM meta WHERE key = 'schema_version';").Scan(&val)
		if err == nil {
			currentVersion = val
		}
	}

	// If version mismatch, drop existing tables and re-create schema
	if currentVersion != "" && currentVersion != SchemaVersion {
		dropSQL := `
PRAGMA foreign_keys = OFF;
DROP TABLE IF EXISTS build_artifacts;
DROP TABLE IF EXISTS doc_metadata;
DROP TABLE IF EXISTS links;
DROP TABLE IF EXISTS mutation_journal;
DROP TABLE IF EXISTS files;
DROP TABLE IF EXISTS meta;
PRAGMA foreign_keys = ON;
`
		if _, err := db.sql.Exec(dropSQL); err != nil {
			return fmt.Errorf("dropping outdated tables: %w", err)
		}
	}

	// Execute full schema SQL
	if _, err := db.sql.Exec(schemaSQL); err != nil {
		return fmt.Errorf("executing schema ddl: %w", err)
	}

	// Record current schema version
	_, err = db.sql.Exec(
		"INSERT OR REPLACE INTO meta (key, value) VALUES ('schema_version', ?);",
		SchemaVersion,
	)
	if err != nil {
		return fmt.Errorf("writing schema_version: %w", err)
	}

	return nil
}

// -----------------------------------------------------------------------------
// Metadata (Key/Value) Operations
// -----------------------------------------------------------------------------

// GetMeta retrieves a value by key from the meta table.
func (db *DB) GetMeta(key string) (string, bool, error) {
	var val string
	err := db.sql.QueryRow("SELECT value FROM meta WHERE key = ?;", key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("getting meta key %q: %w", key, err)
	}
	return val, true, nil
}

// SetMeta inserts or updates a key-value pair in the meta table.
func (db *DB) SetMeta(key, value string) error {
	_, err := db.sql.Exec("INSERT OR REPLACE INTO meta (key, value) VALUES (?, ?);", key, value)
	if err != nil {
		return fmt.Errorf("setting meta key %q: %w", key, err)
	}
	return nil
}

// -----------------------------------------------------------------------------
// Stat-Cache Acceleration (vault.StatCache Implementation)
// -----------------------------------------------------------------------------

type statEntry struct {
	mtimeNs int64
	size    int64
	sha256  string
}

// MemoryStatCache holds an in-memory snapshot of file stat metadata,
// providing sub-microsecond cache verification for vault scanning.
type MemoryStatCache struct {
	mu      sync.RWMutex
	entries map[string]statEntry
}

// GetCachedSHA256 returns the cached SHA-256 hash if relPath matches mtimeNs and size.
// Satisfies the vault.StatCache interface.
func (c *MemoryStatCache) GetCachedSHA256(relPath string, mtimeNs int64, size int64) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.entries[relPath]
	if !ok {
		return "", false
	}
	if entry.mtimeNs == mtimeNs && entry.size == size {
		return entry.sha256, true
	}
	return "", false
}

// LoadStatCache loads all file stat records from SQLite in a single batch query,
// returning an in-memory cache that satisfies vault.StatCache.
func (db *DB) LoadStatCache() (*MemoryStatCache, error) {
	rows, err := db.sql.Query("SELECT rel_path, mtime_ns, size, sha256 FROM files;")
	if err != nil {
		return nil, fmt.Errorf("querying stat cache: %w", err)
	}
	defer rows.Close()

	cache := &MemoryStatCache{
		entries: make(map[string]statEntry),
	}

	for rows.Next() {
		var (
			relPath string
			mtimeNs int64
			size    int64
			sha256  string
		)
		if err := rows.Scan(&relPath, &mtimeNs, &size, &sha256); err != nil {
			return nil, fmt.Errorf("scanning stat cache row: %w", err)
		}
		cache.entries[relPath] = statEntry{
			mtimeNs: mtimeNs,
			size:    size,
			sha256:  sha256,
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating stat cache rows: %w", err)
	}

	return cache, nil
}

// -----------------------------------------------------------------------------
// File Registry Operations
// -----------------------------------------------------------------------------

// UpsertFilesBatch atomically inserts or updates a slice of file records.
func (db *DB) UpsertFilesBatch(records []FileRecord) error {
	if len(records) == 0 {
		return nil
	}

	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("beginning upsert files transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
INSERT INTO files (canonical_filename, stem, ext, rel_path, sha256, mtime, mtime_ns, size, is_media, is_secure)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(canonical_filename) DO UPDATE SET
    stem = excluded.stem,
    ext = excluded.ext,
    rel_path = excluded.rel_path,
    sha256 = excluded.sha256,
    mtime = excluded.mtime,
    mtime_ns = excluded.mtime_ns,
    size = excluded.size,
    is_media = excluded.is_media,
    is_secure = excluded.is_secure;
`)
	if err != nil {
		return fmt.Errorf("preparing upsert files statement: %w", err)
	}
	defer stmt.Close()

	for _, r := range records {
		mtimeFloat := float64(r.ModTime.UnixNano()) / 1e9
		isMedia := 0
		if r.IsMedia {
			isMedia = 1
		}
		isSecure := 0
		if r.IsSecure {
			isSecure = 1
		}

		_, err := stmt.Exec(
			r.CanonicalFilename,
			r.Stem,
			r.Ext,
			r.RelPath,
			r.SHA256,
			mtimeFloat,
			r.ModTimeNs,
			r.Size,
			isMedia,
			isSecure,
		)
		if err != nil {
			return fmt.Errorf("executing upsert file for %q: %w", r.RelPath, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing upsert files transaction: %w", err)
	}

	return nil
}

// GetAllFiles returns all tracked files indexed by their POSIX relative path.
func (db *DB) GetAllFiles() (map[string]FileRecord, error) {
	rows, err := db.sql.Query(`
SELECT id, canonical_filename, stem, ext, rel_path, sha256, mtime_ns, size, is_media, is_secure
FROM files;
`)
	if err != nil {
		return nil, fmt.Errorf("querying all files: %w", err)
	}
	defer rows.Close()

	files := make(map[string]FileRecord)
	for rows.Next() {
		var (
			r       FileRecord
			mtimeNs int64
			isMedia int
			isSec   int
		)
		err := rows.Scan(
			&r.ID,
			&r.CanonicalFilename,
			&r.Stem,
			&r.Ext,
			&r.RelPath,
			&r.SHA256,
			&mtimeNs,
			&r.Size,
			&isMedia,
			&isSec,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning file row: %w", err)
		}
		r.ModTimeNs = mtimeNs
		r.ModTime = time.Unix(0, mtimeNs)
		r.IsMedia = isMedia == 1
		r.IsSecure = isSec == 1

		files[r.RelPath] = r
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating file rows: %w", err)
	}

	return files, nil
}

// FilesSnapshot exports the current files table as a slice of vault.LedgerFile records
// ready for consumption by vault.ComputeDiff.
func (db *DB) FilesSnapshot() ([]vault.LedgerFile, error) {
	files, err := db.GetAllFiles()
	if err != nil {
		return nil, err
	}
	snapshot := make([]vault.LedgerFile, 0, len(files))
	for _, f := range files {
		snapshot = append(snapshot, vault.LedgerFile{
			RelPath:           f.RelPath,
			CanonicalFilename: f.CanonicalFilename,
			Stem:              f.Stem,
			Ext:               f.Ext,
			SHA256:            f.SHA256,
			IsMedia:           f.IsMedia,
			IsSecure:          f.IsSecure,
		})
	}
	return snapshot, nil
}

// GetFileByPath retrieves a file record by its relative POSIX path.
func (db *DB) GetFileByPath(relPath string) (*FileRecord, error) {
	row := db.sql.QueryRow(`
SELECT id, canonical_filename, stem, ext, rel_path, sha256, mtime_ns, size, is_media, is_secure
FROM files WHERE rel_path = ?;
`, relPath)

	var (
		r       FileRecord
		mtimeNs int64
		isMedia int
		isSec   int
	)
	err := row.Scan(
		&r.ID,
		&r.CanonicalFilename,
		&r.Stem,
		&r.Ext,
		&r.RelPath,
		&r.SHA256,
		&mtimeNs,
		&r.Size,
		&isMedia,
		&isSec,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying file by path %q: %w", relPath, err)
	}

	r.ModTimeNs = mtimeNs
	r.ModTime = time.Unix(0, mtimeNs)
	r.IsMedia = isMedia == 1
	r.IsSecure = isSec == 1
	return &r, nil
}

// GetFileByCanonical retrieves a file record by its canonical filename.
func (db *DB) GetFileByCanonical(canonicalFilename string) (*FileRecord, error) {
	row := db.sql.QueryRow(`
SELECT id, canonical_filename, stem, ext, rel_path, sha256, mtime_ns, size, is_media, is_secure
FROM files WHERE canonical_filename = ?;
`, canonicalFilename)

	var (
		r       FileRecord
		mtimeNs int64
		isMedia int
		isSec   int
	)
	err := row.Scan(
		&r.ID,
		&r.CanonicalFilename,
		&r.Stem,
		&r.Ext,
		&r.RelPath,
		&r.SHA256,
		&mtimeNs,
		&r.Size,
		&isMedia,
		&isSec,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying file by canonical %q: %w", canonicalFilename, err)
	}

	r.ModTimeNs = mtimeNs
	r.ModTime = time.Unix(0, mtimeNs)
	r.IsMedia = isMedia == 1
	r.IsSecure = isSec == 1
	return &r, nil
}

// GetFilesByHash retrieves all files sharing the specified SHA-256 digest.
func (db *DB) GetFilesByHash(sha256 string) ([]FileRecord, error) {
	rows, err := db.sql.Query(`
SELECT id, canonical_filename, stem, ext, rel_path, sha256, mtime_ns, size, is_media, is_secure
FROM files WHERE sha256 = ?;
`, sha256)
	if err != nil {
		return nil, fmt.Errorf("querying files by hash: %w", err)
	}
	defer rows.Close()

	var records []FileRecord
	for rows.Next() {
		var (
			r       FileRecord
			mtimeNs int64
			isMedia int
			isSec   int
		)
		if err := rows.Scan(
			&r.ID,
			&r.CanonicalFilename,
			&r.Stem,
			&r.Ext,
			&r.RelPath,
			&r.SHA256,
			&mtimeNs,
			&r.Size,
			&isMedia,
			&isSec,
		); err != nil {
			return nil, fmt.Errorf("scanning file record: %w", err)
		}
		r.ModTimeNs = mtimeNs
		r.ModTime = time.Unix(0, mtimeNs)
		r.IsMedia = isMedia == 1
		r.IsSecure = isSec == 1
		records = append(records, r)
	}

	return records, rows.Err()
}

// DeleteFilesByPathsBatch atomically removes multiple files by their relative paths.
func (db *DB) DeleteFilesByPathsBatch(relPaths []string) error {
	if len(relPaths) == 0 {
		return nil
	}

	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("beginning delete files transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare("DELETE FROM files WHERE rel_path = ?;")
	if err != nil {
		return fmt.Errorf("preparing delete file statement: %w", err)
	}
	defer stmt.Close()

	for _, p := range relPaths {
		if _, err := stmt.Exec(p); err != nil {
			return fmt.Errorf("executing delete file %q: %w", p, err)
		}
	}

	return tx.Commit()
}

// -----------------------------------------------------------------------------
// Link Graph Operations
// -----------------------------------------------------------------------------

// ReplaceLinksForSource atomically replaces all outbound links for a source document.
func (db *DB) ReplaceLinksForSource(sourceCanonical string, links []LinkRecord) error {
	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("beginning replace links transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec("DELETE FROM links WHERE source_canonical = ?;", sourceCanonical); err != nil {
		return fmt.Errorf("clearing existing links for %q: %w", sourceCanonical, err)
	}

	if len(links) > 0 {
		stmt, err := tx.Prepare(`
INSERT INTO links (source_canonical, target_canonical, target_rel_path, raw_target, line_number, start_char, end_char, is_image, is_broken)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);
`)
		if err != nil {
			return fmt.Errorf("preparing insert link statement: %w", err)
		}
		defer stmt.Close()

		for _, l := range links {
			isImg := 0
			if l.IsImage {
				isImg = 1
			}
			isBrk := 0
			if l.IsBroken {
				isBrk = 1
			}

			_, err := stmt.Exec(
				sourceCanonical,
				l.TargetCanonical,
				l.TargetRelPath,
				l.RawTarget,
				l.LineNumber,
				l.StartChar,
				l.EndChar,
				isImg,
				isBrk,
			)
			if err != nil {
				return fmt.Errorf("inserting link from %q to %q: %w", sourceCanonical, l.TargetCanonical, err)
			}
		}
	}

	return tx.Commit()
}

// ReplaceLinksBatch atomically replaces link records for multiple source documents in a single transaction.
func (db *DB) ReplaceLinksBatch(linksBySource map[string][]LinkRecord) error {
	if len(linksBySource) == 0 {
		return nil
	}

	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("beginning replace links batch transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	delStmt, err := tx.Prepare("DELETE FROM links WHERE source_canonical = ?;")
	if err != nil {
		return fmt.Errorf("preparing delete links statement: %w", err)
	}
	defer delStmt.Close()

	insStmt, err := tx.Prepare(`
INSERT INTO links (source_canonical, target_canonical, target_rel_path, raw_target, line_number, start_char, end_char, is_image, is_broken)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);
`)
	if err != nil {
		return fmt.Errorf("preparing insert link statement: %w", err)
	}
	defer insStmt.Close()

	for sourceCanonical, links := range linksBySource {
		if _, err := delStmt.Exec(sourceCanonical); err != nil {
			return fmt.Errorf("clearing links for %q: %w", sourceCanonical, err)
		}
		for _, l := range links {
			isImg := 0
			if l.IsImage {
				isImg = 1
			}
			isBrk := 0
			if l.IsBroken {
				isBrk = 1
			}
			if _, err := insStmt.Exec(
				sourceCanonical,
				l.TargetCanonical,
				l.TargetRelPath,
				l.RawTarget,
				l.LineNumber,
				l.StartChar,
				l.EndChar,
				isImg,
				isBrk,
			); err != nil {
				return fmt.Errorf("inserting link from %q to %q: %w", sourceCanonical, l.TargetCanonical, err)
			}
		}
	}

	return tx.Commit()
}

// GetInboundLinks retrieves all inbound links pointing to a target canonical filename.
// Utilizes idx_links_target for sub-millisecond lookup.
func (db *DB) GetInboundLinks(targetCanonical string) ([]LinkRecord, error) {
	rows, err := db.sql.Query(`
SELECT id, source_canonical, target_canonical, target_rel_path, raw_target, line_number, start_char, end_char, is_image, is_broken
FROM links WHERE target_canonical = ?;
`, targetCanonical)
	if err != nil {
		return nil, fmt.Errorf("querying inbound links for %q: %w", targetCanonical, err)
	}
	defer rows.Close()

	var records []LinkRecord
	for rows.Next() {
		var (
			l     LinkRecord
			isImg int
			isBrk int
		)
		err := rows.Scan(
			&l.ID,
			&l.SourceCanonical,
			&l.TargetCanonical,
			&l.TargetRelPath,
			&l.RawTarget,
			&l.LineNumber,
			&l.StartChar,
			&l.EndChar,
			&isImg,
			&isBrk,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning link row: %w", err)
		}
		l.IsImage = isImg == 1
		l.IsBroken = isBrk == 1
		records = append(records, l)
	}

	return records, rows.Err()
}

// GetBrokenLinks retrieves all recorded links marked as broken.
func (db *DB) GetBrokenLinks() ([]LinkRecord, error) {
	rows, err := db.sql.Query(`
SELECT id, source_canonical, target_canonical, target_rel_path, raw_target, line_number, start_char, end_char, is_image, is_broken
FROM links WHERE is_broken = 1;
`)
	if err != nil {
		return nil, fmt.Errorf("querying broken links: %w", err)
	}
	defer rows.Close()

	var records []LinkRecord
	for rows.Next() {
		var (
			l     LinkRecord
			isImg int
			isBrk int
		)
		err := rows.Scan(
			&l.ID,
			&l.SourceCanonical,
			&l.TargetCanonical,
			&l.TargetRelPath,
			&l.RawTarget,
			&l.LineNumber,
			&l.StartChar,
			&l.EndChar,
			&isImg,
			&isBrk,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning broken link row: %w", err)
		}
		l.IsImage = isImg == 1
		l.IsBroken = isBrk == 1
		records = append(records, l)
	}

	return records, rows.Err()
}

// -----------------------------------------------------------------------------
// Document Metadata Operations
// -----------------------------------------------------------------------------

// UpsertDocMetadata inserts or updates frontmatter metadata for a document.
func (db *DB) UpsertDocMetadata(meta DocMetadataRecord) error {
	kwBytes, err := json.Marshal(meta.Keywords)
	if err != nil {
		return fmt.Errorf("marshaling keywords: %w", err)
	}

	hasCites := 0
	if meta.HasCitations {
		hasCites = 1
	}

	_, err = db.sql.Exec(`
INSERT INTO doc_metadata (canonical_filename, title, date_edtf, keywords, has_citations)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(canonical_filename) DO UPDATE SET
    title = excluded.title,
    date_edtf = excluded.date_edtf,
    keywords = excluded.keywords,
    has_citations = excluded.has_citations;
`, meta.CanonicalFilename, meta.Title, meta.DateEDTF, string(kwBytes), hasCites)

	if err != nil {
		return fmt.Errorf("upserting doc metadata for %q: %w", meta.CanonicalFilename, err)
	}
	return nil
}

// GetDocMetadata retrieves parsed metadata for a note by its canonical filename.
func (db *DB) GetDocMetadata(canonicalFilename string) (*DocMetadataRecord, error) {
	row := db.sql.QueryRow(`
SELECT canonical_filename, title, date_edtf, keywords, has_citations
FROM doc_metadata WHERE canonical_filename = ?;
`, canonicalFilename)

	var (
		rec      DocMetadataRecord
		kwRaw    string
		hasCites int
	)
	err := row.Scan(&rec.CanonicalFilename, &rec.Title, &rec.DateEDTF, &kwRaw, &hasCites)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying doc metadata for %q: %w", canonicalFilename, err)
	}

	rec.HasCitations = hasCites == 1
	if kwRaw != "" {
		_ = json.Unmarshal([]byte(kwRaw), &rec.Keywords)
	}
	return &rec, nil
}

// -----------------------------------------------------------------------------
// Build Artifacts Operations
// -----------------------------------------------------------------------------

// GetBuildArtifact retrieves build artifact caching details.
func (db *DB) GetBuildArtifact(pipeline, relPath string) (*BuildArtifactRecord, error) {
	row := db.sql.QueryRow(`
SELECT id, pipeline, rel_path, src_sha256, global_deps_hash, artifact_type, built_at
FROM build_artifacts WHERE pipeline = ? AND rel_path = ?;
`, pipeline, relPath)

	var (
		rec     BuildArtifactRecord
		builtAt float64
	)
	err := row.Scan(
		&rec.ID,
		&rec.Pipeline,
		&rec.RelPath,
		&rec.SrcSHA256,
		&rec.GlobalDepsHash,
		&rec.ArtifactType,
		&builtAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying build artifact for %q: %w", relPath, err)
	}

	sec := int64(builtAt)
	nsec := int64((builtAt - float64(sec)) * 1e9)
	rec.BuiltAt = time.Unix(sec, nsec)
	return &rec, nil
}

// UpsertBuildArtifact records or updates a build artifact cache record.
func (db *DB) UpsertBuildArtifact(rec BuildArtifactRecord) error {
	builtAt := float64(rec.BuiltAt.UnixNano()) / 1e9
	_, err := db.sql.Exec(`
INSERT INTO build_artifacts (pipeline, rel_path, src_sha256, global_deps_hash, artifact_type, built_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(pipeline, rel_path) DO UPDATE SET
    src_sha256 = excluded.src_sha256,
    global_deps_hash = excluded.global_deps_hash,
    artifact_type = excluded.artifact_type,
    built_at = excluded.built_at;
`, rec.Pipeline, rec.RelPath, rec.SrcSHA256, rec.GlobalDepsHash, rec.ArtifactType, builtAt)

	if err != nil {
		return fmt.Errorf("upserting build artifact for %q: %w", rec.RelPath, err)
	}
	return nil
}

// DeleteArtifactsByPipeline invalidates build artifacts for an entire pipeline.
func (db *DB) DeleteArtifactsByPipeline(pipeline string) error {
	_, err := db.sql.Exec("DELETE FROM build_artifacts WHERE pipeline = ?;", pipeline)
	if err != nil {
		return fmt.Errorf("deleting build artifacts for pipeline %q: %w", pipeline, err)
	}
	return nil
}

// DeleteArtifactsByPathsBatch atomically purges obsolete build artifact records for a pipeline.
func (db *DB) DeleteArtifactsByPathsBatch(pipeline string, relPaths []string) error {
	if len(relPaths) == 0 {
		return nil
	}
	tx, err := db.sql.Begin()
	if err != nil {
		return fmt.Errorf("beginning delete artifacts transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare("DELETE FROM build_artifacts WHERE pipeline = ? AND rel_path = ?;")
	if err != nil {
		return fmt.Errorf("preparing delete artifact statement: %w", err)
	}
	defer stmt.Close()

	for _, p := range relPaths {
		if _, err := stmt.Exec(pipeline, p); err != nil {
			return fmt.Errorf("deleting build artifact %q for pipeline %q: %w", p, pipeline, err)
		}
	}
	return tx.Commit()
}

// GetAllBuildArtifacts retrieves all cached build artifacts for a specific pipeline.
func (db *DB) GetAllBuildArtifacts(pipeline string) (map[string]BuildArtifactRecord, error) {
	rows, err := db.sql.Query(`
SELECT id, pipeline, rel_path, src_sha256, global_deps_hash, artifact_type, built_at
FROM build_artifacts WHERE pipeline = ?;
`, pipeline)
	if err != nil {
		return nil, fmt.Errorf("querying build artifacts for %q: %w", pipeline, err)
	}
	defer rows.Close()

	artifacts := make(map[string]BuildArtifactRecord)
	for rows.Next() {
		var (
			rec     BuildArtifactRecord
			builtAt float64
		)
		if err := rows.Scan(
			&rec.ID,
			&rec.Pipeline,
			&rec.RelPath,
			&rec.SrcSHA256,
			&rec.GlobalDepsHash,
			&rec.ArtifactType,
			&builtAt,
		); err != nil {
			return nil, fmt.Errorf("scanning build artifact: %w", err)
		}
		rec.BuiltAt = time.Unix(0, int64(builtAt*1e9))
		artifacts[rec.RelPath] = rec
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return artifacts, nil
}

// -----------------------------------------------------------------------------
// Mutation Journal Operations (Crash Recovery)
// -----------------------------------------------------------------------------

// StageJournal creates a new mutation journal session in the STAGED state.
func (db *DB) StageJournal(sessionID, fileRenamesJSON, contentPatchesJSON string) (int64, error) {
	createdAt := time.Now().UTC().Format(time.RFC3339)
	res, err := db.sql.Exec(`
INSERT INTO mutation_journal (session_id, stage, file_renames_json, content_patches_json, created_at)
VALUES (?, 'STAGED', ?, ?, ?);
`, sessionID, fileRenamesJSON, contentPatchesJSON, createdAt)
	if err != nil {
		return 0, fmt.Errorf("staging mutation journal: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("getting journal last insert id: %w", err)
	}
	return id, nil
}

// UpdateJournalStage transitions a journal session to a new stage (e.g., RENAMED, PATCHED, COMMITTED).
func (db *DB) UpdateJournalStage(id int64, stage string) error {
	validStages := map[string]struct{}{
		"STAGED":    {},
		"RENAMED":   {},
		"PATCHED":   {},
		"COMMITTED": {},
	}
	if _, ok := validStages[strings.ToUpper(stage)]; !ok {
		return fmt.Errorf("invalid journal stage %q", stage)
	}

	_, err := db.sql.Exec(
		"UPDATE mutation_journal SET stage = ? WHERE id = ?;",
		strings.ToUpper(stage),
		id,
	)
	if err != nil {
		return fmt.Errorf("updating journal stage: %w", err)
	}
	return nil
}

// GetUncommittedJournal retrieves the latest mutation journal session that was not COMMITTED,
// signaling that a crash occurred during an earlier normalization or healing run.
func (db *DB) GetUncommittedJournal() (*JournalRecord, error) {
	row := db.sql.QueryRow(`
SELECT id, session_id, stage, file_renames_json, content_patches_json, created_at
FROM mutation_journal
WHERE stage != 'COMMITTED'
ORDER BY id DESC LIMIT 1;
`)

	var r JournalRecord
	err := row.Scan(&r.ID, &r.SessionID, &r.Stage, &r.FileRenamesJSON, &r.ContentPatchesJSON, &r.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("querying uncommitted journal: %w", err)
	}
	return &r, nil
}

// ClearCommittedJournals prunes successfully committed journal entries.
func (db *DB) ClearCommittedJournals() error {
	_, err := db.sql.Exec("DELETE FROM mutation_journal WHERE stage = 'COMMITTED';")
	if err != nil {
		return fmt.Errorf("clearing committed journals: %w", err)
	}
	return nil
}
