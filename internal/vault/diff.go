package vault

import (
	"fmt"
	"path"
	"sort"
	"strings"
)

// ActionType defines the classification of a planned file reconciliation action.
type ActionType string

const (
	ActionNoop             ActionType = "NOOP"
	ActionCreate           ActionType = "CREATE"
	ActionDelete           ActionType = "DELETE"
	ActionModifyContent    ActionType = "MODIFY_CONTENT"
	ActionMove             ActionType = "MOVE"
	ActionRename           ActionType = "RENAME"
	ActionMoveAndRename    ActionType = "MOVE_AND_RENAME"
	ActionSanitizeStem     ActionType = "SANITIZE_STEM"
	ActionSanitizePath     ActionType = "SANITIZE_PATH"
	ActionResolveCollision ActionType = "RESOLVE_COLLISION"
)

// FileAction describes a planned mutation or state transition for a single file.
type FileAction struct {
	Type       ActionType `json:"type"`
	SrcRelPath string     `json:"src_rel_path,omitempty"` // Empty on CREATE
	DstRelPath string     `json:"dst_rel_path,omitempty"` // Empty on DELETE
	OldStem    string     `json:"old_stem,omitempty"`
	NewStem    string     `json:"new_stem,omitempty"`
	SHA256     string     `json:"sha256"`
	IsMedia    bool       `json:"is_media"`
	IsSecure   bool       `json:"is_secure"`
	Reason     string     `json:"reason"`
}

// DiskRename returns the source and destination paths if this action requires
// a physical file rename or relocation on disk.
func (a FileAction) DiskRename() (src, dst string, ok bool) {
	if a.SrcRelPath != "" && a.DstRelPath != "" && a.SrcRelPath != a.DstRelPath {
		return a.SrcRelPath, a.DstRelPath, true
	}
	return "", "", false
}

// LedgerFile encapsulates historical file state retrieved from the ledger.
type LedgerFile struct {
	RelPath           string `json:"rel_path"`
	CanonicalFilename string `json:"canonical_filename"`
	Stem              string `json:"stem"`
	Ext               string `json:"ext"`
	SHA256            string `json:"sha256"`
	IsMedia           bool   `json:"is_media"`
	IsSecure          bool   `json:"is_secure"`
}

// RenameOp represents a planned disk rename with source, destination, and rationale.
type RenameOp struct {
	SrcRelPath string     `json:"src_rel_path"`
	DstRelPath string     `json:"dst_rel_path"`
	ActionType ActionType `json:"action_type"`
	Reason     string     `json:"reason"`
}

// DiffPlan encapsulates the computed identity mutations, collisions, and relocation maps.
type DiffPlan struct {
	Actions             []FileAction        `json:"actions"`
	Collisions          map[string][]string `json:"collisions,omitempty"` // canonical_filename -> []rel_path
	RelocationMap       map[string]string   `json:"relocation_map"`       // old_rel or old_canonical -> final_rel
	CanonicalToFinalRel map[string]string   `json:"canonical_to_final_rel"`
	UnmatchedDisk       []string            `json:"unmatched_disk,omitempty"`
	UnmatchedLedger     []string            `json:"unmatched_ledger,omitempty"`
}

// HasMutations returns true if any action requires a state change or disk mutation.
func (p *DiffPlan) HasMutations() bool {
	for _, a := range p.Actions {
		if a.Type != ActionNoop {
			return true
		}
	}
	return false
}

// DiskRenames returns all planned disk renames where source and destination paths differ.
func (p *DiffPlan) DiskRenames() []RenameOp {
	var renames []RenameOp
	for _, a := range p.Actions {
		if src, dst, ok := a.DiskRename(); ok {
			renames = append(renames, RenameOp{
				SrcRelPath: src,
				DstRelPath: dst,
				ActionType: a.Type,
				Reason:     a.Reason,
			})
		}
	}
	return renames
}

// ResolveCollisionStem returns candidate stem with the lowest positive integer suffix
// (e.g. 'energy-1') such that candidate + ext does not exist in allocatedFilenames.
func ResolveCollisionStem(baseStem, ext string, allocatedFilenames map[string]struct{}) string {
	counter := 1
	for {
		candidateStem := fmt.Sprintf("%s-%d", baseStem, counter)
		candidateFilename := candidateStem + ext
		if _, exists := allocatedFilenames[candidateFilename]; !exists {
			return candidateStem
		}
		counter++
	}
}

// ComputeDiff computes differences between physical disk scan results and ledger state.
// Implements the Kykloi Identity Decision Matrix: (P, S, H) -> (P', S', H').
func ComputeDiff(scanResult *ScanResult, ledgerFiles []LedgerFile) *DiffPlan {
	plan := &DiffPlan{
		Actions:             make([]FileAction, 0),
		Collisions:          make(map[string][]string),
		RelocationMap:       make(map[string]string),
		CanonicalToFinalRel: make(map[string]string),
		UnmatchedDisk:       make([]string, 0),
		UnmatchedLedger:     make([]string, 0),
	}

	if scanResult == nil {
		scanResult = &ScanResult{}
	}

	// Index ledger files
	dbFiles := make(map[string]LedgerFile, len(ledgerFiles))
	dbByStem := make(map[string]LedgerFile, len(ledgerFiles))
	dbByHash := make(map[string][]LedgerFile)

	for _, lf := range ledgerFiles {
		dbFiles[lf.RelPath] = lf
		dbByStem[lf.Stem] = lf
		dbByHash[lf.SHA256] = append(dbByHash[lf.SHA256], lf)
	}

	diskFiles := scanResult.Files
	diskByPath := make(map[string]ScannedFile, len(diskFiles))
	for _, df := range diskFiles {
		diskByPath[df.RelPath] = df
	}

	// Step 1: Detect canonical filename collisions across scanned disk files
	diskFilenames := make(map[string][]ScannedFile)
	for _, df := range diskFiles {
		diskFilenames[df.CanonicalFilename] = append(diskFilenames[df.CanonicalFilename], df)
	}

	for cName, occurrences := range diskFilenames {
		if len(occurrences) > 1 {
			paths := make([]string, len(occurrences))
			for i, o := range occurrences {
				paths[i] = o.RelPath
			}
			sort.Strings(paths)
			plan.Collisions[cName] = paths
		}
	}

	unmatchedDBPaths := make(map[string]struct{}, len(dbFiles))
	for p := range dbFiles {
		unmatchedDBPaths[p] = struct{}{}
	}

	unmatchedDiskPaths := make(map[string]struct{}, len(diskByPath))
	for p := range diskByPath {
		unmatchedDiskPaths[p] = struct{}{}
	}

	type matchPair struct {
		db   LedgerFile
		disk ScannedFile
	}
	var matchedPairs []matchPair

	// Step 2: Correlate exact path matches (P == P')
	for relPath := range diskByPath {
		if _, ok := unmatchedDBPaths[relPath]; ok {
			matchedPairs = append(matchedPairs, matchPair{
				db:   dbFiles[relPath],
				disk: diskByPath[relPath],
			})
			delete(unmatchedDBPaths, relPath)
			delete(unmatchedDiskPaths, relPath)
		}
	}

	// Step 3: Correlate moved files with identical content hash (H == H')
	for relPath := range unmatchedDiskPaths {
		diskRec := diskByPath[relPath]
		candidates := dbByHash[diskRec.SHA256]

		var availableCandidates []LedgerFile
		for _, c := range candidates {
			if _, ok := unmatchedDBPaths[c.RelPath]; ok {
				availableCandidates = append(availableCandidates, c)
			}
		}

		if len(availableCandidates) == 1 {
			chosen := availableCandidates[0]
			matchedPairs = append(matchedPairs, matchPair{db: chosen, disk: diskRec})
			delete(unmatchedDBPaths, chosen.RelPath)
			delete(unmatchedDiskPaths, relPath)
		} else if len(availableCandidates) > 1 {
			// Disambiguate by stem match
			var stemMatches []LedgerFile
			for _, c := range availableCandidates {
				if c.Stem == diskRec.Stem {
					stemMatches = append(stemMatches, c)
				}
			}
			if len(stemMatches) == 1 {
				chosen := stemMatches[0]
				matchedPairs = append(matchedPairs, matchPair{db: chosen, disk: diskRec})
				delete(unmatchedDBPaths, chosen.RelPath)
				delete(unmatchedDiskPaths, relPath)
			}
		}
	}

	// Step 4: Correlate moved files with modified content via Stem UID (S == S', H != H')
	for relPath := range unmatchedDiskPaths {
		diskRec := diskByPath[relPath]
		if dbRec, ok := dbByStem[diskRec.Stem]; ok {
			if _, exists := unmatchedDBPaths[dbRec.RelPath]; exists {
				matchedPairs = append(matchedPairs, matchPair{db: dbRec, disk: diskRec})
				delete(unmatchedDBPaths, dbRec.RelPath)
				delete(unmatchedDiskPaths, relPath)
			}
		}
	}

	// Track allocated canonical filenames to enforce global uniqueness across content/
	allocatedFilenames := make(map[string]struct{})

	// Sort matched pairs deterministically by (ModTime, RelPath)
	sort.Slice(matchedPairs, func(i, j int) bool {
		if matchedPairs[i].disk.ModTimeNs != matchedPairs[j].disk.ModTimeNs {
			return matchedPairs[i].disk.ModTimeNs < matchedPairs[j].disk.ModTimeNs
		}
		return matchedPairs[i].disk.RelPath < matchedPairs[j].disk.RelPath
	})

	// Evaluate correlated pairs
	for _, pair := range matchedPairs {
		dbRec := pair.db
		diskRec := pair.disk

		pMatch := dbRec.RelPath == diskRec.RelPath
		sMatch := dbRec.Stem == diskRec.Stem
		hMatch := dbRec.SHA256 == diskRec.SHA256

		canonicalStem := SlugifyStem(diskRec.Stem)
		canonicalFilename := canonicalStem + diskRec.Ext
		canonicalPath := SanitizePathSegments(diskRec.RelPath)

		needsStemSanitize := !IsValidStem(diskRec.Stem) || diskRec.Stem != canonicalStem
		needsPathSanitize := diskRec.RelPath != canonicalPath
		_, isColliding := allocatedFilenames[canonicalFilename]

		if pMatch && sMatch && hMatch {
			if isColliding || needsStemSanitize {
				targetStem := canonicalStem
				actionType := ActionSanitizeStem
				reason := "Stem violates archival specification."

				if isColliding {
					targetStem = ResolveCollisionStem(canonicalStem, diskRec.Ext, allocatedFilenames)
					actionType = ActionResolveCollision
					reason = fmt.Sprintf("Stem collision on %q resolved to %q.", canonicalStem, targetStem)
				}

				targetFilename := targetStem + diskRec.Ext
				allocatedFilenames[targetFilename] = struct{}{}

				dstPath := path.Join(path.Dir(diskRec.RelPath), targetFilename)
				if path.Dir(diskRec.RelPath) == "." {
					dstPath = targetFilename
				}

				plan.Actions = append(plan.Actions, FileAction{
					Type:       actionType,
					SrcRelPath: diskRec.RelPath,
					DstRelPath: dstPath,
					OldStem:    diskRec.Stem,
					NewStem:    targetStem,
					SHA256:     diskRec.SHA256,
					IsMedia:    diskRec.IsMedia,
					IsSecure:   diskRec.IsSecure,
					Reason:     reason,
				})
			} else if needsPathSanitize {
				allocatedFilenames[canonicalFilename] = struct{}{}
				plan.Actions = append(plan.Actions, FileAction{
					Type:       ActionSanitizePath,
					SrcRelPath: diskRec.RelPath,
					DstRelPath: canonicalPath,
					OldStem:    diskRec.Stem,
					NewStem:    diskRec.Stem,
					SHA256:     diskRec.SHA256,
					IsMedia:    diskRec.IsMedia,
					IsSecure:   diskRec.IsSecure,
					Reason:     "Directory path segments contain un-normalized characters.",
				})
			} else {
				allocatedFilenames[canonicalFilename] = struct{}{}
				plan.Actions = append(plan.Actions, FileAction{
					Type:       ActionNoop,
					SrcRelPath: diskRec.RelPath,
					DstRelPath: diskRec.RelPath,
					OldStem:    diskRec.Stem,
					NewStem:    diskRec.Stem,
					SHA256:     diskRec.SHA256,
					IsMedia:    diskRec.IsMedia,
					IsSecure:   diskRec.IsSecure,
					Reason:     "Identical to ledger state.",
				})
			}

		} else if pMatch && sMatch && !hMatch {
			allocatedFilenames[canonicalFilename] = struct{}{}
			plan.Actions = append(plan.Actions, FileAction{
				Type:       ActionModifyContent,
				SrcRelPath: diskRec.RelPath,
				DstRelPath: diskRec.RelPath,
				OldStem:    diskRec.Stem,
				NewStem:    diskRec.Stem,
				SHA256:     diskRec.SHA256,
				IsMedia:    diskRec.IsMedia,
				IsSecure:   diskRec.IsSecure,
				Reason:     "File content modified in place.",
			})

		} else if !pMatch && sMatch && hMatch {
			allocatedFilenames[canonicalFilename] = struct{}{}
			plan.Actions = append(plan.Actions, FileAction{
				Type:       ActionMove,
				SrcRelPath: dbRec.RelPath,
				DstRelPath: diskRec.RelPath,
				OldStem:    dbRec.Stem,
				NewStem:    diskRec.Stem,
				SHA256:     diskRec.SHA256,
				IsMedia:    diskRec.IsMedia,
				IsSecure:   diskRec.IsSecure,
				Reason:     fmt.Sprintf("Moved from %q to %q.", dbRec.RelPath, diskRec.RelPath),
			})

		} else if path.Dir(dbRec.RelPath) == path.Dir(diskRec.RelPath) && !sMatch && hMatch {
			allocatedFilenames[canonicalFilename] = struct{}{}
			plan.Actions = append(plan.Actions, FileAction{
				Type:       ActionRename,
				SrcRelPath: dbRec.RelPath,
				DstRelPath: diskRec.RelPath,
				OldStem:    dbRec.Stem,
				NewStem:    diskRec.Stem,
				SHA256:     diskRec.SHA256,
				IsMedia:    diskRec.IsMedia,
				IsSecure:   diskRec.IsSecure,
				Reason:     fmt.Sprintf("Renamed from %q to %q.", dbRec.Stem, diskRec.Stem),
			})

		} else if path.Dir(dbRec.RelPath) != path.Dir(diskRec.RelPath) && !sMatch && hMatch {
			allocatedFilenames[canonicalFilename] = struct{}{}
			plan.Actions = append(plan.Actions, FileAction{
				Type:       ActionMoveAndRename,
				SrcRelPath: dbRec.RelPath,
				DstRelPath: diskRec.RelPath,
				OldStem:    dbRec.Stem,
				NewStem:    diskRec.Stem,
				SHA256:     diskRec.SHA256,
				IsMedia:    diskRec.IsMedia,
				IsSecure:   diskRec.IsSecure,
				Reason:     fmt.Sprintf("Moved and renamed from %q.", dbRec.RelPath),
			})

		} else if !pMatch && sMatch && !hMatch {
			allocatedFilenames[canonicalFilename] = struct{}{}
			plan.Actions = append(plan.Actions, FileAction{
				Type:       ActionMove,
				SrcRelPath: dbRec.RelPath,
				DstRelPath: diskRec.RelPath,
				OldStem:    dbRec.Stem,
				NewStem:    diskRec.Stem,
				SHA256:     diskRec.SHA256,
				IsMedia:    diskRec.IsMedia,
				IsSecure:   diskRec.IsSecure,
				Reason:     fmt.Sprintf("Moved from %q and modified.", dbRec.RelPath),
			})
		}
	}

	// Step 5: Protect names of remaining unmatched DB files from collision theft
	for dbRelPath := range unmatchedDBPaths {
		dbRec := dbFiles[dbRelPath]
		allocatedFilenames[dbRec.CanonicalFilename] = struct{}{}
	}

	// Sort unmatched disk files deterministically
	sortedUnmatchedDisk := make([]string, 0, len(unmatchedDiskPaths))
	for p := range unmatchedDiskPaths {
		sortedUnmatchedDisk = append(sortedUnmatchedDisk, p)
	}
	sort.Slice(sortedUnmatchedDisk, func(i, j int) bool {
		pi, pj := sortedUnmatchedDisk[i], sortedUnmatchedDisk[j]
		if diskByPath[pi].ModTimeNs != diskByPath[pj].ModTimeNs {
			return diskByPath[pi].ModTimeNs < diskByPath[pj].ModTimeNs
		}
		return pi < pj
	})
	plan.UnmatchedDisk = sortedUnmatchedDisk

	// Step 6: Remaining unmatched disk files -> CREATE, SANITIZE, or RESOLVE_COLLISION
	for _, relPath := range sortedUnmatchedDisk {
		diskRec := diskByPath[relPath]
		canonicalStem := SlugifyStem(diskRec.Stem)
		canonicalFilename := canonicalStem + diskRec.Ext
		targetStem := canonicalStem
		isCollision := false

		if _, exists := allocatedFilenames[canonicalFilename]; exists {
			targetStem = ResolveCollisionStem(canonicalStem, diskRec.Ext, allocatedFilenames)
			isCollision = true
		}

		targetFilename := targetStem + diskRec.Ext
		allocatedFilenames[targetFilename] = struct{}{}

		canonicalPath := SanitizePathSegments(relPath)
		if targetStem != diskRec.Stem {
			dir := path.Dir(canonicalPath)
			if dir == "." {
				canonicalPath = targetFilename
			} else {
				canonicalPath = path.Join(dir, targetFilename)
			}
		}

		needsStemSanitize := !IsValidStem(diskRec.Stem) || diskRec.Stem != targetStem
		needsPathSanitize := diskRec.RelPath != canonicalPath

		if isCollision {
			plan.Actions = append(plan.Actions, FileAction{
				Type:       ActionResolveCollision,
				SrcRelPath: diskRec.RelPath,
				DstRelPath: canonicalPath,
				OldStem:    diskRec.Stem,
				NewStem:    targetStem,
				SHA256:     diskRec.SHA256,
				IsMedia:    diskRec.IsMedia,
				IsSecure:   diskRec.IsSecure,
				Reason:     fmt.Sprintf("Stem collision on %q resolved to %q.", canonicalStem, targetStem),
			})
		} else if needsStemSanitize || needsPathSanitize {
			actionType := ActionSanitizeStem
			reason := "New file on disk requires stem sanitization."
			if !needsStemSanitize && needsPathSanitize {
				actionType = ActionSanitizePath
				reason = "New file on disk requires directory path sanitization."
			}

			plan.Actions = append(plan.Actions, FileAction{
				Type:       actionType,
				SrcRelPath: diskRec.RelPath,
				DstRelPath: canonicalPath,
				OldStem:    diskRec.Stem,
				NewStem:    targetStem,
				SHA256:     diskRec.SHA256,
				IsMedia:    diskRec.IsMedia,
				IsSecure:   diskRec.IsSecure,
				Reason:     reason,
			})
		} else {
			plan.Actions = append(plan.Actions, FileAction{
				Type:       ActionCreate,
				SrcRelPath: "",
				DstRelPath: diskRec.RelPath,
				OldStem:    "",
				NewStem:    diskRec.Stem,
				SHA256:     diskRec.SHA256,
				IsMedia:    diskRec.IsMedia,
				IsSecure:   diskRec.IsSecure,
				Reason:     "New file detected on disk.",
			})
		}
	}

	// Step 7: Remaining unmatched DB files -> DELETE
	sortedUnmatchedDB := make([]string, 0, len(unmatchedDBPaths))
	for p := range unmatchedDBPaths {
		sortedUnmatchedDB = append(sortedUnmatchedDB, p)
	}
	sort.Strings(sortedUnmatchedDB)
	plan.UnmatchedLedger = sortedUnmatchedDB

	for _, deletedRelPath := range sortedUnmatchedDB {
		dbRec := dbFiles[deletedRelPath]
		plan.Actions = append(plan.Actions, FileAction{
			Type:       ActionDelete,
			SrcRelPath: dbRec.RelPath,
			DstRelPath: "",
			OldStem:    dbRec.Stem,
			NewStem:    "",
			SHA256:     dbRec.SHA256,
			IsMedia:    dbRec.IsMedia,
			IsSecure:   dbRec.IsSecure,
			Reason:     "File removed from disk.",
		})
	}

	// Step 8: Build global relocation mapping
	for _, action := range plan.Actions {
		if action.Type != ActionDelete && action.DstRelPath != "" {
			finalP := action.DstRelPath
			ext := strings.ToLower(path.Ext(finalP))
			stem := strings.TrimSuffix(path.Base(finalP), path.Ext(finalP))
			if action.NewStem != "" {
				stem = action.NewStem
			}
			cStem := SlugifyStem(stem)
			cName := fmt.Sprintf("%s%s", cStem, ext)

			plan.CanonicalToFinalRel[cName] = finalP
			plan.RelocationMap[finalP] = finalP

			if action.SrcRelPath != "" {
				plan.RelocationMap[action.SrcRelPath] = finalP
				srcExt := strings.ToLower(path.Ext(action.SrcRelPath))
				srcStem := strings.TrimSuffix(path.Base(action.SrcRelPath), path.Ext(action.SrcRelPath))
				if action.OldStem != "" {
					srcStem = action.OldStem
				}
				srcCanonical := fmt.Sprintf("%s%s", SlugifyStem(srcStem), srcExt)
				plan.RelocationMap[srcCanonical] = finalP
			}
		}
	}

	return plan
}
