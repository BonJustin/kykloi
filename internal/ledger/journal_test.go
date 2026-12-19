package ledger_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BonJustin/wyrdgewin/internal/ledger"
)

func TestJournalSession_NormalLifecycle(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "ledger.db")

	db, err := ledger.Open(dbPath)
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	renames := []ledger.JournalRenameOp{
		{SrcRelPath: "old.md", DstRelPath: "new.md"},
	}
	patches := map[string][]ledger.JournalPatch{
		"index.md": {
			{StartChar: 5, EndChar: 11, OldTarget: "old.md", NewTarget: "new.md"},
		},
	}

	session, err := ledger.BeginJournal(db, tmpDir, renames, patches)
	if err != nil {
		t.Fatalf("BeginJournal failed: %v", err)
	}

	if session.Stage != ledger.StageStaged {
		t.Errorf("expected stage %q, got %q", ledger.StageStaged, session.Stage)
	}

	// Verify uncommitted journal is visible in db
	uncommitted, err := db.GetUncommittedJournal()
	if err != nil {
		t.Fatalf("GetUncommittedJournal failed: %v", err)
	}
	if uncommitted == nil || uncommitted.ID != session.ID {
		t.Fatalf("expected uncommitted session id %d, got %v", session.ID, uncommitted)
	}

	if err := session.MarkRenamed(); err != nil {
		t.Fatalf("MarkRenamed failed: %v", err)
	}
	if session.Stage != ledger.StageRenamed {
		t.Errorf("expected stage %q, got %q", ledger.StageRenamed, session.Stage)
	}

	if err := session.MarkPatched(); err != nil {
		t.Fatalf("MarkPatched failed: %v", err)
	}
	if session.Stage != ledger.StagePatched {
		t.Errorf("expected stage %q, got %q", ledger.StagePatched, session.Stage)
	}

	if err := session.Commit(); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}
	if session.Stage != ledger.StageCommitted {
		t.Errorf("expected stage %q, got %q", ledger.StageCommitted, session.Stage)
	}

	// After commit, uncommitted journal should be nil
	uncommitted, err = db.GetUncommittedJournal()
	if err != nil {
		t.Fatal(err)
	}
	if uncommitted != nil {
		t.Errorf("expected nil uncommitted journal after commit, got %+v", uncommitted)
	}
}

func TestRecoverUncommittedJournal_NoJournal(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "ledger.db")

	db, err := ledger.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	recovered, sessionID, err := ledger.RecoverUncommittedJournal(tmpDir, db)
	if err != nil {
		t.Fatalf("unexpected error during recovery: %v", err)
	}
	if recovered {
		t.Errorf("expected recovered=false, got true (session %s)", sessionID)
	}
}

func TestRecoverUncommittedJournal_SimulateCrashDuringRenames(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	dbPath := filepath.Join(tmpDir, "ledger.db")

	if err := os.MkdirAll(contentDir, 0755); err != nil {
		t.Fatal(err)
	}

	db, err := ledger.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Setup initial files
	file1Src := filepath.Join(contentDir, "note1.md")
	file2Src := filepath.Join(contentDir, "note2.md")
	if err := os.WriteFile(file1Src, []byte("# Note 1"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file2Src, []byte("# Note 2"), 0644); err != nil {
		t.Fatal(err)
	}

	// Simulate half-completed renames: file1 was renamed before crash, file2 was not
	file1Dst := filepath.Join(contentDir, "renamed1.md")
	file2Dst := filepath.Join(contentDir, "renamed2.md")
	if err := os.Rename(file1Src, file1Dst); err != nil {
		t.Fatal(err)
	}

	renames := []ledger.JournalRenameOp{
		{SrcRelPath: "note1.md", DstRelPath: "renamed1.md"},
		{SrcRelPath: "note2.md", DstRelPath: "renamed2.md"},
	}
	renamesJSON, _ := json.Marshal(renames)

	// Stage the journal at STAGED to simulate an interrupted run
	sessionID := "test_crash_renames"
	_, err = db.StageJournal(sessionID, string(renamesJSON), "{}")
	if err != nil {
		t.Fatalf("failed to stage journal: %v", err)
	}

	// Execute recovery
	recovered, recSessionID, err := ledger.RecoverUncommittedJournal(contentDir, db)
	if err != nil {
		t.Fatalf("RecoverUncommittedJournal failed: %v", err)
	}
	if !recovered || recSessionID != sessionID {
		t.Fatalf("expected recovered=true for %s, got %v (%s)", sessionID, recovered, recSessionID)
	}

	// Verify both destination files exist and source files are gone
	if _, err := os.Stat(file1Dst); err != nil {
		t.Errorf("expected %s to exist: %v", file1Dst, err)
	}
	if _, err := os.Stat(file2Dst); err != nil {
		t.Errorf("expected %s to exist: %v", file2Dst, err)
	}
	if _, err := os.Stat(file2Src); err == nil {
		t.Errorf("expected %s to be gone after recovery", file2Src)
	}

	// Verify journal was committed
	uncommitted, err := db.GetUncommittedJournal()
	if err != nil {
		t.Fatal(err)
	}
	if uncommitted != nil {
		t.Errorf("expected journal to be cleared after recovery, got %+v", uncommitted)
	}
}

func TestRecoverUncommittedJournal_SimulateCrashDuringPatches(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	dbPath := filepath.Join(tmpDir, "ledger.db")

	if err := os.MkdirAll(contentDir, 0755); err != nil {
		t.Fatal(err)
	}

	db, err := ledger.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Setup markdown document with an unhealed link
	docPath := filepath.Join(contentDir, "index.md")
	content := "# Index\nSee [link](old-name.md) here."
	if err := os.WriteFile(docPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// Target span: "old-name.md" starts at char 19, ends at char 30
	startIdx := strings.Index(content, "old-name.md")
	endIdx := startIdx + len("old-name.md")

	patches := map[string][]ledger.JournalPatch{
		"index.md": {
			{
				StartChar: startIdx,
				EndChar:   endIdx,
				OldTarget: "old-name.md",
				NewTarget: "20261214-new-name.md",
			},
		},
	}
	patchesJSON, _ := json.Marshal(patches)

	// Stage journal and advance to RENAMED to simulate crash right after physical renames
	sessionID := "test_crash_patches"
	jid, err := db.StageJournal(sessionID, "[]", string(patchesJSON))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateJournalStage(jid, ledger.StageRenamed); err != nil {
		t.Fatal(err)
	}

	// Run recovery
	recovered, recSessionID, err := ledger.RecoverUncommittedJournal(contentDir, db)
	if err != nil {
		t.Fatalf("recovery failed: %v", err)
	}
	if !recovered || recSessionID != sessionID {
		t.Fatalf("expected recovered=true for %s, got %v (%s)", sessionID, recovered, recSessionID)
	}

	// Verify file content was patched
	updatedBytes, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	expected := "# Index\nSee [link](20261214-new-name.md) here."
	if string(updatedBytes) != expected {
		t.Errorf("expected patched content %q, got %q", expected, string(updatedBytes))
	}
}

func TestPruneOrphanTempFiles(t *testing.T) {
	tmpDir := t.TempDir()

	validFile := filepath.Join(tmpDir, "valid.md")
	tempPatchFile := filepath.Join(tmpDir, ".tmp_patch_abcdef_note.md")
	tempCaseFile := filepath.Join(tmpDir, ".tmp_case_1234_note.md")

	for _, p := range []string{validFile, tempPatchFile, tempCaseFile} {
		if err := os.WriteFile(p, []byte("data"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	pruned, err := ledger.PruneOrphanTempFiles(tmpDir)
	if err != nil {
		t.Fatalf("PruneOrphanTempFiles failed: %v", err)
	}
	if pruned != 2 {
		t.Errorf("expected 2 pruned files, got %d", pruned)
	}

	if _, err := os.Stat(validFile); err != nil {
		t.Errorf("valid file was accidentally removed: %v", err)
	}
	if _, err := os.Stat(tempPatchFile); err == nil {
		t.Errorf("tempPatchFile was not removed")
	}
	if _, err := os.Stat(tempCaseFile); err == nil {
		t.Errorf("tempCaseFile was not removed")
	}
}

func TestPruneEmptyDirectories(t *testing.T) {
	tmpDir := t.TempDir()
	emptyNested := filepath.Join(tmpDir, "a", "b", "c")
	nonEmpty := filepath.Join(tmpDir, "x", "y")

	if err := os.MkdirAll(emptyNested, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(nonEmpty, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nonEmpty, "file.txt"), []byte("ok"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := ledger.PruneEmptyDirectories(tmpDir); err != nil {
		t.Fatalf("PruneEmptyDirectories failed: %v", err)
	}

	// a/b/c should be removed
	if _, err := os.Stat(filepath.Join(tmpDir, "a")); err == nil {
		t.Errorf("expected empty dir hierarchy 'a' to be removed")
	}
	// x/y should remain because it contains file.txt
	if _, err := os.Stat(nonEmpty); err != nil {
		t.Errorf("non-empty dir was removed: %v", err)
	}
}
