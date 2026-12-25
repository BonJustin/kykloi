package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BonJustin/kykloi/assets"
	"github.com/BonJustin/kykloi/internal/pipeline"
)

func TestCLI_VersionAndHelp(t *testing.T) {
	if err := run([]string{"version"}); err != nil {
		t.Fatalf("expected nil for version, got %v", err)
	}
	if err := run([]string{"--version"}); err != nil {
		t.Fatalf("expected nil for --version, got %v", err)
	}
	if err := run([]string{"help"}); err != nil {
		t.Fatalf("expected nil for help, got %v", err)
	}
	if err := run([]string{"--help"}); err != nil {
		t.Fatalf("expected nil for --help, got %v", err)
	}
	if err := run([]string{}); err != nil {
		t.Fatalf("expected nil for empty args (prints help), got %v", err)
	}
}

func TestCLI_UnknownSubcommand(t *testing.T) {
	if err := run([]string{"foobar"}); err == nil {
		t.Fatal("expected error for unknown subcommand, got nil")
	}
}

func TestCLI_NewAndBackup(t *testing.T) {
	tmpVault := t.TempDir()

	// 1. Scaffold a new note
	err := run([]string{"--vault", tmpVault, "new", "Project Inception"})
	if err != nil {
		t.Fatalf("failed to run 'new': %v", err)
	}

	contentDir := filepath.Join(tmpVault, "content")
	entries, err := os.ReadDir(contentDir)
	if err != nil {
		t.Fatalf("reading content dir: %v", err)
	}

	foundNote := false
	var noteName string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), "-project-inception.md") {
			foundNote = true
			noteName = e.Name()
			break
		}
	}
	if !foundNote {
		t.Fatalf("expected note ending in '-project-inception.md', got %v", entries)
	}

	noteContent, err := os.ReadFile(filepath.Join(contentDir, noteName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(noteContent), `title: "Project Inception"`) {
		t.Errorf("expected title in frontmatter, got:\n%s", string(noteContent))
	}

	// 2. Calling 'new' without title in non-interactive mode should fail with usage
	if err := run([]string{"--vault", tmpVault, "new"}); err == nil {
		t.Fatal("expected error when running 'new' without title non-interactively, got nil")
	}

	// 3. Run backup
	err = run([]string{"backup", "--vault", tmpVault, "--name", "first-backup.zip"})
	if err != nil {
		t.Fatalf("failed to run 'backup': %v", err)
	}

	backupsDir := filepath.Join(tmpVault, "backups")
	archivePath := filepath.Join(backupsDir, "first-backup.zip")
	sidecarPath := filepath.Join(backupsDir, "first-backup.zip.sha256")

	if _, err := os.Stat(archivePath); err != nil {
		t.Errorf("archive file not found: %v", err)
	}
	if _, err := os.Stat(sidecarPath); err != nil {
		t.Errorf("sidecar file not found: %v", err)
	}
}

func TestCLI_Audit_PassedAndFailed(t *testing.T) {
	tmpVault := t.TempDir()

	// 1. Create a clean note
	if err := run([]string{"--vault", tmpVault, "new", "Clean Note"}); err != nil {
		t.Fatal(err)
	}

	// Audit should pass
	if err := run([]string{"--vault", tmpVault, "audit"}); err != nil {
		t.Fatalf("expected clean audit to pass, got: %v", err)
	}

	// 2. Add a note with a broken link
	brokenNotePath := filepath.Join(tmpVault, "content", "broken.md")
	brokenContent := "---\ntitle: \"Broken\"\n---\n\nCheck out [missing note](non-existent-file.md).\n"
	if err := os.WriteFile(brokenNotePath, []byte(brokenContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Audit should now fail
	if err := run([]string{"--vault", tmpVault, "audit"}); err == nil {
		t.Fatal("expected audit to fail due to dead link, got nil")
	}
}

func TestCLI_Normalize(t *testing.T) {
	tmpVault := t.TempDir()

	contentDir := filepath.Join(tmpVault, "content")
	if err := os.MkdirAll(contentDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create un-slugified file
	unslugifiedPath := filepath.Join(contentDir, "Raw Note Name.md")
	content := "# Raw Note\n"
	if err := os.WriteFile(unslugifiedPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// 1. Dry run
	if err := run([]string{"--vault", tmpVault, "normalize", "--dry-run"}); err != nil {
		t.Fatalf("normalize --dry-run failed: %v", err)
	}

	// File should still exist under raw name after dry-run
	if _, err := os.Stat(unslugifiedPath); err != nil {
		t.Errorf("file was modified during dry run: %v", err)
	}

	// 2. Live normalize
	if err := run([]string{"--vault", tmpVault, "normalize"}); err != nil {
		t.Fatalf("normalize failed: %v", err)
	}

	// File should now be renamed to raw-note-name.md
	canonicalPath := filepath.Join(contentDir, "raw-note-name.md")
	if _, err := os.Stat(canonicalPath); err != nil {
		t.Errorf("expected canonical file at %s, not found: %v", canonicalPath, err)
	}
}

func TestCLI_BuildAndServe(t *testing.T) {
	tmpVault := t.TempDir()

	err := run([]string{"--vault", tmpVault, "build", "--dry-run"})
	if err != nil && strings.Contains(err.Error(), "pandoc executable") {
		t.Logf("pandoc not installed on host: %v", err)
	} else if err != nil {
		t.Fatalf("build --dry-run failed: %v", err)
	}

	// Test serve with a short timeout context so it starts and shuts down cleanly
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := runContext(ctx, []string{"--vault", tmpVault, "serve"}); err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("serve failed: %v", err)
	}
}

func TestCLI_VaultCmd(t *testing.T) {
	fakeConfigDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", fakeConfigDir)
	t.Setenv("KYKLOI_VAULT", "")

	tmpVault := t.TempDir()

	// 1. Pin vault
	if err := run([]string{"vault", "pin", tmpVault}); err != nil {
		t.Fatalf("vault pin failed: %v", err)
	}

	// 2. Query vault path
	if err := run([]string{"vault", "path"}); err != nil {
		t.Fatalf("vault path failed: %v", err)
	}

	// 3. New should succeed without --vault flag because default vault is pinned
	if err := run([]string{"new", "Pinned Note"}); err != nil {
		t.Fatalf("new note in pinned vault failed: %v", err)
	}

	// 4. Unpin vault
	if err := run([]string{"vault", "unpin"}); err != nil {
		t.Fatalf("vault unpin failed: %v", err)
	}

	// 5. In a non-vault directory without default or flags, build should fail safely
	emptyDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	_ = os.Chdir(emptyDir)

	err := run([]string{"build", "--dry-run"})
	if err == nil {
		t.Fatal("expected build to fail in non-vault directory without default, got nil")
	}
}

func TestCLI_Portable(t *testing.T) {
	// 1. Dry run
	if err := run([]string{"portable", "--dry-run"}); err != nil {
		t.Fatalf("expected nil for portable --dry-run, got %v", err)
	}

	// 2. Unsupported platform error
	if err := run([]string{"portable", "--platforms", "invalid-os-arch"}); err == nil {
		t.Fatal("expected error for unsupported platform, got nil")
	}

	// 3. Stage for current platform with --skip-pandoc
	tmpDir := t.TempDir()
	currPlat := pipeline.CurrentPlatformKey()
	err := run([]string{"portable", "--out", tmpDir, "--platforms", currPlat, "--skip-pandoc"})
	if err != nil {
		t.Fatalf("failed to stage portable bundle: %v", err)
	}

	// 4. Verify launcher scripts exist and match embedded content
	for _, name := range []string{"kykloi", "kykloi.bat", "kykloi.ps1"} {
		path := filepath.Join(tmpDir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("reading launcher %s: %v", name, err)
		}
		expected, err := assets.PortableScript(name)
		if err != nil {
			t.Fatalf("reading embedded script %s: %v", name, err)
		}
		if string(data) != string(expected) {
			t.Errorf("launcher content mismatch for %s", name)
		}
	}

	// 5. Verify Kykloi binary was staged in .tools/<currPlat>/
	binName := "kykloi"
	if strings.HasPrefix(currPlat, "windows") {
		binName = "kykloi.exe"
	}
	stagedBin := filepath.Join(tmpDir, ".tools", currPlat, binName)
	fi, err := os.Stat(stagedBin)
	if err != nil {
		t.Fatalf("staged binary not found at %s: %v", stagedBin, err)
	}
	if fi.Size() == 0 {
		t.Errorf("staged binary %s is empty", stagedBin)
	}
}
