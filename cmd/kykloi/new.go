package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/term"

	"github.com/BonJustin/kykloi/internal/vault"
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
	var title string
	if len(remaining) > 0 {
		title = strings.TrimSpace(strings.Join(remaining, " "))
	}

	// If title was omitted, prompt interactively if running in a terminal
	if title == "" {
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			return errors.New("usage: kykloi new [flags] <title>")
		}

		reader := bufio.NewReader(os.Stdin)

		// 1. Prompt for title
		fmt.Print("Note title: ")
		line, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("reading note title: %w", err)
		}
		title = strings.TrimSpace(line)
		if title == "" {
			return errors.New("note title cannot be empty")
		}

		// 2. Prompt for subdirectory (if not already set via -d flag)
		if *subDir == "" {
			fmt.Print("Subdirectory inside content/ [none]: ")
			line, err = reader.ReadString('\n')
			if err == nil {
				*subDir = strings.TrimSpace(line)
			}
		}

		// 3. Prompt for secure (if not already set via -s flag)
		if !*isSecure {
			fmt.Print("Mark as secure? [y/N]: ")
			line, err = reader.ReadString('\n')
			if err == nil {
				ans := strings.ToLower(strings.TrimSpace(line))
				if ans == "y" || ans == "yes" {
					*isSecure = true
				}
			}
		}
	}

	v, err := vault.Open(vaultRoot)
	if err != nil {
		if errors.Is(err, vault.ErrVaultNotFound) && term.IsTerminal(int(os.Stdin.Fd())) {
			v, err = promptAndInitVault()
			if err != nil {
				return err
			}
		} else {
			return fmt.Errorf("resolving vault: %w", err)
		}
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

func promptAndInitVault() (*vault.Vault, error) {
	reader := bufio.NewReader(os.Stdin)

	cwd, _ := os.Getwd()
	fmt.Printf("No Kykloi vault found.\nEnter path to vault directory [%s]: ", cwd)
	input, err := reader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("reading input: %w", err)
	}
	chosenPath := strings.TrimSpace(input)
	if chosenPath == "" {
		chosenPath = cwd
	}

	if strings.HasPrefix(chosenPath, "~/") || chosenPath == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			if chosenPath == "~" {
				chosenPath = home
			} else {
				chosenPath = filepath.Join(home, chosenPath[2:])
			}
		}
	}

	absPath, err := filepath.Abs(chosenPath)
	if err != nil {
		return nil, fmt.Errorf("resolving path %q: %w", chosenPath, err)
	}

	if err := os.MkdirAll(absPath, 0755); err != nil {
		return nil, fmt.Errorf("creating directory %q: %w", absPath, err)
	}

	fmt.Print("Remember this as your default vault? [Y/n]: ")
	pinInput, _ := reader.ReadString('\n')
	pinChoice := strings.TrimSpace(strings.ToLower(pinInput))
	if pinChoice == "" || pinChoice == "y" || pinChoice == "yes" {
		if err := vault.SetDefaultVault(absPath); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to save default vault: %v\n", err)
		} else {
			fmt.Printf("Pinned default vault to %s\n", absPath)
		}
	}

	return vault.Open(absPath)
}
