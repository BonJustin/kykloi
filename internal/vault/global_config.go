package vault

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	// GlobalConfigDirName is the directory inside os.UserConfigDir()
	GlobalConfigDirName = "kykloi"
	// GlobalConfigFileName is the configuration filename
	GlobalConfigFileName = "config.yaml"
)

// GlobalConfig holds user-level global configuration.
type GlobalConfig struct {
	DefaultVault string `yaml:"default_vault" json:"default_vault"`
}

// GlobalConfigFile returns the path to the global user configuration file.
func GlobalConfigFile() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locating user config dir: %w", err)
	}
	return filepath.Join(configDir, GlobalConfigDirName, GlobalConfigFileName), nil
}

// LoadGlobalConfig reads the global user configuration.
// If the file does not exist, it returns an empty GlobalConfig without error.
func LoadGlobalConfig() (GlobalConfig, error) {
	var cfg GlobalConfig

	path, err := GlobalConfigFile()
	if err != nil {
		return cfg, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("reading global config: %w", err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parsing global config %q: %w", path, err)
	}

	cfg.DefaultVault = strings.TrimSpace(cfg.DefaultVault)
	return cfg, nil
}

// SaveGlobalConfig writes the global user configuration atomically.
func SaveGlobalConfig(cfg GlobalConfig) error {
	path, err := GlobalConfigFile()
	if err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating config directory %q: %w", dir, err)
	}

	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return fmt.Errorf("marshaling global config: %w", err)
	}

	tmpPath := filepath.Join(dir, fmt.Sprintf(".%s.tmp", GlobalConfigFileName))
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("writing temp global config: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("renaming temp config to %q: %w", path, err)
	}

	return nil
}

// SetDefaultVault sets the default vault path in global configuration.
func SetDefaultVault(vaultPath string) error {
	abs, err := filepath.Abs(vaultPath)
	if err != nil {
		return fmt.Errorf("resolving vault path %q: %w", vaultPath, err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return fmt.Errorf("vault path %q does not exist: %w", abs, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("vault path %q is not a directory", abs)
	}

	cfg, _ := LoadGlobalConfig()
	cfg.DefaultVault = abs
	return SaveGlobalConfig(cfg)
}

// UnsetDefaultVault clears the default vault path from global configuration.
func UnsetDefaultVault() error {
	cfg, _ := LoadGlobalConfig()
	cfg.DefaultVault = ""
	return SaveGlobalConfig(cfg)
}
