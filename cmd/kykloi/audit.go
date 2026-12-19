package main

import (
	"flag"
	"fmt"
	"strings"

	"github.com/BonJustin/wyrdgewin/internal/graph"
	"github.com/BonJustin/wyrdgewin/internal/ledger"
	"github.com/BonJustin/wyrdgewin/internal/vault"
)

func runAudit(vaultRoot string, args []string) error {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}

	v, err := vault.Open(vaultRoot)
	if err != nil {
		return fmt.Errorf("resolving vault: %w", err)
	}

	// 1. Optional stat-cache from ledger & automatic recovery check
	var statCache vault.StatCache
	if db, err := ledger.Open(v.LedgerFile()); err == nil {
		defer db.Close()
		recovered, sessionID, err := ledger.RecoverUncommittedJournal(v.ContentDir(), db)
		if err == nil && recovered {
			fmt.Printf("Notice: recovered interrupted mutation session %s\n\n", sessionID)
		}
		if cache, err := db.LoadStatCache(); err == nil {
			statCache = cache
		}
	}

	// 2. Scan vault content
	scanResult, err := v.Scan(statCache)
	if err != nil {
		return fmt.Errorf("scanning vault: %w", err)
	}

	if len(scanResult.Files) == 0 {
		fmt.Printf("Vault at %s has no content files.\n", v.Root)
		return nil
	}

	// 3. Audit file stems
	var invalidStems []vault.ScannedFile
	for _, f := range scanResult.Files {
		if !vault.IsValidStem(f.Stem) {
			invalidStems = append(invalidStems, f)
		}
	}

	// 4. Build resolver & check boundary violations
	profiles := make([]graph.FileSecurityProfile, len(scanResult.Files))
	relocationMap := make(map[string]string, len(scanResult.Files)*2)
	canonicalMap := make(map[string]string, len(scanResult.Files))

	for i, f := range scanResult.Files {
		profiles[i] = graph.FileSecurityProfile{
			RelPath:           f.RelPath,
			CanonicalFilename: f.CanonicalFilename,
			Stem:              f.Stem,
			IsMedia:           f.IsMedia,
			IsSecure:          f.IsSecure,
		}
		relocationMap[f.RelPath] = f.RelPath
		canonicalMap[f.CanonicalFilename] = f.RelPath
		if strings.HasSuffix(f.RelPath, ".md") {
			relocationMap[strings.TrimSuffix(f.RelPath, ".md")] = f.RelPath
		}
	}

	resolver := graph.BuildTargetResolver(profiles)
	reader := graph.OSDocumentReader{Root: v.ContentDir()}

	var allBoundaryViolations []graph.BoundaryViolation
	for _, f := range scanResult.Files {
		if f.IsMedia {
			continue
		}
		content, err := reader.ReadDocument(f.RelPath)
		if err != nil {
			continue
		}
		links := graph.ParseMarkdownLinks(content, f.CanonicalFilename)
		violations := graph.AuditDocumentBoundaries(f.RelPath, f.IsSecure, links, resolver)
		allBoundaryViolations = append(allBoundaryViolations, violations...)
	}

	// 5. Audit link references (dead links & boundaries)
	_, linkDiags, err := graph.PlanLinkHealing(
		reader,
		scanResult.Files,
		relocationMap,
		canonicalMap,
		allBoundaryViolations,
	)
	if err != nil {
		return fmt.Errorf("auditing link references: %w", err)
	}

	var deadLinks []graph.BrokenLinkDiagnostic
	var boundaryDiags []graph.BrokenLinkDiagnostic
	for _, diag := range linkDiags {
		if diag.Category == "BOUNDARY_VIOLATION" {
			boundaryDiags = append(boundaryDiags, diag)
		} else {
			deadLinks = append(deadLinks, diag)
		}
	}

	// 6. Audit citations
	citeDiags, err := vault.AuditCitations(scanResult)
	if err != nil {
		return fmt.Errorf("auditing citations: %w", err)
	}

	// 7. Output report
	totalIssues := len(invalidStems) + len(deadLinks) + len(boundaryDiags) + len(citeDiags)

	fmt.Printf("Audit Report for %s\n", v.Root)
	fmt.Printf("Scanned %d files (%d cache hits, %d misses)\n\n",
		len(scanResult.Files), scanResult.CacheHits, scanResult.CacheMisses)

	if totalIssues == 0 {
		fmt.Println("Result: PASSED. Zero issues detected.")
		return nil
	}

	if len(invalidStems) > 0 {
		fmt.Printf("Invalid Filename Stems (%d):\n", len(invalidStems))
		for _, f := range invalidStems {
			fmt.Printf("  - %s (stem %q does not match canonical slug specification)\n", f.RelPath, f.Stem)
		}
		fmt.Println()
	}

	if len(deadLinks) > 0 {
		fmt.Printf("Dead Links (%d):\n", len(deadLinks))
		for _, d := range deadLinks {
			fmt.Printf("  - %s:%d: %s (%s)\n", d.SourceRelPath, d.LineNumber, d.RawTarget, d.Reason)
		}
		fmt.Println()
	}

	if len(boundaryDiags) > 0 {
		fmt.Printf("Security Boundary Violations (%d):\n", len(boundaryDiags))
		for _, b := range boundaryDiags {
			fmt.Printf("  - %s:%d: %s (%s)\n", b.SourceRelPath, b.LineNumber, b.RawTarget, b.Reason)
		}
		fmt.Println()
	}

	if len(citeDiags) > 0 {
		fmt.Printf("Citation Issues (%d):\n", len(citeDiags))
		for _, c := range citeDiags {
			fmt.Printf("  - %s:%d: @%s (%s)\n", c.SourceRelPath, c.LineNumber, c.CiteKey, c.Reason)
		}
		fmt.Println()
	}

	return fmt.Errorf("audit failed with %d integrity issue(s)", totalIssues)
}
