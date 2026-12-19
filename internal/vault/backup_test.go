package vault_test

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BonJustin/wyrdgewin/internal/vault"
)

func TestCreateBackup_Success(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	outputDir := filepath.Join(tmpDir, "backups")

	if err := os.MkdirAll(filepath.Join(contentDir, "notes"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(contentDir, "media"), 0755); err != nil {
		t.Fatal(err)
	}

	files := map[string]string{
		"root-note.md":            "# Root Note\nContent here.",
		"notes/sub-note.md":       "# Sub Note\nMore text.",
		"media/diagram.svg":       "<svg></svg>",
		"notes/20261214-alpha.md": "# Alpha\nAlpha body.",
	}

	for rel, content := range files {
		fullPath := filepath.Join(contentDir, rel)
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	archiveName := "test-backup.zip"
	res, err := vault.CreateBackup(contentDir, outputDir, archiveName)
	if err != nil {
		t.Fatalf("CreateBackup failed: %v", err)
	}

	if res.FileCount != 4 {
		t.Errorf("expected 4 files, got %d", res.FileCount)
	}
	if res.ZipPath != filepath.Join(outputDir, archiveName) {
		t.Errorf("unexpected ZipPath: %s", res.ZipPath)
	}
	if res.SHA256Path != filepath.Join(outputDir, archiveName+".sha256") {
		t.Errorf("unexpected SHA256Path: %s", res.SHA256Path)
	}

	// Verify SHA-256 sidecar matches computed hash of the zip file
	zipBytes, err := os.ReadFile(res.ZipPath)
	if err != nil {
		t.Fatalf("reading created zip: %v", err)
	}
	hasher := sha256.New()
	hasher.Write(zipBytes)
	actualHash := hex.EncodeToString(hasher.Sum(nil))

	if actualHash != res.SHA256 {
		t.Errorf("actual hash %q does not match result hash %q", actualHash, res.SHA256)
	}

	sidecarBytes, err := os.ReadFile(res.SHA256Path)
	if err != nil {
		t.Fatalf("reading sidecar: %v", err)
	}
	expectedSidecar := actualHash + "  " + archiveName + "\n"
	if string(sidecarBytes) != expectedSidecar {
		t.Errorf("expected sidecar %q, got %q", expectedSidecar, string(sidecarBytes))
	}

	// Verify ZIP archive contents and deterministic ordering
	zr, err := zip.OpenReader(res.ZipPath)
	if err != nil {
		t.Fatalf("opening created zip: %v", err)
	}
	defer zr.Close()

	if len(zr.File) != 4 {
		t.Fatalf("expected 4 files in zip, got %d", len(zr.File))
	}

	expectedOrder := []string{
		"media/diagram.svg",
		"notes/20261214-alpha.md",
		"notes/sub-note.md",
		"root-note.md",
	}

	for i, f := range zr.File {
		if f.Name != expectedOrder[i] {
			t.Errorf("index %d: expected name %q, got %q", i, expectedOrder[i], f.Name)
		}

		// Verify 0644 permissions
		if f.Mode().Perm() != 0644 {
			t.Errorf("file %s: expected permissions 0644, got %o", f.Name, f.Mode().Perm())
		}

		// Verify contents
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("opening zip entry %s: %v", f.Name, err)
		}
		entryContent, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("reading zip entry %s: %v", f.Name, err)
		}

		expectedContent := files[f.Name]
		if string(entryContent) != expectedContent {
			t.Errorf("file %s: expected content %q, got %q", f.Name, expectedContent, string(entryContent))
		}
	}
}

func TestCreateBackup_JunkFiltering(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	outputDir := filepath.Join(tmpDir, "backups")

	// Create valid file
	if err := os.MkdirAll(contentDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(contentDir, "valid.md"), []byte("valid"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create junk directories and files
	junkDirs := []string{".obsidian", ".trash", ".git", ".vscode"}
	for _, jd := range junkDirs {
		d := filepath.Join(contentDir, jd)
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "hidden.json"), []byte("{}"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	junkFiles := []string{".DS_Store", "desktop.ini", "thumbs.db", ".gitkeep"}
	for _, jf := range junkFiles {
		if err := os.WriteFile(filepath.Join(contentDir, jf), []byte("junk"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	res, err := vault.CreateBackup(contentDir, outputDir, "junk-test.zip")
	if err != nil {
		t.Fatalf("CreateBackup failed: %v", err)
	}

	if res.FileCount != 1 {
		t.Errorf("expected only 1 valid file, got %d", res.FileCount)
	}

	zr, err := zip.OpenReader(res.ZipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()

	if len(zr.File) != 1 || zr.File[0].Name != "valid.md" {
		t.Fatalf("unexpected files in zip: %v", zr.File)
	}
}

func TestCreateBackup_SymlinksPruned(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	outputDir := filepath.Join(tmpDir, "backups")

	if err := os.MkdirAll(contentDir, 0755); err != nil {
		t.Fatal(err)
	}

	targetFile := filepath.Join(tmpDir, "external-target.txt")
	if err := os.WriteFile(targetFile, []byte("target"), 0644); err != nil {
		t.Fatal(err)
	}

	// Regular file in vault
	if err := os.WriteFile(filepath.Join(contentDir, "regular.md"), []byte("regular"), 0644); err != nil {
		t.Fatal(err)
	}

	// Symlink to file
	symlinkPath := filepath.Join(contentDir, "symlink-to-target.txt")
	if err := os.Symlink(targetFile, symlinkPath); err != nil {
		t.Skip("symlinks not supported on this host filesystem")
	}

	// Symlink to external directory
	symlinkDir := filepath.Join(contentDir, "symlink-dir")
	_ = os.Symlink(tmpDir, symlinkDir)

	res, err := vault.CreateBackup(contentDir, outputDir, "symlink-test.zip")
	if err != nil {
		t.Fatalf("CreateBackup failed: %v", err)
	}

	if res.FileCount != 1 {
		t.Errorf("expected 1 file (symlink excluded), got %d", res.FileCount)
	}
}

func TestCreateBackup_BoundaryGuard(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	// Output directory inside content directory
	outputDir := filepath.Join(contentDir, "backups")

	if err := os.MkdirAll(contentDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(contentDir, "note.md"), []byte("note"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := vault.CreateBackup(contentDir, outputDir, "boundary-test.zip")
	if err != nil {
		t.Fatalf("CreateBackup failed: %v", err)
	}

	if res.FileCount != 1 {
		t.Errorf("expected 1 file, got %d", res.FileCount)
	}

	zr, err := zip.OpenReader(res.ZipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()

	for _, f := range zr.File {
		if strings.Contains(f.Name, "boundary-test") || strings.Contains(f.Name, "backups") {
			t.Errorf("found output file inside archive: %s", f.Name)
		}
	}
}

func TestCreateBackup_EmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	outputDir := filepath.Join(tmpDir, "backups")

	if err := os.MkdirAll(contentDir, 0755); err != nil {
		t.Fatal(err)
	}

	res, err := vault.CreateBackup(contentDir, outputDir, "")
	if err != nil {
		t.Fatalf("CreateBackup on empty dir failed: %v", err)
	}

	if res.FileCount != 0 {
		t.Errorf("expected 0 files, got %d", res.FileCount)
	}

	// Verify valid zip structure even when empty
	zr, err := zip.OpenReader(res.ZipPath)
	if err != nil {
		t.Fatalf("reading empty zip: %v", err)
	}
	_ = zr.Close()
}

func TestVault_CreateBackup(t *testing.T) {
	tmpDir := t.TempDir()

	v, err := vault.Open(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(v.ContentDir(), "sample.md"), []byte("sample"), 0644); err != nil {
		t.Fatal(err)
	}

	res, err := v.CreateBackup("")
	if err != nil {
		t.Fatalf("v.CreateBackup failed: %v", err)
	}

	if res.FileCount != 1 {
		t.Errorf("expected 1 file, got %d", res.FileCount)
	}
	if filepath.Dir(res.ZipPath) != v.BackupsDir() {
		t.Errorf("expected zip in %s, got %s", v.BackupsDir(), res.ZipPath)
	}
}
