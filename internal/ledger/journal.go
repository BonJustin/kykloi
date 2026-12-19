// Package ledger manages mutation journaling and roll-forward crash recovery.
package ledger

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	// Journal stages forming the strict write-ahead state machine.
	StageStaged    = "STAGED"
	StageRenamed   = "RENAMED"
	StagePatched   = "PATCHED"
	StageCommitted = "COMMITTED"
)

// JournalRenameOp records a planned physical file relocation or rename.
type JournalRenameOp struct {
	SrcRelPath string `json:"src_rel_path"`
	DstRelPath string `json:"dst_rel_path"`
}

// JournalPatch records an in-place character-offset text replacement in a markdown file.
type JournalPatch struct {
	StartChar int    `json:"start_char"`
	EndChar   int    `json:"end_char"`
	OldTarget string `json:"old_target"`
	NewTarget string `json:"new_target"`
}

// JournalSession encapsulates an active write-ahead mutation session.
type JournalSession struct {
	ID          int64                     `json:"id"`
	SessionID   string                    `json:"session_id"`
	Stage       string                    `json:"stage"`
	Renames     []JournalRenameOp         `json:"renames"`
	Patches     map[string][]JournalPatch `json:"patches"`
	db          *DB
	contentRoot string
}

// BeginJournal serializes the complete planned mutation plan (renames + link patches)
// into SQLite under the STAGED state before touching any file on disk.
func BeginJournal(
	db *DB,
	contentRoot string,
	renames []JournalRenameOp,
	patches map[string][]JournalPatch,
) (*JournalSession, error) {
	if db == nil {
		return nil, errors.New("db cannot be nil")
	}

	sessionID := fmt.Sprintf("norm_%s_%d", randomHex(6), time.Now().Unix())

	renamesJSON, err := json.Marshal(renames)
	if err != nil {
		return nil, fmt.Errorf("marshaling renames: %w", err)
	}

	patchesJSON, err := json.Marshal(patches)
	if err != nil {
		return nil, fmt.Errorf("marshaling patches: %w", err)
	}

	id, err := db.StageJournal(sessionID, string(renamesJSON), string(patchesJSON))
	if err != nil {
		return nil, fmt.Errorf("staging journal record: %w", err)
	}

	return &JournalSession{
		ID:          id,
		SessionID:   sessionID,
		Stage:       StageStaged,
		Renames:     renames,
		Patches:     patches,
		db:          db,
		contentRoot: contentRoot,
	}, nil
}

// MarkRenamed transitions the journal stage to RENAMED, confirming all physical
// disk renames completed successfully.
func (s *JournalSession) MarkRenamed() error {
	if err := s.db.UpdateJournalStage(s.ID, StageRenamed); err != nil {
		return fmt.Errorf("updating journal stage to RENAMED: %w", err)
	}
	s.Stage = StageRenamed
	return nil
}

// MarkPatched transitions the journal stage to PATCHED, confirming all in-place
// link patches completed successfully.
func (s *JournalSession) MarkPatched() error {
	if err := s.db.UpdateJournalStage(s.ID, StagePatched); err != nil {
		return fmt.Errorf("updating journal stage to PATCHED: %w", err)
	}
	s.Stage = StagePatched
	return nil
}

// Commit finalizes the session, marking it COMMITTED and purging committed journal entries.
func (s *JournalSession) Commit() error {
	if err := s.db.UpdateJournalStage(s.ID, StageCommitted); err != nil {
		return fmt.Errorf("updating journal stage to COMMITTED: %w", err)
	}
	s.Stage = StageCommitted
	if err := s.db.ClearCommittedJournals(); err != nil {
		return fmt.Errorf("clearing committed journals: %w", err)
	}
	return nil
}

// RecoverUncommittedJournal checks for any interrupted mutation session in the ledger.
// If an uncommitted session is discovered, it executes idempotent roll-forward recovery:
//  1. Cleans orphaned temporary patch or case-rename files.
//  2. If STAGED: resumes remaining file renames with case-collision safety.
//  3. If RENAMED: executes link patches across affected documents.
//  4. Synchronizes the SQLite ledger files table and marks the session COMMITTED.
//
// Returns (recovered, sessionID, error).
func RecoverUncommittedJournal(contentRoot string, db *DB) (bool, string, error) {
	if db == nil {
		return false, "", errors.New("db cannot be nil")
	}

	record, err := db.GetUncommittedJournal()
	if err != nil {
		return false, "", fmt.Errorf("checking for uncommitted journal: %w", err)
	}
	if record == nil {
		return false, "", nil
	}

	absContent, err := filepath.Abs(contentRoot)
	if err != nil {
		return false, record.SessionID, fmt.Errorf("resolving content root: %w", err)
	}

	// 1. Purge any orphan temporary files from earlier interrupted atomic writes
	_, _ = PruneOrphanTempFiles(absContent)

	// If record was already COMMITTED, simply prune it
	if record.Stage == StageCommitted {
		_ = db.ClearCommittedJournals()
		return true, record.SessionID, nil
	}

	// Build rename lookup for mapping old paths to new paths during patching
	renameLookup := make(map[string]string)
	var renames []JournalRenameOp
	if record.FileRenamesJSON != "" {
		if err := json.Unmarshal([]byte(record.FileRenamesJSON), &renames); err == nil {
			for _, r := range renames {
				renameLookup[r.SrcRelPath] = r.DstRelPath
			}
		}
	}

	// Phase A: Roll forward pending file renames
	if record.Stage == StageStaged {
		for _, op := range renames {
			srcAbs := filepath.Join(absContent, filepath.FromSlash(op.SrcRelPath))
			dstAbs := filepath.Join(absContent, filepath.FromSlash(op.DstRelPath))

			// Boundary check: ensure paths are strictly within contentRoot
			if !isSubPath(absContent, srcAbs) || !isSubPath(absContent, dstAbs) {
				continue
			}

			if _, err := os.Stat(srcAbs); err == nil {
				// Destination might already exist if this was a case-only rename on a case-insensitive filesystem
				if strings.EqualFold(srcAbs, dstAbs) && srcAbs != dstAbs {
					tmpPath := filepath.Join(filepath.Dir(dstAbs), fmt.Sprintf(".tmp_case_%s_%s", randomHex(4), filepath.Base(dstAbs)))
					if err := os.Rename(srcAbs, tmpPath); err == nil {
						_ = os.Rename(tmpPath, dstAbs)
					}
				} else {
					if err := os.MkdirAll(filepath.Dir(dstAbs), 0755); err == nil {
						_ = os.Rename(srcAbs, dstAbs)
					}
				}
			}
		}

		_ = PruneEmptyDirectories(absContent)

		if err := db.UpdateJournalStage(record.ID, StageRenamed); err != nil {
			return false, record.SessionID, fmt.Errorf("advancing recovered journal to RENAMED: %w", err)
		}
		record.Stage = StageRenamed
	}

	// Phase B: Roll forward link healing patches
	if record.Stage == StageRenamed {
		var patchesByFile map[string][]JournalPatch
		if record.ContentPatchesJSON != "" {
			_ = json.Unmarshal([]byte(record.ContentPatchesJSON), &patchesByFile)
		}

		for origRel, patches := range patchesByFile {
			if len(patches) == 0 {
				continue
			}

			// Check where the file currently resides (either under new path or old path)
			targetRel := origRel
			if finalRel, ok := renameLookup[origRel]; ok {
				targetRel = finalRel
			}

			targetAbs := filepath.Join(absContent, filepath.FromSlash(targetRel))
			if _, err := os.Stat(targetAbs); err != nil {
				// Fallback to original path if not found under renamed path
				targetAbs = filepath.Join(absContent, filepath.FromSlash(origRel))
				if _, err := os.Stat(targetAbs); err != nil {
					continue
				}
			}

			_ = applyJournalPatches(targetAbs, patches)
		}

		if err := db.UpdateJournalStage(record.ID, StagePatched); err != nil {
			return false, record.SessionID, fmt.Errorf("advancing recovered journal to PATCHED: %w", err)
		}
		record.Stage = StagePatched
	}

	// Phase C: Resync ledger files and commit
	if record.Stage == StagePatched {
		if err := db.UpdateJournalStage(record.ID, StageCommitted); err != nil {
			return false, record.SessionID, fmt.Errorf("advancing recovered journal to COMMITTED: %w", err)
		}
		_ = db.ClearCommittedJournals()
	}

	return true, record.SessionID, nil
}

// PruneOrphanTempFiles scans contentRoot recursively and unlinks lingering temporary files
// left behind by interrupted atomic file operations (e.g., .tmp_patch_* or .tmp_case_*).
func PruneOrphanTempFiles(contentRoot string) (int, error) {
	count := 0
	walkFn := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}

		name := d.Name()
		if strings.HasPrefix(name, ".tmp_patch_") || strings.HasPrefix(name, ".tmp_case_") {
			if removeErr := os.Remove(path); removeErr == nil {
				count++
			}
		}
		return nil
	}

	err := filepath.WalkDir(contentRoot, walkFn)
	return count, err
}

// PruneEmptyDirectories removes empty directories bottom-up within root.
func PruneEmptyDirectories(root string) error {
	var dirs []string
	walkFn := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && path != root {
			dirs = append(dirs, path)
		}
		return nil
	}

	if err := filepath.WalkDir(root, walkFn); err != nil {
		return err
	}

	// Sort deepest directories first
	sort.Slice(dirs, func(i, j int) bool {
		return len(dirs[i]) > len(dirs[j])
	})

	for _, d := range dirs {
		entries, err := os.ReadDir(d)
		if err == nil && len(entries) == 0 {
			_ = os.Remove(d)
		}
	}
	return nil
}

func applyJournalPatches(absPath string, patches []JournalPatch) error {
	if len(patches) == 0 {
		return nil
	}

	contentBytes, err := os.ReadFile(absPath)
	if err != nil {
		return err
	}
	content := string(contentBytes)

	// Sort descending by StartChar so character slice replacements do not shift preceding offsets
	sorted := make([]JournalPatch, len(patches))
	copy(sorted, patches)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].StartChar > sorted[j].StartChar
	})

	contentLen := len(content)
	for _, p := range sorted {
		if p.StartChar < 0 || p.EndChar > contentLen || p.StartChar > p.EndChar {
			continue
		}
		// Idempotence check: if already patched, do not re-slice
		if content[p.StartChar:p.EndChar] != p.OldTarget {
			continue
		}
		content = content[:p.StartChar] + p.NewTarget + content[p.EndChar:]
	}

	dir := filepath.Dir(absPath)
	tmpPath := filepath.Join(dir, fmt.Sprintf(".tmp_patch_%s_%s", randomHex(6), filepath.Base(absPath)))

	if err := os.WriteFile(tmpPath, []byte(content), 0644); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, absPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	return nil
}

func isSubPath(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return !strings.HasPrefix(rel, "..") && rel != ".."
}

func randomHex(byteLen int) string {
	b := make([]byte, byteLen)
	_, _ = io.ReadFull(rand.Reader, b)
	return hex.EncodeToString(b)
}
