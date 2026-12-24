package vault_test

import (
	"errors"
	"os"
	"testing"

	"github.com/BonJustin/kykloi/internal/vault"
)

func TestGlobalConfig_RoundTrip(t *testing.T) {
	fakeConfigDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", fakeConfigDir)

	// 1. Initial load should return empty without error
	cfg, err := vault.LoadGlobalConfig()
	if err != nil {
		t.Fatalf("unexpected load error: %v", err)
	}
	if cfg.DefaultVault != "" {
		t.Errorf("expected empty default vault, got %q", cfg.DefaultVault)
	}

	// 2. Set default vault to valid directory
	tmpVault := t.TempDir()
	if err := vault.SetDefaultVault(tmpVault); err != nil {
		t.Fatalf("SetDefaultVault failed: %v", err)
	}

	// 3. Load should now return the set vault
	cfg, err = vault.LoadGlobalConfig()
	if err != nil {
		t.Fatalf("failed to reload global config: %v", err)
	}
	if cfg.DefaultVault != tmpVault {
		t.Errorf("expected %q, got %q", tmpVault, cfg.DefaultVault)
	}

	// 4. ResolveRoot without args should resolve to the pinned default vault
	t.Setenv(vault.EnvVaultRoot, "")
	resolved, err := vault.ResolveRoot("")
	if err != nil {
		t.Fatalf("ResolveRoot failed to use default vault: %v", err)
	}
	if resolved != tmpVault {
		t.Errorf("expected ResolveRoot to return %q, got %q", tmpVault, resolved)
	}

	// 5. Unset default vault
	if err := vault.UnsetDefaultVault(); err != nil {
		t.Fatalf("UnsetDefaultVault failed: %v", err)
	}
	cfg, _ = vault.LoadGlobalConfig()
	if cfg.DefaultVault != "" {
		t.Errorf("expected empty after unset, got %q", cfg.DefaultVault)
	}

	// 6. ResolveRoot in non-vault directory without default should fail with ErrVaultNotFound
	emptyDir := t.TempDir()
	origWd, _ := os.Getwd()
	defer os.Chdir(origWd)
	_ = os.Chdir(emptyDir)

	_, err = vault.ResolveRoot("")
	if !errors.Is(err, vault.ErrVaultNotFound) {
		t.Errorf("expected ErrVaultNotFound, got: %v", err)
	}
}
