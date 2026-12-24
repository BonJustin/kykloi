package vault_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BonJustin/kykloi/internal/vault"
)

func TestDefaultConfig(t *testing.T) {
	cfg := vault.DefaultConfig()
	if cfg.VaultTitle != "Κύκλοι" {
		t.Errorf("expected default VaultTitle to be %q, got %q", "Κύκλοι", cfg.VaultTitle)
	}
	if cfg.BrandText != "Kykloi" {
		t.Errorf("expected default BrandText to be %q, got %q", "Kykloi", cfg.BrandText)
	}
	if cfg.TitlePrefix != "" {
		t.Errorf("expected default TitlePrefix to be empty, got %q", cfg.TitlePrefix)
	}
}

func TestLoadConfig_NonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	cfg, err := vault.LoadConfig(tmpDir)
	if err != nil {
		t.Fatalf("unexpected error loading non-existent config: %v", err)
	}
	if cfg.VaultTitle != vault.DefaultVaultTitle {
		t.Errorf("expected default title, got %q", cfg.VaultTitle)
	}
}

func TestLoadConfig_ValidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	metaDir := filepath.Join(tmpDir, vault.MetaDirName)
	if err := os.MkdirAll(metaDir, 0755); err != nil {
		t.Fatal(err)
	}

	content := `
vault_title: "My Research Vault"
brand_text: "ResearchLab"
title_prefix: "LabNote"
`
	configPath := filepath.Join(metaDir, vault.ConfigFileName)
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := vault.LoadConfig(tmpDir)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if cfg.VaultTitle != "My Research Vault" {
		t.Errorf("expected 'My Research Vault', got %q", cfg.VaultTitle)
	}
	if cfg.BrandText != "ResearchLab" {
		t.Errorf("expected 'ResearchLab', got %q", cfg.BrandText)
	}
	if cfg.TitlePrefix != "LabNote" {
		t.Errorf("expected 'LabNote', got %q", cfg.TitlePrefix)
	}
}

func TestLoadConfig_AlternateYML(t *testing.T) {
	tmpDir := t.TempDir()
	metaDir := filepath.Join(tmpDir, vault.MetaDirName)
	if err := os.MkdirAll(metaDir, 0755); err != nil {
		t.Fatal(err)
	}

	content := `
vault_title: "Alternate YML Vault"
brand_text: "AltBrand"
`
	configPath := filepath.Join(metaDir, "kykloi.yml")
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := vault.LoadConfig(tmpDir)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if cfg.VaultTitle != "Alternate YML Vault" {
		t.Errorf("expected 'Alternate YML Vault', got %q", cfg.VaultTitle)
	}
	if cfg.BrandText != "AltBrand" {
		t.Errorf("expected 'AltBrand', got %q", cfg.BrandText)
	}
	// TitlePrefix should inherit default
	if cfg.TitlePrefix != "" {
		t.Errorf("expected empty TitlePrefix, got %q", cfg.TitlePrefix)
	}
}

func TestLoadConfig_PartialYAML(t *testing.T) {
	tmpDir := t.TempDir()
	metaDir := filepath.Join(tmpDir, vault.MetaDirName)
	if err := os.MkdirAll(metaDir, 0755); err != nil {
		t.Fatal(err)
	}

	content := `
vault_title: "Only Title Set"
`
	configPath := filepath.Join(metaDir, vault.ConfigFileName)
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := vault.LoadConfig(tmpDir)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if cfg.VaultTitle != "Only Title Set" {
		t.Errorf("expected 'Only Title Set', got %q", cfg.VaultTitle)
	}
	// BrandText should inherit default
	if cfg.BrandText != vault.DefaultBrandText {
		t.Errorf("expected default brand %q, got %q", vault.DefaultBrandText, cfg.BrandText)
	}
}

func TestSaveConfig(t *testing.T) {
	tmpDir := t.TempDir()

	custom := vault.Config{
		VaultTitle:  "Saved Title",
		BrandText:   "SavedBrand",
		TitlePrefix: "Prefix",
	}

	if err := vault.SaveConfig(tmpDir, custom); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	loaded, err := vault.LoadConfig(tmpDir)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if loaded != custom {
		t.Errorf("expected %+v, got %+v", custom, loaded)
	}
}

func TestResolveRoot_Explicit(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Valid existing directory
	resolved, err := vault.ResolveRoot(tmpDir)
	if err != nil {
		t.Fatalf("failed to resolve valid dir: %v", err)
	}
	if resolved != tmpDir {
		t.Errorf("expected %q, got %q", tmpDir, resolved)
	}

	// 2. Non-existent path
	nonExistent := filepath.Join(tmpDir, "does-not-exist")
	if _, err := vault.ResolveRoot(nonExistent); err == nil {
		t.Error("expected error for non-existent path, got nil")
	}

	// 3. Path is a file, not a directory
	filePath := filepath.Join(tmpDir, "some-file.txt")
	if err := os.WriteFile(filePath, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := vault.ResolveRoot(filePath); err == nil {
		t.Error("expected error for file path, got nil")
	}
}

func TestResolveRoot_EnvVar(t *testing.T) {
	tmpDir := t.TempDir()

	t.Setenv(vault.EnvVaultRoot, tmpDir)

	resolved, err := vault.ResolveRoot("")
	if err != nil {
		t.Fatalf("failed to resolve from env var: %v", err)
	}
	if resolved != tmpDir {
		t.Errorf("expected %q, got %q", tmpDir, resolved)
	}

	// Non-existent env path
	t.Setenv(vault.EnvVaultRoot, filepath.Join(tmpDir, "missing"))
	if _, err := vault.ResolveRoot(""); err == nil {
		t.Error("expected error for non-existent env path, got nil")
	}
}

func TestFindVaultUpward(t *testing.T) {
	parentDir := t.TempDir()
	childDir := filepath.Join(parentDir, "sub1", "sub2")
	if err := os.MkdirAll(childDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Case 1: Parent contains .kykloi/
	metaDir := filepath.Join(parentDir, vault.MetaDirName)
	if err := os.Mkdir(metaDir, 0755); err != nil {
		t.Fatal(err)
	}

	found, ok := vault.FindVaultUpward(childDir)
	if !ok || found != parentDir {
		t.Errorf("expected (%q, true), got (%q, %v)", parentDir, found, ok)
	}

	_ = os.Remove(metaDir)

	// Case 2: Parent contains content/
	contentDir := filepath.Join(parentDir, vault.ContentDirName)
	if err := os.Mkdir(contentDir, 0755); err != nil {
		t.Fatal(err)
	}

	found, ok = vault.FindVaultUpward(childDir)
	if !ok || found != parentDir {
		t.Errorf("expected (%q, true), got (%q, %v)", parentDir, found, ok)
	}

	_ = os.Remove(contentDir)

	// Case 3: Neither exists anywhere, returns ("", false)
	_, ok = vault.FindVaultUpward(childDir)
	if ok {
		t.Errorf("expected ok=false for non-vault directory, got ok=true")
	}
}

func TestVault_EnsureDirs_And_Paths(t *testing.T) {
	tmpDir := t.TempDir()

	v, err := vault.Open(tmpDir)
	if err != nil {
		t.Fatalf("failed to open vault: %v", err)
	}

	if err := v.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs failed: %v", err)
	}

	expectedDirs := []string{
		v.ContentDir(),
		v.MetaDir(),
		v.LogsDir(),
		v.DistDir(),
		v.BackupsDir(),
	}

	for _, d := range expectedDirs {
		info, err := os.Stat(d)
		if err != nil {
			t.Errorf("expected directory %q to exist: %v", d, err)
			continue
		}
		if !info.IsDir() {
			t.Errorf("expected %q to be a directory", d)
		}
	}

	if v.ConfigFile() != filepath.Join(tmpDir, ".kykloi", "kykloi.yaml") {
		t.Errorf("unexpected ConfigFile: %s", v.ConfigFile())
	}
	if v.LedgerFile() != filepath.Join(tmpDir, ".kykloi", "ledger.db") {
		t.Errorf("unexpected LedgerFile: %s", v.LedgerFile())
	}
}

func TestVault_AboutFile(t *testing.T) {
	tmpDir := t.TempDir()
	v, err := vault.Open(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	// 1. Neither exists -> returns root about.md default
	expectedDefault := filepath.Join(tmpDir, "about.md")
	if v.AboutFile() != expectedDefault {
		t.Errorf("expected default %q, got %q", expectedDefault, v.AboutFile())
	}

	// 2. .kykloi/about.md exists
	metaAbout := filepath.Join(v.MetaDir(), "about.md")
	if err := os.MkdirAll(v.MetaDir(), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(metaAbout, []byte("meta about"), 0644); err != nil {
		t.Fatal(err)
	}
	if v.AboutFile() != metaAbout {
		t.Errorf("expected meta about %q, got %q", metaAbout, v.AboutFile())
	}

	// 3. content/about.md takes precedence over .kykloi/about.md
	contentAbout := filepath.Join(v.ContentDir(), "about.md")
	if err := os.MkdirAll(v.ContentDir(), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(contentAbout, []byte("content about"), 0644); err != nil {
		t.Fatal(err)
	}
	if v.AboutFile() != contentAbout {
		t.Errorf("expected content about %q, got %q", contentAbout, v.AboutFile())
	}

	// 4. root about.md takes highest precedence
	rootAbout := filepath.Join(tmpDir, "about.md")
	if err := os.WriteFile(rootAbout, []byte("root about"), 0644); err != nil {
		t.Fatal(err)
	}
	if v.AboutFile() != rootAbout {
		t.Errorf("expected root about %q, got %q", rootAbout, v.AboutFile())
	}
}
