package vault

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// mockStatCache implements StatCache for testing cache hits and misses.
type mockStatCache struct {
	cachedHashes map[string]string // relPath -> sha256
}

func (m *mockStatCache) GetCachedSHA256(relPath string, mtimeNs int64, size int64) (string, bool) {
	if hash, ok := m.cachedHashes[relPath]; ok {
		return hash, true
	}
	return "", false
}

func TestScanVault(t *testing.T) {
	t.Run("Non-existent directory returns empty result without error", func(t *testing.T) {
		result, err := ScanVault("/path/that/does/not/exist", nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result.Files) != 0 {
			t.Errorf("expected 0 files, got %d", len(result.Files))
		}
	})

	t.Run("Classifies markdown vs media and computes canonical stems", func(t *testing.T) {
		tempDir := t.TempDir()

		// Create test files
		noteContent := []byte("# Hello World")
		imageContent := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

		writeFile(t, tempDir, "20261214064909-My First Note.md", noteContent)
		writeFile(t, tempDir, "media/Diagram One.png", imageContent)

		result, err := ScanVault(tempDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		if len(result.Files) != 2 {
			t.Fatalf("expected 2 files, got %d", len(result.Files))
		}

		// 1. Verify Note
		noteRecord, ok := result.FilesByPath["20261214064909-My First Note.md"]
		if !ok {
			t.Fatalf("note record not found in files_by_path")
		}
		if noteRecord.IsMedia {
			t.Errorf("expected .md to have IsMedia = false")
		}
		if noteRecord.Ext != ".md" {
			t.Errorf("expected Ext = .md, got %q", noteRecord.Ext)
		}
		if noteRecord.Stem != "20261214064909-My First Note" {
			t.Errorf("unexpected stem: %q", noteRecord.Stem)
		}
		// SlugifyStem should sanitize spaces to hyphens and lowercase
		if noteRecord.CanonicalFilename != "20261214064909-my-first-note.md" {
			t.Errorf("unexpected canonical filename: %q", noteRecord.CanonicalFilename)
		}

		expectedNoteHash := sha256Hex(noteContent)
		if noteRecord.SHA256 != expectedNoteHash {
			t.Errorf("SHA256 = %q; want %q", noteRecord.SHA256, expectedNoteHash)
		}

		// 2. Verify Media
		mediaRecord, ok := result.FilesByPath["media/Diagram One.png"]
		if !ok {
			t.Fatalf("media record not found in files_by_path")
		}
		if !mediaRecord.IsMedia {
			t.Errorf("expected .png to have IsMedia = true")
		}
		if mediaRecord.CanonicalFilename != "diagram-one.png" {
			t.Errorf("unexpected canonical filename: %q", mediaRecord.CanonicalFilename)
		}
	})

	t.Run("Prunes junk and hidden editor directories", func(t *testing.T) {
		tempDir := t.TempDir()

		// Valid note
		writeFile(t, tempDir, "valid-note.md", []byte("# Valid"))

		// Junk directories from Obsidian, Git, Logseq, VS Code, etc.
		writeFile(t, tempDir, ".obsidian/workspace.json", []byte("{}"))
		writeFile(t, tempDir, ".obsidian/plugins/custom/main.js", []byte("code"))
		writeFile(t, tempDir, ".git/config", []byte("[core]"))
		writeFile(t, tempDir, ".trash/deleted-note.md", []byte("trash"))
		writeFile(t, tempDir, "logseq/pages/journal.md", []byte("logseq"))
		writeFile(t, tempDir, ".zettlr/config.json", []byte("{}"))
		writeFile(t, tempDir, ".vscode/settings.json", []byte("{}"))
		writeFile(t, tempDir, ".idea/workspace.xml", []byte("<xml/>"))
		writeFile(t, tempDir, ".custom_hidden/hidden.md", []byte("hidden"))

		result, err := ScanVault(tempDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		if len(result.Files) != 1 {
			t.Fatalf("expected only 1 valid file, got %d", len(result.Files))
		}
		if result.Files[0].RelPath != "valid-note.md" {
			t.Errorf("expected 'valid-note.md', got %q", result.Files[0].RelPath)
		}
	})

	t.Run("Filters junk files and OS artifacts", func(t *testing.T) {
		tempDir := t.TempDir()

		// Valid file
		writeFile(t, tempDir, "note.md", []byte("# Note"))

		// Junk files
		writeFile(t, tempDir, ".DS_Store", []byte("junk"))
		writeFile(t, tempDir, "sub/.DS_Store", []byte("junk"))
		writeFile(t, tempDir, "thumbs.db", []byte("junk"))
		writeFile(t, tempDir, "desktop.ini", []byte("junk"))
		writeFile(t, tempDir, "folder.ztr-directory", []byte("junk"))
		writeFile(t, tempDir, ".gitkeep", []byte(""))

		result, err := ScanVault(tempDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		if len(result.Files) != 1 {
			t.Fatalf("expected only 1 valid file, got %d", len(result.Files))
		}
		if result.Files[0].RelPath != "note.md" {
			t.Errorf("expected 'note.md', got %q", result.Files[0].RelPath)
		}
	})

	t.Run("Suppresses symlinks for both files and directories", func(t *testing.T) {
		tempDir := t.TempDir()

		targetFile := filepath.Join(tempDir, "real-note.md")
		if err := os.WriteFile(targetFile, []byte("# Real Note"), 0o644); err != nil {
			t.Fatal(err)
		}

		// Symlinked file
		symlinkFile := filepath.Join(tempDir, "symlink-note.md")
		if err := os.Symlink(targetFile, symlinkFile); err != nil {
			t.Skipf("symlinks not supported on this filesystem: %v", err)
		}

		// Symlinked directory
		realSubDir := filepath.Join(tempDir, "real-sub")
		if err := os.MkdirAll(realSubDir, 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, realSubDir, "sub-note.md", []byte("# Sub Note"))

		symlinkDir := filepath.Join(tempDir, "symlink-dir")
		if err := os.Symlink(realSubDir, symlinkDir); err != nil {
			t.Skipf("symlinks not supported on this filesystem: %v", err)
		}

		result, err := ScanVault(tempDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		// Should catalog real-note.md and real-sub/sub-note.md, but NOT symlink-note.md or symlink-dir/*
		for _, f := range result.Files {
			if f.RelPath == "symlink-note.md" {
				t.Errorf("symlinked file %q was unexpectedly cataloged", f.RelPath)
			}
			if f.RelPath == "symlink-dir/sub-note.md" {
				t.Errorf("file inside symlinked directory %q was unexpectedly cataloged", f.RelPath)
			}
		}

		if len(result.Files) != 2 {
			t.Errorf("expected 2 files, got %d", len(result.Files))
		}
	})

	t.Run("Identifies secure paths", func(t *testing.T) {
		tempDir := t.TempDir()

		writeFile(t, tempDir, "public-note.md", []byte("public"))
		writeFile(t, tempDir, "secure/secret-note.md", []byte("secret"))
		writeFile(t, tempDir, "archive/secure/vault-entry.md", []byte("deep secret"))
		writeFile(t, tempDir, "not-secure-suffix/note.md", []byte("not secure"))

		result, err := ScanVault(tempDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		cases := map[string]bool{
			"public-note.md":                false,
			"secure/secret-note.md":         true,
			"archive/secure/vault-entry.md": true,
			"not-secure-suffix/note.md":     false,
		}

		for relPath, wantSecure := range cases {
			rec, ok := result.FilesByPath[relPath]
			if !ok {
				t.Errorf("missing record for %q", relPath)
				continue
			}
			if rec.IsSecure != wantSecure {
				t.Errorf("file %q: IsSecure = %v; want %v", relPath, rec.IsSecure, wantSecure)
			}
		}
	})

	t.Run("StatCache hit bypasses disk hash and increments metrics", func(t *testing.T) {
		tempDir := t.TempDir()

		contentA := []byte("Content for file A")
		contentB := []byte("Content for file B")

		writeFile(t, tempDir, "file-a.md", contentA)
		writeFile(t, tempDir, "file-b.md", contentB)

		// Pre-populate mock cache for file-a only
		cachedHashA := "cached-sha256-for-a"
		cache := &mockStatCache{
			cachedHashes: map[string]string{
				"file-a.md": cachedHashA,
			},
		}

		result, err := ScanVault(tempDir, cache)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		if result.CacheHits != 1 {
			t.Errorf("CacheHits = %d; want 1", result.CacheHits)
		}
		if result.CacheMisses != 1 {
			t.Errorf("CacheMisses = %d; want 1", result.CacheMisses)
		}

		// File A must use cached hash
		recA := result.FilesByPath["file-a.md"]
		if !recA.IsCacheHit {
			t.Errorf("file-a: expected IsCacheHit = true")
		}
		if recA.SHA256 != cachedHashA {
			t.Errorf("file-a SHA256 = %q; want cached %q", recA.SHA256, cachedHashA)
		}

		// File B must compute real hash from disk
		recB := result.FilesByPath["file-b.md"]
		if recB.IsCacheHit {
			t.Errorf("file-b: expected IsCacheHit = false")
		}
		if recB.SHA256 != sha256Hex(contentB) {
			t.Errorf("file-b SHA256 = %q; want %q", recB.SHA256, sha256Hex(contentB))
		}
	})
}

// Helper to write file creating parent directories as needed
func writeFile(t *testing.T, baseDir, relPath string, data []byte) {
	t.Helper()
	fullPath := filepath.Join(baseDir, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatalf("failed to create directory for %s: %v", relPath, err)
	}
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		t.Fatalf("failed to write %s: %v", relPath, err)
	}
}

func sha256Hex(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}
