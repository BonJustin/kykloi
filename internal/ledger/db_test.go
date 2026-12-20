package ledger_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/BonJustin/kykloi/internal/ledger"
)

func setupTestDB(t *testing.T) *ledger.DB {
	t.Helper()
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, ".kykloi", "ledger.db")

	db, err := ledger.Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open test ledger db: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Close()
	})

	return db
}

func TestDBSchemaAndMeta(t *testing.T) {
	db := setupTestDB(t)

	val, ok, err := db.GetMeta("schema_version")
	if err != nil {
		t.Fatalf("GetMeta failed: %v", err)
	}
	if !ok || val != ledger.SchemaVersion {
		t.Errorf("expected schema_version %s, got %s (ok=%v)", ledger.SchemaVersion, val, ok)
	}

	if err := db.SetMeta("test_key", "test_val"); err != nil {
		t.Fatalf("SetMeta failed: %v", err)
	}

	val, ok, err = db.GetMeta("test_key")
	if err != nil {
		t.Fatalf("GetMeta test_key failed: %v", err)
	}
	if !ok || val != "test_val" {
		t.Errorf("expected test_val, got %s", val)
	}
}

func TestFilesAndStatCache(t *testing.T) {
	db := setupTestDB(t)

	now := time.Now().Truncate(time.Microsecond)
	records := []ledger.FileRecord{
		{
			CanonicalFilename: "doc-1.md",
			Stem:              "doc-1",
			Ext:               ".md",
			RelPath:           "notes/doc-1.md",
			SHA256:            "abcdef1234567890",
			ModTime:           now,
			ModTimeNs:         now.UnixNano(),
			Size:              1024,
			IsMedia:           false,
			IsSecure:          false,
		},
		{
			CanonicalFilename: "diagram.png",
			Stem:              "diagram",
			Ext:               ".png",
			RelPath:           "media/diagram.png",
			SHA256:            "1122334455667788",
			ModTime:           now,
			ModTimeNs:         now.UnixNano(),
			Size:              2048,
			IsMedia:           true,
			IsSecure:          false,
		},
	}

	if err := db.UpsertFilesBatch(records); err != nil {
		t.Fatalf("UpsertFilesBatch failed: %v", err)
	}

	// Verify GetAllFiles
	files, err := db.GetAllFiles()
	if err != nil {
		t.Fatalf("GetAllFiles failed: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(files))
	}

	doc1, ok := files["notes/doc-1.md"]
	if !ok {
		t.Fatalf("expected notes/doc-1.md to exist in map")
	}
	if doc1.CanonicalFilename != "doc-1.md" || doc1.SHA256 != "abcdef1234567890" {
		t.Errorf("unexpected doc1 data: %+v", doc1)
	}

	// Verify FilesSnapshot for vault.ComputeDiff
	snapshot, err := db.FilesSnapshot()
	if err != nil {
		t.Fatalf("FilesSnapshot failed: %v", err)
	}
	if len(snapshot) != 2 {
		t.Fatalf("expected 2 ledger files in snapshot, got %d", len(snapshot))
	}

	// Verify GetFileByPath
	byPath, err := db.GetFileByPath("media/diagram.png")
	if err != nil || byPath == nil {
		t.Fatalf("GetFileByPath failed: %v", err)
	}
	if !byPath.IsMedia {
		t.Errorf("expected diagram.png to be media")
	}

	// Verify StatCache
	cache, err := db.LoadStatCache()
	if err != nil {
		t.Fatalf("LoadStatCache failed: %v", err)
	}

	hash, hit := cache.GetCachedSHA256("notes/doc-1.md", now.UnixNano(), 1024)
	if !hit || hash != "abcdef1234567890" {
		t.Errorf("expected stat cache hit with hash abcdef1234567890, got hit=%v hash=%q", hit, hash)
	}

	// Miss on modified mtime
	_, hit = cache.GetCachedSHA256("notes/doc-1.md", now.UnixNano()+100, 1024)
	if hit {
		t.Errorf("expected cache miss on modified mtime")
	}

	// Miss on modified size
	_, hit = cache.GetCachedSHA256("notes/doc-1.md", now.UnixNano(), 2048)
	if hit {
		t.Errorf("expected cache miss on modified size")
	}

	// Miss on unknown path
	_, hit = cache.GetCachedSHA256("unknown/file.md", now.UnixNano(), 1024)
	if hit {
		t.Errorf("expected cache miss on unknown file")
	}

	// Delete batch
	if err := db.DeleteFilesByPathsBatch([]string{"media/diagram.png"}); err != nil {
		t.Fatalf("DeleteFilesByPathsBatch failed: %v", err)
	}

	afterDelete, err := db.GetAllFiles()
	if err != nil {
		t.Fatalf("GetAllFiles after delete failed: %v", err)
	}
	if len(afterDelete) != 1 {
		t.Fatalf("expected 1 file after delete, got %d", len(afterDelete))
	}
}

func TestLinksAndInboundQueries(t *testing.T) {
	db := setupTestDB(t)

	// Note: links table has foreign key referencing files(canonical_filename)
	fileRecs := []ledger.FileRecord{
		{
			CanonicalFilename: "source.md",
			Stem:              "source",
			Ext:               ".md",
			RelPath:           "notes/source.md",
			SHA256:            "hash-src",
			ModTime:           time.Now(),
			ModTimeNs:         time.Now().UnixNano(),
			Size:              500,
		},
		{
			CanonicalFilename: "target.md",
			Stem:              "target",
			Ext:               ".md",
			RelPath:           "notes/target.md",
			SHA256:            "hash-dst",
			ModTime:           time.Now(),
			ModTimeNs:         time.Now().UnixNano(),
			Size:              500,
		},
	}
	if err := db.UpsertFilesBatch(fileRecs); err != nil {
		t.Fatalf("UpsertFilesBatch failed: %v", err)
	}

	links := []ledger.LinkRecord{
		{
			SourceCanonical: "source.md",
			TargetCanonical: "target.md",
			TargetRelPath:   "notes/target.md",
			RawTarget:       "target.md",
			LineNumber:      10,
			StartChar:       50,
			EndChar:         65,
			IsImage:         false,
			IsBroken:        false,
		},
		{
			SourceCanonical: "source.md",
			TargetCanonical: "missing.md",
			TargetRelPath:   "",
			RawTarget:       "missing.md",
			LineNumber:      15,
			StartChar:       80,
			EndChar:         95,
			IsImage:         false,
			IsBroken:        true,
		},
	}

	if err := db.ReplaceLinksForSource("source.md", links); err != nil {
		t.Fatalf("ReplaceLinksForSource failed: %v", err)
	}

	// Check Inbound links for target.md
	inbound, err := db.GetInboundLinks("target.md")
	if err != nil {
		t.Fatalf("GetInboundLinks failed: %v", err)
	}
	if len(inbound) != 1 {
		t.Fatalf("expected 1 inbound link, got %d", len(inbound))
	}
	if inbound[0].SourceCanonical != "source.md" {
		t.Errorf("expected source.md, got %s", inbound[0].SourceCanonical)
	}

	// Check broken links
	broken, err := db.GetBrokenLinks()
	if err != nil {
		t.Fatalf("GetBrokenLinks failed: %v", err)
	}
	if len(broken) != 1 || broken[0].TargetCanonical != "missing.md" {
		t.Fatalf("expected 1 broken link to missing.md, got %+v", broken)
	}
}

func TestDocMetadataAndArtifacts(t *testing.T) {
	db := setupTestDB(t)

	// Insert parent file record for foreign key constraint
	fileRec := ledger.FileRecord{
		CanonicalFilename: "meta-doc.md",
		Stem:              "meta-doc",
		Ext:               ".md",
		RelPath:           "notes/meta-doc.md",
		SHA256:            "hash1",
		ModTime:           time.Now(),
		ModTimeNs:         time.Now().UnixNano(),
		Size:              300,
	}
	if err := db.UpsertFilesBatch([]ledger.FileRecord{fileRec}); err != nil {
		t.Fatalf("UpsertFilesBatch failed: %v", err)
	}

	docMeta := ledger.DocMetadataRecord{
		CanonicalFilename: "meta-doc.md",
		Title:             "Sample Note",
		DateEDTF:          "2026-12-18",
		Keywords:          []string{"go", "sqlite", "kykloi"},
		HasCitations:      true,
	}
	if err := db.UpsertDocMetadata(docMeta); err != nil {
		t.Fatalf("UpsertDocMetadata failed: %v", err)
	}

	readMeta, err := db.GetDocMetadata("meta-doc.md")
	if err != nil || readMeta == nil {
		t.Fatalf("GetDocMetadata failed: %v", err)
	}
	if readMeta.Title != "Sample Note" || len(readMeta.Keywords) != 3 || !readMeta.HasCitations {
		t.Errorf("unexpected doc metadata: %+v", readMeta)
	}

	// Test Build Artifacts
	art := ledger.BuildArtifactRecord{
		Pipeline:       "html",
		RelPath:        "dist/notes/meta-doc.html",
		SrcSHA256:      "hash1",
		GlobalDepsHash: "deps123",
		ArtifactType:   "html_page",
		BuiltAt:        time.Now(),
	}
	if err := db.UpsertBuildArtifact(art); err != nil {
		t.Fatalf("UpsertBuildArtifact failed: %v", err)
	}

	readArt, err := db.GetBuildArtifact("html", "dist/notes/meta-doc.html")
	if err != nil || readArt == nil {
		t.Fatalf("GetBuildArtifact failed: %v", err)
	}
	if readArt.ArtifactType != "html_page" || readArt.SrcSHA256 != "hash1" {
		t.Errorf("unexpected artifact: %+v", readArt)
	}
}

func TestMutationJournal(t *testing.T) {
	db := setupTestDB(t)

	id, err := db.StageJournal("session-123", `[{"src":"a.md","dst":"b.md"}]`, `[{"patch":"x"}]`)
	if err != nil {
		t.Fatalf("StageJournal failed: %v", err)
	}

	uncommitted, err := db.GetUncommittedJournal()
	if err != nil || uncommitted == nil {
		t.Fatalf("GetUncommittedJournal failed: %v", err)
	}
	if uncommitted.SessionID != "session-123" || uncommitted.Stage != "STAGED" {
		t.Errorf("unexpected uncommitted journal: %+v", uncommitted)
	}

	// Transition to RENAMED
	if err := db.UpdateJournalStage(id, "RENAMED"); err != nil {
		t.Fatalf("UpdateJournalStage RENAMED failed: %v", err)
	}
	uncommitted, _ = db.GetUncommittedJournal()
	if uncommitted.Stage != "RENAMED" {
		t.Errorf("expected stage RENAMED, got %s", uncommitted.Stage)
	}

	// Transition to COMMITTED
	if err := db.UpdateJournalStage(id, "COMMITTED"); err != nil {
		t.Fatalf("UpdateJournalStage COMMITTED failed: %v", err)
	}

	// No more uncommitted journals
	uncommitted, err = db.GetUncommittedJournal()
	if err != nil {
		t.Fatalf("GetUncommittedJournal failed: %v", err)
	}
	if uncommitted != nil {
		t.Errorf("expected nil uncommitted journal, got %+v", uncommitted)
	}

	// Clear committed
	if err := db.ClearCommittedJournals(); err != nil {
		t.Fatalf("ClearCommittedJournals failed: %v", err)
	}
}

func TestReplaceLinksBatch(t *testing.T) {
	db := setupTestDB(t)

	// Insert parent file records for foreign key constraints
	fileRecs := []ledger.FileRecord{
		{
			CanonicalFilename: "doc-a.md",
			Stem:              "doc-a",
			Ext:               ".md",
			RelPath:           "notes/doc-a.md",
			SHA256:            "hash-a",
			ModTime:           time.Now(),
			ModTimeNs:         time.Now().UnixNano(),
			Size:              100,
		},
		{
			CanonicalFilename: "doc-b.md",
			Stem:              "doc-b",
			Ext:               ".md",
			RelPath:           "notes/doc-b.md",
			SHA256:            "hash-b",
			ModTime:           time.Now(),
			ModTimeNs:         time.Now().UnixNano(),
			Size:              200,
		},
		{
			CanonicalFilename: "target.md",
			Stem:              "target",
			Ext:               ".md",
			RelPath:           "notes/target.md",
			SHA256:            "hash-t",
			ModTime:           time.Now(),
			ModTimeNs:         time.Now().UnixNano(),
			Size:              150,
		},
	}
	if err := db.UpsertFilesBatch(fileRecs); err != nil {
		t.Fatalf("UpsertFilesBatch failed: %v", err)
	}

	batch := map[string][]ledger.LinkRecord{
		"doc-a.md": {
			{
				SourceCanonical: "doc-a.md",
				TargetCanonical: "target.md",
				TargetRelPath:   "notes/target.md",
				RawTarget:       "target.md",
				LineNumber:      5,
				StartChar:       10,
				EndChar:         25,
			},
		},
		"doc-b.md": {
			{
				SourceCanonical: "doc-b.md",
				TargetCanonical: "target.md",
				TargetRelPath:   "notes/target.md",
				RawTarget:       "target.md",
				LineNumber:      8,
				StartChar:       30,
				EndChar:         45,
			},
			{
				SourceCanonical: "doc-b.md",
				TargetCanonical: "missing.md",
				TargetRelPath:   "",
				RawTarget:       "missing.md",
				LineNumber:      12,
				StartChar:       60,
				EndChar:         75,
				IsBroken:        true,
			},
		},
	}

	if err := db.ReplaceLinksBatch(batch); err != nil {
		t.Fatalf("ReplaceLinksBatch failed: %v", err)
	}

	inbound, err := db.GetInboundLinks("target.md")
	if err != nil {
		t.Fatalf("GetInboundLinks failed: %v", err)
	}
	if len(inbound) != 2 {
		t.Fatalf("expected 2 inbound links to target.md, got %d", len(inbound))
	}

	broken, err := db.GetBrokenLinks()
	if err != nil {
		t.Fatalf("GetBrokenLinks failed: %v", err)
	}
	if len(broken) != 1 || broken[0].TargetCanonical != "missing.md" {
		t.Fatalf("expected 1 broken link, got %+v", broken)
	}
}

func TestDeleteArtifactsByPathsBatch(t *testing.T) {
	db := setupTestDB(t)

	arts := []ledger.BuildArtifactRecord{
		{
			Pipeline:     "html",
			RelPath:      "notes/one.html",
			SrcSHA256:    "h1",
			ArtifactType: "html",
			BuiltAt:      time.Now(),
		},
		{
			Pipeline:     "html",
			RelPath:      "notes/two.html",
			SrcSHA256:    "h2",
			ArtifactType: "html",
			BuiltAt:      time.Now(),
		},
		{
			Pipeline:     "html",
			RelPath:      "notes/three.html",
			SrcSHA256:    "h3",
			ArtifactType: "html",
			BuiltAt:      time.Now(),
		},
	}
	for _, a := range arts {
		if err := db.UpsertBuildArtifact(a); err != nil {
			t.Fatalf("UpsertBuildArtifact failed: %v", err)
		}
	}

	all, err := db.GetAllBuildArtifacts("html")
	if err != nil || len(all) != 3 {
		t.Fatalf("expected 3 artifacts, got %d (err: %v)", len(all), err)
	}

	if err := db.DeleteArtifactsByPathsBatch("html", []string{"notes/one.html", "notes/three.html"}); err != nil {
		t.Fatalf("DeleteArtifactsByPathsBatch failed: %v", err)
	}

	remaining, err := db.GetAllBuildArtifacts("html")
	if err != nil || len(remaining) != 1 {
		t.Fatalf("expected 1 artifact remaining, got %d", len(remaining))
	}
	if _, ok := remaining["notes/two.html"]; !ok {
		t.Errorf("expected notes/two.html to remain, got %+v", remaining)
	}
}
