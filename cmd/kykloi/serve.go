package main

import (
	"flag"
	"fmt"

	"github.com/BonJustin/wyrdgewin/internal/vault"
)

func runServe(vaultRoot string, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	port := fs.Int("port", 8000, "Preview server port")
	fs.IntVar(port, "p", 8000, "Preview server port (shorthand)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	v, err := vault.Open(vaultRoot)
	if err != nil {
		return fmt.Errorf("resolving vault: %w", err)
	}

	fmt.Printf("Vault located at: %s\n", v.Root)
	fmt.Printf("Preview server for dist/ (port %d, RFC 7233 byte-range support) is currently under construction.\n", *port)
	return nil
}
