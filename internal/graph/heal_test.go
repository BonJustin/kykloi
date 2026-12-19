package graph_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BonJustin/wyrdgewin/internal/graph"
	"github.com/BonJustin/wyrdgewin/internal/vault"
)

type memoryReader map[string]string

func (m memoryReader) ReadDocument(relPath string) (string, error) {
	if content, ok := m[relPath]; ok {
		return content, nil
	}
	return "", os.ErrNotExist
}

func TestApplyPatchesToString(t *testing.T) {
	content := "Line 1: [Alpha](old-alpha.md)\nLine 2: [Beta](old-beta.md)"

	// Notice: old-beta.md is later in the string than old-alpha.md
	// Even if patches are provided in arbitrary order, ApplyPatchesToString sorts descending
	patches := []graph.LinkPatch{
		{
			StartChar: strings.Index(content, "old-alpha.md"),
			EndChar:   strings.Index(content, "old-alpha.md") + len("old-alpha.md"),
			NewTarget: "new-super-long-alpha.md",
		},
		{
			StartChar: strings.Index(content, "old-beta.md"),
			EndChar:   strings.Index(content, "old-beta.md") + len("old-beta.md"),
			NewTarget: "b.md",
		},
	}

	res, err := graph.ApplyPatchesToString(content, patches)
	if err != nil {
		t.Fatalf("ApplyPatchesToString failed: %v", err)
	}

	expected := "Line 1: [Alpha](new-super-long-alpha.md)\nLine 2: [Beta](b.md)"
	if res != expected {
		t.Errorf("expected:\n%s\ngot:\n%s", expected, res)
	}
}

func TestApplyPatchesToStringOverlappingError(t *testing.T) {
	content := "Hello [Link](target.md) World"
	patches := []graph.LinkPatch{
		{StartChar: 10, EndChar: 20, NewTarget: "a"},
		{StartChar: 15, EndChar: 25, NewTarget: "b"},
	}

	_, err := graph.ApplyPatchesToString(content, patches)
	if err == nil {
		t.Fatalf("expected error on overlapping patch spans, got nil")
	}
}

func TestPlanLinkHealing(t *testing.T) {
	sourceContent := `# Welcome
See [energy](notes/old-energy.md#sec-1) and [diagram](media/old-diagram.png).
Also [missing note](missing.md) and [secret](secure/secret.png).
`
	reader := memoryReader{
		"welcome.md": sourceContent,
	}

	scannedFiles := []vault.ScannedFile{
		{
			RelPath:           "welcome.md",
			CanonicalFilename: "welcome.md",
			Stem:              "welcome",
			Ext:               ".md",
			IsMedia:           false,
		},
	}

	relocationMap := map[string]string{
		"notes/old-energy.md":   "notes/energy-clean.md",
		"media/old-diagram.png": "assets/diagram.png",
		"welcome.md":            "welcome.md",
	}

	canonicalToFinalRel := map[string]string{
		"energy-clean.md": "notes/energy-clean.md",
		"diagram.png":     "assets/diagram.png",
	}

	boundaryViolations := []graph.BoundaryViolation{
		{
			SourceRelPath: "welcome.md",
			RawTarget:     "secure/secret.png",
			LineNumber:    3, // the [secret](secure/secret.png) link on line 3
		},
	}

	plan, diagnostics, err := graph.PlanLinkHealing(
		reader,
		scannedFiles,
		relocationMap,
		canonicalToFinalRel,
		boundaryViolations,
	)
	if err != nil {
		t.Fatalf("PlanLinkHealing failed: %v", err)
	}

	if !plan.HasPatches() {
		t.Fatalf("expected plan to have patches")
	}

	patches := plan.PatchesByFile["welcome.md"]
	if len(patches) != 2 {
		t.Fatalf("expected 2 patches, got %d", len(patches))
	}

	// Verify patch targets
	targets := make(map[string]string)
	for _, p := range patches {
		targets[p.OldTarget] = p.NewTarget
	}

	// notes/old-energy.md#sec-1 -> notes/energy-clean.md#sec-1
	if targets["notes/old-energy.md#sec-1"] != "notes/energy-clean.md#sec-1" {
		t.Errorf("unexpected target for energy: %q", targets["notes/old-energy.md#sec-1"])
	}

	// media/old-diagram.png -> assets/diagram.png
	if targets["media/old-diagram.png"] != "assets/diagram.png" {
		t.Errorf("unexpected target for diagram: %q", targets["media/old-diagram.png"])
	}

	// Verify diagnostics
	if len(diagnostics) != 2 {
		t.Fatalf("expected 2 diagnostics (1 dead link, 1 boundary violation), got %d", len(diagnostics))
	}

	categories := make(map[string]int)
	for _, d := range diagnostics {
		categories[d.Category]++
	}
	if categories["DEAD_LINK"] != 1 || categories["BOUNDARY_VIOLATION"] != 1 {
		t.Errorf("unexpected diagnostics counts: %+v", categories)
	}
}

func TestApplyFilePatchesAndExecuteHealingPlan(t *testing.T) {
	tempDir := t.TempDir()
	relPath := "notes/doc.md"
	absPath := filepath.Join(tempDir, relPath)
	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	initialContent := `# Note
Link to [old](old_target.md).
`
	if err := os.WriteFile(absPath, []byte(initialContent), 0644); err != nil {
		t.Fatalf("failed to write initial file: %v", err)
	}

	startChar := strings.Index(initialContent, "old_target.md")
	endChar := startChar + len("old_target.md")

	plan := &graph.HealingPlan{
		PatchesByFile: map[string][]graph.LinkPatch{
			relPath: {
				{
					SourceRelPath: relPath,
					StartChar:     startChar,
					EndChar:       endChar,
					OldTarget:     "old_target.md",
					NewTarget:     "new_healed_target.md",
				},
			},
		},
	}

	patchedFiles, patchedLinks, err := graph.ExecuteHealingPlan(tempDir, plan)
	if err != nil {
		t.Fatalf("ExecuteHealingPlan failed: %v", err)
	}
	if patchedFiles != 1 || patchedLinks != 1 {
		t.Errorf("expected 1 file and 1 link patched, got %d files, %d links", patchedFiles, patchedLinks)
	}

	readBytes, err := os.ReadFile(absPath)
	if err != nil {
		t.Fatalf("failed to read patched file: %v", err)
	}

	expectedContent := `# Note
Link to [old](new_healed_target.md).
`
	if string(readBytes) != expectedContent {
		t.Errorf("expected content:\n%s\ngot:\n%s", expectedContent, string(readBytes))
	}

	// Verify no temporary files were left behind
	entries, _ := os.ReadDir(filepath.Dir(absPath))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".tmp_patch_") {
			t.Errorf("orphan temp patch file found: %s", e.Name())
		}
	}
}
