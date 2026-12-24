package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/BonJustin/kykloi/internal/ledger"
	"github.com/BonJustin/kykloi/internal/pipeline"
	"github.com/BonJustin/kykloi/internal/vault"
)

func runBuild(vaultRoot string, args []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	clean := fs.Bool("clean", false, "Purge dist/ and build cache before compiling")
	fs.BoolVar(clean, "c", false, "Purge dist/ and build cache (shorthand)")
	dryRun := fs.Bool("dry-run", false, "Preview compilation without writing artifacts")
	fs.BoolVar(dryRun, "n", false, "Preview compilation (shorthand)")
	passphrase := fs.String("password", "", "Passphrase for /secure/ notes and encrypted media")
	fs.StringVar(passphrase, "p", "", "Passphrase for secure notes (shorthand)")
	workers := fs.Int("workers", 0, "Number of concurrent Pandoc worker goroutines (0 for auto)")
	fs.IntVar(workers, "w", 0, "Number of concurrent workers (shorthand)")
	verbose := fs.Bool("verbose", false, "Enable verbose compilation logging")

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

	db, err := ledger.Open(v.LedgerFile())
	if err != nil {
		return fmt.Errorf("opening ledger: %w", err)
	}
	defer db.Close()

	// 1. Fall back to environment variable if flag was omitted
	if *passphrase == "" {
		*passphrase = strings.TrimSpace(os.Getenv("KYKLOI_PASSPHRASE"))
	}

	// 2. If still empty, not dry-run, secure notes exist, and connected to terminal: prompt securely
	if *passphrase == "" && !*dryRun && hasSecureContent(v.ContentDir()) && term.IsTerminal(int(os.Stdin.Fd())) {
		fmt.Print("Enter passphrase for /secure/ notes: ")
		bytePass, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Println()
		if err != nil {
			return fmt.Errorf("reading passphrase: %w", err)
		}
		*passphrase = strings.TrimSpace(string(bytePass))
	}

	pipe := pipeline.NewHTMLPipeline()
	opts := pipeline.BuildOptions{
		Clean:      *clean,
		DryRun:     *dryRun,
		Passphrase: *passphrase,
		Workers:    *workers,
		Verbose:    *verbose,
	}

	ctx := context.Background()
	res, err := pipe.Build(ctx, v, db, opts)
	if err != nil {
		return fmt.Errorf("build failed: %w", err)
	}

	fmt.Printf("Build succeeded for %s\n", v.Root)
	fmt.Printf("  Artifacts built: %d (%d up-to-date)\n",
		res.ArtifactsBuilt, res.TotalArtifacts-res.ArtifactsBuilt)
	if res.OrphansPruned > 0 {
		fmt.Printf("  Orphans pruned:  %d\n", res.OrphansPruned)
	}
	fmt.Printf("  Duration:        %s\n", res.Duration.Round(10*time.Millisecond))
	fmt.Printf("Output: %s\n", v.DistDir())

	return nil
}

func hasSecureContent(contentDir string) bool {
	var found bool
	_ = filepath.WalkDir(contentDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || found {
			return nil
		}
		if d.IsDir() && strings.EqualFold(d.Name(), "secure") && path != contentDir {
			found = true
			return filepath.SkipDir
		}
		return nil
	})
	return found
}
