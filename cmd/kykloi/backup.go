package main

import (
	"flag"
	"fmt"

	"github.com/BonJustin/wyrdgewin/internal/vault"
	"github.com/dustin/go-humanize"
)

func runBackup(vaultRoot string, args []string) error {
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	name := fs.String("name", "", "Custom name for the backup archive (must end in .zip)")
	fs.StringVar(name, "n", "", "Custom archive name (shorthand)")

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

	res, err := v.CreateBackup(*name)
	if err != nil {
		return fmt.Errorf("creating backup: %w", err)
	}

	fmt.Printf("Archived %d files (%s uncompressed -> %s zip)\n",
		res.FileCount,
		humanize.Bytes(uint64(res.UncompressedSize)),
		humanize.Bytes(uint64(res.ArchiveSize)),
	)
	fmt.Printf("Archive: %s\n", res.ZipPath)
	fmt.Printf("SHA-256: %s\n", res.SHA256)
	return nil
}
