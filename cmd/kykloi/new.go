package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BonJustin/wyrdgewin/internal/vault"
)

func runNew(vaultRoot string, args []string) error {
	fs := flag.NewFlagSet("new", flag.ContinueOnError)
	useTimestamp := fs.Bool("timestamp", true, "Include YYYYMMDDHHMMSS timestamp prefix in filename")
	fs.BoolVar(useTimestamp, "t", true, "Include timestamp prefix (shorthand)")
	isSecure := fs.Bool("secure", false, "Create note inside secure/ subfolder")
	fs.BoolVar(isSecure, "s", false, "Create note inside secure/ subfolder (shorthand)")
	subDir := fs.String("subdir", "", "Subdirectory path inside content/")
	fs.StringVar(subDir, "d", "", "Subdirectory path inside content/ (shorthand)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	remaining := fs.Args()
	if len(remaining) == 0 {
		return errors.New("usage: kykloi new [flags] <title>")
	}

	title := strings.Join(remaining, " ")
	title = strings.TrimSpace(title)
	if title == "" {
		return errors.New("note title cannot be empty")
	}

	v, err := vault.Open(vaultRoot)
	if err != nil {
		return fmt.Errorf("resolving vault: %w", err)
	}

	if err := v.EnsureDirs(); err != nil {
		return fmt.Errorf("ensuring vault directories: %w", err)
	}

	opts := vault.ScaffoldOptions{
		Title:        title,
		UseTimestamp: *useTimestamp,
		IsSecure:     *isSecure,
		SubDir:       *subDir,
	}

	_, relPath, content := vault.ScaffoldDocument(opts)
	absPath := filepath.Join(v.ContentDir(), filepath.FromSlash(relPath))

	if _, err := os.Stat(absPath); err == nil {
		return fmt.Errorf("file already exists: %s", relPath)
	}

	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		return fmt.Errorf("creating directory %q: %w", filepath.Dir(absPath), err)
	}

	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("writing note file: %w", err)
	}

	fmt.Printf("Created: content/%s\n", relPath)
	return nil
}
