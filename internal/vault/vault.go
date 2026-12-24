// Package vault provides vault discovery, configuration management, directory traversal,
// note parsing, CommonMark masking, citation extraction, and identity reconciliation.
package vault

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	// ErrVaultNotFound is returned when no vault root can be determined.
	ErrVaultNotFound = errors.New("no Kykloi vault found; specify --vault <path>, set KYKLOI_VAULT, or pin a default vault")
)

const (
	// EnvVaultRoot is the environment variable used to override vault root resolution.
	EnvVaultRoot = "KYKLOI_VAULT"

	// MetaDirName is the directory containing internal engine metadata.
	MetaDirName = ".kykloi"

	// ConfigFileName is the primary configuration file name within .kykloi/
	ConfigFileName = "kykloi.yaml"

	// LedgerFileName is the SQLite database file name within .kykloi/
	LedgerFileName = "ledger.db"

	// LogsDirName is the directory containing audit and broken link logs within .kykloi/
	LogsDirName = "logs"

	// ContentDirName is the directory containing user markdown notes and media.
	ContentDirName = "content"

	// DistDirName is the directory containing compiled static website output.
	DistDirName = "dist"

	// BackupsDirName is the directory containing zip backup archives.
	BackupsDirName = "backups"

	// DefaultVaultTitle is the default title for the vault.
	DefaultVaultTitle = "Κύκλοι"

	// DefaultBrandText is the default brand label shown in headers.
	DefaultBrandText = "Kykloi"
)

// Config holds vault-level configuration parsed from .kykloi/kykloi.yaml.
type Config struct {
	VaultTitle  string `yaml:"vault_title" json:"vault_title"`
	BrandText   string `yaml:"brand_text" json:"brand_text"`
	TitlePrefix string `yaml:"title_prefix" json:"title_prefix"`
}

// DefaultConfig returns the default configuration for a Kykloi vault.
func DefaultConfig() Config {
	return Config{
		VaultTitle:  DefaultVaultTitle,
		BrandText:   DefaultBrandText,
		TitlePrefix: "",
	}
}

// Vault represents a localized Kykloi vault on the filesystem.
// The engine and codebase remain completely decoupled from user vault data.
type Vault struct {
	Root   string
	Config Config
}

// Open resolves and initializes a Vault instance at the specified path.
// If explicitPath is empty, it resolves the vault root according to the standard priority:
//  1. explicitPath parameter (e.g. from --vault CLI flag)
//  2. KYKLOI_VAULT environment variable
//  3. Upward directory search from working directory for .kykloi/ or content/
//  4. Current working directory fallback
func Open(explicitPath string) (*Vault, error) {
	root, err := ResolveRoot(explicitPath)
	if err != nil {
		return nil, fmt.Errorf("resolving vault root: %w", err)
	}

	cfg, err := LoadConfig(root)
	if err != nil {
		return nil, fmt.Errorf("loading vault config: %w", err)
	}

	return &Vault{
		Root:   root,
		Config: cfg,
	}, nil
}

// ResolveRoot determines the canonical vault root path.
// Priority:
//  1. explicitPath (if non-empty)
//  2. KYKLOI_VAULT environment variable (if non-empty)
//  3. Upward search from cwd searching for .kykloi/ or content/
//  4. Pinned default vault from global user configuration (~/.config/kykloi/config.yaml)
//  5. ErrVaultNotFound (does NOT silently fall back to cwd)
func ResolveRoot(explicitPath string) (string, error) {
	if explicitPath != "" {
		abs, err := filepath.Abs(explicitPath)
		if err != nil {
			return "", fmt.Errorf("resolving path %q: %w", explicitPath, err)
		}
		info, err := os.Stat(abs)
		if err != nil {
			return "", fmt.Errorf("vault path %q does not exist: %w", abs, err)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("vault path %q is not a directory", abs)
		}
		return abs, nil
	}

	if env := strings.TrimSpace(os.Getenv(EnvVaultRoot)); env != "" {
		abs, err := filepath.Abs(env)
		if err != nil {
			return "", fmt.Errorf("resolving %s=%q: %w", EnvVaultRoot, env, err)
		}
		info, err := os.Stat(abs)
		if err != nil {
			return "", fmt.Errorf("vault path from %s=%q does not exist: %w", EnvVaultRoot, abs, err)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("vault path from %s=%q is not a directory", EnvVaultRoot, abs)
		}
		return abs, nil
	}

	cwd, err := os.Getwd()
	if err == nil {
		if root, found := FindVaultUpward(cwd); found {
			return root, nil
		}
	}

	if cfg, err := LoadGlobalConfig(); err == nil && cfg.DefaultVault != "" {
		info, err := os.Stat(cfg.DefaultVault)
		if err == nil && info.IsDir() {
			return cfg.DefaultVault, nil
		}
	}

	return "", ErrVaultNotFound
}

// FindVaultUpward traverses upward from startDir seeking a directory containing
// either .kykloi/ or content/. Returns the directory path and true if found,
// or ("", false) if neither exists up to the filesystem root.
func FindVaultUpward(startDir string) (string, bool) {
	curr, err := filepath.Abs(startDir)
	if err != nil {
		curr = filepath.Clean(startDir)
	}

	for {
		metaPath := filepath.Join(curr, MetaDirName)
		contentPath := filepath.Join(curr, ContentDirName)

		if isDirectory(metaPath) || isDirectory(contentPath) {
			return curr, true
		}

		parent := filepath.Dir(curr)
		if parent == curr {
			// Reached filesystem root
			break
		}
		curr = parent
	}

	return "", false
}

// LoadConfig reads .kykloi/kykloi.yaml from vaultRoot.
// Falls back to .kykloi/kykloi.yml if present.
// If neither exists, returns DefaultConfig() without error.
// Missing or blank fields in an existing config file inherit defaults.
func LoadConfig(vaultRoot string) (Config, error) {
	cfg := DefaultConfig()

	yamlPath := filepath.Join(vaultRoot, MetaDirName, ConfigFileName)
	ymlPath := filepath.Join(vaultRoot, MetaDirName, "kykloi.yml")

	targetPath := ""
	if fileExists(yamlPath) {
		targetPath = yamlPath
	} else if fileExists(ymlPath) {
		targetPath = ymlPath
	}

	if targetPath == "" {
		return cfg, nil
	}

	data, err := os.ReadFile(targetPath)
	if err != nil {
		return cfg, fmt.Errorf("reading config file %q: %w", targetPath, err)
	}

	var parsed Config
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		return cfg, fmt.Errorf("parsing config YAML %q: %w", targetPath, err)
	}

	if strings.TrimSpace(parsed.VaultTitle) != "" {
		cfg.VaultTitle = strings.TrimSpace(parsed.VaultTitle)
	}
	if strings.TrimSpace(parsed.BrandText) != "" {
		cfg.BrandText = strings.TrimSpace(parsed.BrandText)
	}
	if strings.TrimSpace(parsed.TitlePrefix) != "" {
		cfg.TitlePrefix = strings.TrimSpace(parsed.TitlePrefix)
	}

	return cfg, nil
}

// SaveConfig atomically writes the configuration to .kykloi/kykloi.yaml in vaultRoot.
func SaveConfig(vaultRoot string, cfg Config) error {
	metaDir := filepath.Join(vaultRoot, MetaDirName)
	if err := os.MkdirAll(metaDir, 0755); err != nil {
		return fmt.Errorf("creating meta dir %q: %w", metaDir, err)
	}

	targetPath := filepath.Join(metaDir, ConfigFileName)
	tmpPath := filepath.Join(metaDir, fmt.Sprintf(".%s.tmp", ConfigFileName))

	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return fmt.Errorf("marshaling config YAML: %w", err)
	}

	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("writing temp config file: %w", err)
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("renaming temp config to %q: %w", targetPath, err)
	}

	return nil
}

// EnsureDirs creates standard vault directories if they do not already exist.
func (v *Vault) EnsureDirs() error {
	dirs := []string{
		v.ContentDir(),
		v.MetaDir(),
		v.LogsDir(),
		v.DistDir(),
		v.BackupsDir(),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("creating vault directory %q: %w", dir, err)
		}
	}

	return nil
}

// ContentDir returns the absolute path to the content/ directory.
func (v *Vault) ContentDir() string {
	return filepath.Join(v.Root, ContentDirName)
}

// DistDir returns the absolute path to the dist/ directory.
func (v *Vault) DistDir() string {
	return filepath.Join(v.Root, DistDirName)
}

// BackupsDir returns the absolute path to the backups/ directory.
func (v *Vault) BackupsDir() string {
	return filepath.Join(v.Root, BackupsDirName)
}

// MetaDir returns the absolute path to the .kykloi/ directory.
func (v *Vault) MetaDir() string {
	return filepath.Join(v.Root, MetaDirName)
}

// ConfigFile returns the path to the primary config file: .kykloi/kykloi.yaml.
func (v *Vault) ConfigFile() string {
	return filepath.Join(v.Root, MetaDirName, ConfigFileName)
}

// LedgerFile returns the path to the ledger database: .kykloi/ledger.db.
func (v *Vault) LedgerFile() string {
	return filepath.Join(v.Root, MetaDirName, LedgerFileName)
}

// LogsDir returns the path to the logs directory: .kykloi/logs.
func (v *Vault) LogsDir() string {
	return filepath.Join(v.Root, MetaDirName, LogsDirName)
}

// AboutFile searches for an about.md file in standard locations:
//  1. <vault_root>/about.md
//  2. <vault_root>/content/about.md
//  3. <vault_root>/.kykloi/about.md
//
// If none exist, returns the default location (<vault_root>/about.md).
func (v *Vault) AboutFile() string {
	candidates := []string{
		filepath.Join(v.Root, "about.md"),
		filepath.Join(v.Root, ContentDirName, "about.md"),
		filepath.Join(v.Root, MetaDirName, "about.md"),
	}

	for _, c := range candidates {
		if fileExists(c) {
			return c
		}
	}

	return candidates[0]
}

// SaveConfig updates and writes the vault's configuration.
func (v *Vault) SaveConfig() error {
	return SaveConfig(v.Root, v.Config)
}

// Scan scans the vault's content directory using the given StatCache.
func (v *Vault) Scan(cache StatCache) (*ScanResult, error) {
	return ScanVault(v.ContentDir(), cache)
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}
