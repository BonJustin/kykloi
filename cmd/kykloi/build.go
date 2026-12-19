package main

import (
	"flag"
	"fmt"

	"github.com/BonJustin/wyrdgewin/internal/vault"
)

func runBuild(vaultRoot string, args []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	v, err := vault.Open(vaultRoot)
	if err != nil {
		return fmt.Errorf("resolving vault: %w", err)
	}

	if err := v.EnsureDirs(); err != nil {
		return fmt.Errorf("ensuring vault directories: %w", err)
	}

	fmt.Printf("Vault located at: %s\n", v.Root)
	fmt.Printf("Build pipeline (Pandoc orchestration, search.db FTS5, static site generation) is currently under construction.\n")
	return nil
}
