package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BonJustin/kykloi/internal/vault"
)

func runVaultCmd(vaultFlag string, args []string) error {
	if len(args) == 0 {
		return showVaultPath(vaultFlag)
	}

	subcmd := args[0]
	switch subcmd {
	case "path":
		return showVaultPath(vaultFlag)

	case "pin":
		target := ""
		if len(args) > 1 {
			target = args[1]
		}
		if target == "" {
			if vaultFlag != "" {
				target = vaultFlag
			} else {
				cwd, err := os.Getwd()
				if err != nil {
					return fmt.Errorf("getting current directory: %w", err)
				}
				target = cwd
			}
		}

		// Expand ~
		if strings.HasPrefix(target, "~/") || target == "~" {
			if home, err := os.UserHomeDir(); err == nil {
				if target == "~" {
					target = home
				} else {
					target = filepath.Join(home, target[2:])
				}
			}
		}

		abs, err := filepath.Abs(target)
		if err != nil {
			return fmt.Errorf("resolving path %q: %w", target, err)
		}

		if err := vault.SetDefaultVault(abs); err != nil {
			return fmt.Errorf("pinning vault: %w", err)
		}

		fmt.Printf("Pinned default vault to: %s\n", abs)
		return nil

	case "unpin":
		if err := vault.UnsetDefaultVault(); err != nil {
			return fmt.Errorf("unpinning vault: %w", err)
		}
		fmt.Println("Cleared default vault.")
		return nil

	default:
		return errors.New("usage: kykloi vault [path | pin <path> | unpin]")
	}
}

func showVaultPath(explicitPath string) error {
	v, err := vault.Open(explicitPath)
	if err != nil {
		if errors.Is(err, vault.ErrVaultNotFound) {
			cfg, _ := vault.LoadGlobalConfig()
			if cfg.DefaultVault != "" {
				fmt.Printf("Configured default: %s (directory does not exist)\n", cfg.DefaultVault)
			} else {
				fmt.Println("No active vault found. Run 'kykloi vault pin <path>' to set a default.")
			}
			return nil
		}
		return err
	}

	fmt.Printf("Active vault: %s\n", v.Root)
	cfg, err := vault.LoadGlobalConfig()
	if err == nil && cfg.DefaultVault != "" {
		if cfg.DefaultVault == v.Root {
			fmt.Println("Source: pinned default (~/.config/kykloi/config.yaml)")
		}
	}
	return nil
}
