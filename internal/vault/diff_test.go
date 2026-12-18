package vault_test

import (
	"testing"
	"time"

	"github.com/BonJustin/wyrdgewin/internal/vault"
)

func TestComputeDiffNoopAndModify(t *testing.T) {
	now := time.Now()
	ledgerFiles := []vault.LedgerFile{
		{
			RelPath:           "notes/welcome.md",
			CanonicalFilename: "welcome.md",
			Stem:              "welcome",
			Ext:               ".md",
			SHA256:            "hash111",
		},
		{
			RelPath:           "notes/editing.md",
			CanonicalFilename: "editing.md",
			Stem:              "editing",
			Ext:               ".md",
			SHA256:            "hash222",
		},
	}

	scanned := &vault.ScanResult{
		Files: []vault.ScannedFile{
			{
				RelPath:           "notes/welcome.md",
				CanonicalFilename: "welcome.md",
				Stem:              "welcome",
				Ext:               ".md",
				SHA256:            "hash111", // Unchanged
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
			{
				RelPath:           "notes/editing.md",
				CanonicalFilename: "editing.md",
				Stem:              "editing",
				Ext:               ".md",
				SHA256:            "hash222-modified", // Modified
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
		},
	}

	plan := vault.ComputeDiff(scanned, ledgerFiles)
	if !plan.HasMutations() {
		t.Fatalf("expected plan to have mutations due to modified content")
	}

	actions := plan.Actions
	if len(actions) != 2 {
		t.Fatalf("expected 2 actions, got %d", len(actions))
	}

	actionMap := make(map[string]vault.FileAction)
	for _, a := range actions {
		actionMap[a.SrcRelPath] = a
	}

	welcomeAction, ok := actionMap["notes/welcome.md"]
	if !ok || welcomeAction.Type != vault.ActionNoop {
		t.Errorf("expected NOOP for welcome.md, got %+v", welcomeAction)
	}

	editAction, ok := actionMap["notes/editing.md"]
	if !ok || editAction.Type != vault.ActionModifyContent {
		t.Errorf("expected MODIFY_CONTENT for editing.md, got %+v", editAction)
	}
}

func TestComputeDiffMoveRenameAndMoveRename(t *testing.T) {
	now := time.Now()
	ledgerFiles := []vault.LedgerFile{
		{
			RelPath:           "drafts/alpha.md",
			CanonicalFilename: "alpha.md",
			Stem:              "alpha",
			Ext:               ".md",
			SHA256:            "hash-alpha",
		},
		{
			RelPath:           "notes/old-name.md",
			CanonicalFilename: "old-name.md",
			Stem:              "old-name",
			Ext:               ".md",
			SHA256:            "hash-beta",
		},
		{
			RelPath:           "inbox/raw.md",
			CanonicalFilename: "raw.md",
			Stem:              "raw",
			Ext:               ".md",
			SHA256:            "hash-gamma",
		},
	}

	scanned := &vault.ScanResult{
		Files: []vault.ScannedFile{
			// Moved to archive/alpha.md (same stem, same hash, different dir) -> MOVE
			{
				RelPath:           "archive/alpha.md",
				CanonicalFilename: "alpha.md",
				Stem:              "alpha",
				Ext:               ".md",
				SHA256:            "hash-alpha",
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
			// Renamed in same dir to notes/new-name.md (different stem, same hash, same dir) -> RENAME
			{
				RelPath:           "notes/new-name.md",
				CanonicalFilename: "new-name.md",
				Stem:              "new-name",
				Ext:               ".md",
				SHA256:            "hash-beta",
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
			// Moved and renamed to published/final.md -> MOVE_AND_RENAME
			{
				RelPath:           "published/final.md",
				CanonicalFilename: "final.md",
				Stem:              "final",
				Ext:               ".md",
				SHA256:            "hash-gamma",
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
		},
	}

	plan := vault.ComputeDiff(scanned, ledgerFiles)
	renames := plan.DiskRenames()
	if len(renames) != 3 {
		t.Fatalf("expected 3 disk renames, got %d", len(renames))
	}

	actionTypes := make(map[string]vault.ActionType)
	for _, a := range plan.Actions {
		actionTypes[a.DstRelPath] = a.Type
	}

	if actionTypes["archive/alpha.md"] != vault.ActionMove {
		t.Errorf("expected MOVE for archive/alpha.md, got %v", actionTypes["archive/alpha.md"])
	}
	if actionTypes["notes/new-name.md"] != vault.ActionRename {
		t.Errorf("expected RENAME for notes/new-name.md, got %v", actionTypes["notes/new-name.md"])
	}
	if actionTypes["published/final.md"] != vault.ActionMoveAndRename {
		t.Errorf("expected MOVE_AND_RENAME for published/final.md, got %v", actionTypes["published/final.md"])
	}

	// Verify RelocationMap
	if plan.RelocationMap["drafts/alpha.md"] != "archive/alpha.md" {
		t.Errorf("expected relocation for drafts/alpha.md -> archive/alpha.md, got %q", plan.RelocationMap["drafts/alpha.md"])
	}
	if plan.RelocationMap["old-name.md"] != "notes/new-name.md" {
		t.Errorf("expected canonical relocation for old-name.md -> notes/new-name.md, got %q", plan.RelocationMap["old-name.md"])
	}
}

func TestComputeDiffHashDisambiguation(t *testing.T) {
	now := time.Now()
	// Two distinct files in ledger with identical hash (e.g. empty or placeholder images)
	ledgerFiles := []vault.LedgerFile{
		{
			RelPath:           "notes/blank-a.md",
			CanonicalFilename: "blank-a.md",
			Stem:              "blank-a",
			Ext:               ".md",
			SHA256:            "empty-hash",
		},
		{
			RelPath:           "notes/blank-b.md",
			CanonicalFilename: "blank-b.md",
			Stem:              "blank-b",
			Ext:               ".md",
			SHA256:            "empty-hash",
		},
	}

	// Move blank-a to archive/blank-a.md
	scanned := &vault.ScanResult{
		Files: []vault.ScannedFile{
			{
				RelPath:           "archive/blank-a.md",
				CanonicalFilename: "blank-a.md",
				Stem:              "blank-a",
				Ext:               ".md",
				SHA256:            "empty-hash",
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
			{
				RelPath:           "notes/blank-b.md",
				CanonicalFilename: "blank-b.md",
				Stem:              "blank-b",
				Ext:               ".md",
				SHA256:            "empty-hash",
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
		},
	}

	plan := vault.ComputeDiff(scanned, ledgerFiles)
	for _, a := range plan.Actions {
		if a.DstRelPath == "archive/blank-a.md" && a.SrcRelPath != "notes/blank-a.md" {
			t.Errorf("expected blank-a to match notes/blank-a.md, got src: %s", a.SrcRelPath)
		}
	}
}

func TestComputeDiffCreateSanitizeAndCollision(t *testing.T) {
	now := time.Now()
	ledgerFiles := []vault.LedgerFile{
		{
			RelPath:           "notes/existing.md",
			CanonicalFilename: "existing.md",
			Stem:              "existing",
			Ext:               ".md",
			SHA256:            "hash-existing",
		},
	}

	scanned := &vault.ScanResult{
		Files: []vault.ScannedFile{
			// Unchanged
			{
				RelPath:           "notes/existing.md",
				CanonicalFilename: "existing.md",
				Stem:              "existing",
				Ext:               ".md",
				SHA256:            "hash-existing",
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
			// Clean new note -> CREATE
			{
				RelPath:           "notes/20261218120000-clean.md",
				CanonicalFilename: "20261218120000-clean.md",
				Stem:              "20261218120000-clean",
				Ext:               ".md",
				SHA256:            "hash-clean",
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
			// Note needing stem sanitization (capital letters, spaces) -> SANITIZE_STEM
			{
				RelPath:           "notes/My Dirty Note!.md",
				CanonicalFilename: "my-dirty-note.md",
				Stem:              "My Dirty Note!",
				Ext:               ".md",
				SHA256:            "hash-dirty",
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
			// Note colliding with 'existing.md' -> RESOLVE_COLLISION (existing-1.md)
			{
				RelPath:           "inbox/existing.md",
				CanonicalFilename: "existing.md",
				Stem:              "existing",
				Ext:               ".md",
				SHA256:            "hash-collision",
				ModTime:           now,
				ModTimeNs:         now.UnixNano(),
			},
		},
	}

	plan := vault.ComputeDiff(scanned, ledgerFiles)

	actionsBySrc := make(map[string]vault.FileAction)
	actionsByDst := make(map[string]vault.FileAction)
	for _, a := range plan.Actions {
		if a.SrcRelPath != "" {
			actionsBySrc[a.SrcRelPath] = a
		}
		if a.DstRelPath != "" {
			actionsByDst[a.DstRelPath] = a
		}
	}

	cleanAction, ok := actionsByDst["notes/20261218120000-clean.md"]
	if !ok || cleanAction.Type != vault.ActionCreate {
		t.Errorf("expected CREATE for clean note, got %+v", cleanAction)
	}

	dirtyAction, ok := actionsBySrc["notes/My Dirty Note!.md"]
	if !ok || dirtyAction.Type != vault.ActionSanitizeStem {
		t.Errorf("expected SANITIZE_STEM for dirty note, got %+v", dirtyAction)
	}
	if dirtyAction.DstRelPath != "notes/my-dirty-note.md" {
		t.Errorf("expected destination notes/my-dirty-note.md, got %q", dirtyAction.DstRelPath)
	}

	collisionAction, ok := actionsBySrc["inbox/existing.md"]
	if !ok || collisionAction.Type != vault.ActionResolveCollision {
		t.Errorf("expected RESOLVE_COLLISION for colliding note, got %+v", collisionAction)
	}
	if collisionAction.DstRelPath != "inbox/existing-1.md" {
		t.Errorf("expected destination inbox/existing-1.md, got %q", collisionAction.DstRelPath)
	}
}

func TestComputeDiffDelete(t *testing.T) {
	ledgerFiles := []vault.LedgerFile{
		{
			RelPath:           "notes/deleted-note.md",
			CanonicalFilename: "deleted-note.md",
			Stem:              "deleted-note",
			Ext:               ".md",
			SHA256:            "hash-deleted",
		},
	}

	// Empty disk scan
	scanned := &vault.ScanResult{
		Files: []vault.ScannedFile{},
	}

	plan := vault.ComputeDiff(scanned, ledgerFiles)
	if len(plan.Actions) != 1 {
		t.Fatalf("expected 1 action, got %d", len(plan.Actions))
	}

	action := plan.Actions[0]
	if action.Type != vault.ActionDelete {
		t.Errorf("expected DELETE action, got %v", action.Type)
	}
	if action.SrcRelPath != "notes/deleted-note.md" {
		t.Errorf("expected SrcRelPath notes/deleted-note.md, got %q", action.SrcRelPath)
	}
	if action.DstRelPath != "" {
		t.Errorf("expected empty DstRelPath on DELETE, got %q", action.DstRelPath)
	}
}
