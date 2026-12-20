package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BonJustin/kykloi/internal/graph"
	"github.com/BonJustin/kykloi/internal/ledger"
	"github.com/BonJustin/kykloi/internal/vault"
)

func runNormalize(vaultRoot string, args []string) error {
	fs := flag.NewFlagSet("normalize", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "Preview planned mutations without modifying files")
	fs.BoolVar(dryRun, "n", false, "Preview planned mutations (shorthand)")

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

	// 0. Automatic crash recovery check
	recovered, sessionID, err := ledger.RecoverUncommittedJournal(v.ContentDir(), db)
	if err != nil {
		return fmt.Errorf("crash recovery check: %w", err)
	}
	if recovered {
		fmt.Printf("Notice: recovered interrupted mutation session %s\n", sessionID)
	}

	statCache, err := db.LoadStatCache()
	if err != nil {
		return fmt.Errorf("loading stat cache: %w", err)
	}

	scanResult, err := v.Scan(statCache)
	if err != nil {
		return fmt.Errorf("scanning vault: %w", err)
	}

	ledgerFiles, err := db.FilesSnapshot()
	if err != nil {
		return fmt.Errorf("snapshotting ledger: %w", err)
	}

	diffPlan := vault.ComputeDiff(scanResult, ledgerFiles)

	// Collect boundary violations
	profiles := make([]graph.FileSecurityProfile, len(scanResult.Files))
	for i, f := range scanResult.Files {
		profiles[i] = graph.FileSecurityProfile{
			RelPath:           f.RelPath,
			CanonicalFilename: f.CanonicalFilename,
			Stem:              f.Stem,
			IsMedia:           f.IsMedia,
			IsSecure:          f.IsSecure,
		}
	}
	resolver := graph.BuildTargetResolver(profiles)
	reader := graph.OSDocumentReader{Root: v.ContentDir()}

	var boundaryViolations []graph.BoundaryViolation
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
		boundaryViolations = append(boundaryViolations, violations...)
	}

	healingPlan, brokenDiags, err := graph.PlanLinkHealing(
		reader,
		scanResult.Files,
		diffPlan.RelocationMap,
		diffPlan.CanonicalToFinalRel,
		boundaryViolations,
	)
	if err != nil {
		return fmt.Errorf("planning link healing: %w", err)
	}

	diskRenames := diffPlan.DiskRenames()
	totalPatches := healingPlan.TotalPatchCount()

	if *dryRun {
		fmt.Printf("--- Dry Run: Normalization Plan for %s ---\n", v.Root)
		fmt.Printf("Planned file renames: %d\n", len(diskRenames))
		for _, op := range diskRenames {
			fmt.Printf("  RENAME [%s]: %s -> %s (%s)\n", op.ActionType, op.SrcRelPath, op.DstRelPath, op.Reason)
		}

		fmt.Printf("\nPlanned link patches: %d across %d files\n", totalPatches, len(healingPlan.PatchesByFile))
		for file, patches := range healingPlan.PatchesByFile {
			for _, p := range patches {
				fmt.Printf("  PATCH %s: %s -> %s\n", file, p.OldTarget, p.NewTarget)
			}
		}

		if len(brokenDiags) > 0 {
			fmt.Printf("\nDiagnostics (%d dead links or boundary violations detected):\n", len(brokenDiags))
			for _, d := range brokenDiags {
				fmt.Printf("  - %s:%d: %s (%s)\n", d.SourceRelPath, d.LineNumber, d.RawTarget, d.Reason)
			}
		}

		return nil
	}

	// Live Execution
	if len(diskRenames) == 0 && totalPatches == 0 {
		fmt.Println("Vault is already normalized. Zero mutations needed.")
		return nil
	}

	// 1. Stage the write-ahead journal before touching files on disk
	jRenames := make([]ledger.JournalRenameOp, len(diskRenames))
	for i, op := range diskRenames {
		jRenames[i] = ledger.JournalRenameOp{
			SrcRelPath: op.SrcRelPath,
			DstRelPath: op.DstRelPath,
		}
	}

	jPatches := make(map[string][]ledger.JournalPatch, len(healingPlan.PatchesByFile))
	for f, patches := range healingPlan.PatchesByFile {
		jpList := make([]ledger.JournalPatch, len(patches))
		for i, p := range patches {
			jpList[i] = ledger.JournalPatch{
				StartChar: p.StartChar,
				EndChar:   p.EndChar,
				OldTarget: p.OldTarget,
				NewTarget: p.NewTarget,
			}
		}
		jPatches[f] = jpList
	}

	journalSession, err := ledger.BeginJournal(db, v.ContentDir(), jRenames, jPatches)
	if err != nil {
		return fmt.Errorf("initializing write-ahead journal: %w", err)
	}

	// 2. Execute physical disk renames
	for _, op := range diskRenames {
		srcAbs := filepath.Join(v.ContentDir(), filepath.FromSlash(op.SrcRelPath))
		dstAbs := filepath.Join(v.ContentDir(), filepath.FromSlash(op.DstRelPath))

		if err := os.MkdirAll(filepath.Dir(dstAbs), 0755); err != nil {
			return fmt.Errorf("creating parent dir for %s: %w", op.DstRelPath, err)
		}

		if err := os.Rename(srcAbs, dstAbs); err != nil {
			return fmt.Errorf("renaming %s -> %s: %w", op.SrcRelPath, op.DstRelPath, err)
		}
	}
	_ = ledger.PruneEmptyDirectories(v.ContentDir())

	if err := journalSession.MarkRenamed(); err != nil {
		return fmt.Errorf("advancing journal to RENAMED: %w", err)
	}

	// 3. Execute atomic in-place link patches
	patchedFiles, patchedLinks, err := graph.ExecuteHealingPlan(v.ContentDir(), healingPlan)
	if err != nil {
		return fmt.Errorf("executing link healing patches: %w", err)
	}

	if err := journalSession.MarkPatched(); err != nil {
		return fmt.Errorf("advancing journal to PATCHED: %w", err)
	}

	// 4. Update ledger database state & commit
	freshScan, err := v.Scan(nil)
	if err == nil {
		if dbFiles, err := db.GetAllFiles(); err == nil {
			var deletedPaths []string
			for p := range dbFiles {
				if _, exists := freshScan.FilesByPath[p]; !exists {
					deletedPaths = append(deletedPaths, p)
				}
			}
			if len(deletedPaths) > 0 {
				sort.Strings(deletedPaths)
				_ = db.DeleteFilesByPathsBatch(deletedPaths)
			}
		}

		canonicalToRel := make(map[string]string, len(freshScan.Files))
		currentCanonicals := make(map[string]struct{}, len(freshScan.Files))
		records := make([]ledger.FileRecord, 0, len(freshScan.Files))
		for _, f := range freshScan.Files {
			canonicalToRel[f.CanonicalFilename] = f.RelPath
			currentCanonicals[f.CanonicalFilename] = struct{}{}
			records = append(records, ledger.FileRecord{
				CanonicalFilename: f.CanonicalFilename,
				Stem:              f.Stem,
				Ext:               f.Ext,
				RelPath:           f.RelPath,
				SHA256:            f.SHA256,
				ModTimeNs:         f.ModTimeNs,
				Size:              f.Size,
				IsMedia:           f.IsMedia,
				IsSecure:          f.IsSecure,
			})
		}
		_ = db.UpsertFilesBatch(records)

		allLinks := make(map[string][]ledger.LinkRecord)
		for _, f := range freshScan.Files {
			if f.IsMedia {
				continue
			}
			if content, err := reader.ReadDocument(f.RelPath); err == nil {
				extracted := graph.ParseMarkdownLinks(content, f.CanonicalFilename)
				allLinks[f.CanonicalFilename] = graph.ToLinkRecords(extracted, canonicalToRel, currentCanonicals)
			}
		}
		if len(allLinks) > 0 {
			_ = db.ReplaceLinksBatch(allLinks)
		}
	}

	if err := journalSession.Commit(); err != nil {
		return fmt.Errorf("committing journal: %w", err)
	}

	fmt.Printf("Normalization complete:\n")
	fmt.Printf("  Renamed: %d files\n", len(diskRenames))
	fmt.Printf("  Patched: %d links across %d files\n", patchedLinks, patchedFiles)

	return nil
}
