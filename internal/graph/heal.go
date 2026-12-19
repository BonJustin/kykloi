package graph

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/BonJustin/wyrdgewin/internal/vault"
)

// LinkPatch defines an exact byte-range text replacement in a markdown document.
type LinkPatch struct {
	SourceRelPath string `json:"source_rel_path"`
	StartChar     int    `json:"start_char"`
	EndChar       int    `json:"end_char"`
	OldTarget     string `json:"old_target"`
	NewTarget     string `json:"new_target"`
}

// BrokenLinkDiagnostic describes a broken link or security violation detected during healing analysis.
type BrokenLinkDiagnostic struct {
	SourceRelPath string `json:"source_rel_path"`
	LineNumber    int    `json:"line_number"`
	RawTarget     string `json:"raw_target"`
	SuggestedFix  string `json:"suggested_fix,omitempty"`
	Reason        string `json:"reason"`
	Category      string `json:"category"` // DEAD_LINK, BOUNDARY_VIOLATION
}

// HealingPlan aggregates planned link patches indexed by relative file path.
type HealingPlan struct {
	PatchesByFile map[string][]LinkPatch `json:"patches_by_file"`
}

// HasPatches returns true if the healing plan contains one or more patches.
func (p *HealingPlan) HasPatches() bool {
	if p == nil {
		return false
	}
	for _, patches := range p.PatchesByFile {
		if len(patches) > 0 {
			return true
		}
	}
	return false
}

// TotalPatchCount returns the sum total of planned patches across all files.
func (p *HealingPlan) TotalPatchCount() int {
	if p == nil {
		return 0
	}
	total := 0
	for _, patches := range p.PatchesByFile {
		total += len(patches)
	}
	return total
}

// DocumentReader abstracts document reading to support both live disk access and in-memory testing.
type DocumentReader interface {
	ReadDocument(relPath string) (string, error)
}

// OSDocumentReader reads markdown documents from disk relative to a root directory.
type OSDocumentReader struct {
	Root string
}

// ReadDocument reads the full content of relPath from disk under Root.
func (r OSDocumentReader) ReadDocument(relPath string) (string, error) {
	abs := filepath.Join(r.Root, filepath.FromSlash(relPath))
	b, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// PlanLinkHealing evaluates markdown files and plans exact byte-span patches
// for both inbound and outbound link relocations, while recording broken link diagnostics.
func PlanLinkHealing(
	reader DocumentReader,
	scannedFiles []vault.ScannedFile,
	relocationMap map[string]string,
	canonicalToFinalRel map[string]string,
	boundaryViolations []BoundaryViolation,
) (*HealingPlan, []BrokenLinkDiagnostic, error) {
	plan := &HealingPlan{
		PatchesByFile: make(map[string][]LinkPatch),
	}
	var diagnostics []BrokenLinkDiagnostic

	// Index boundary violations by source path, line number, and target
	boundaryViolationKeys := make(map[string]struct{}, len(boundaryViolations))
	for _, v := range boundaryViolations {
		if v.RawTarget != "" {
			boundaryViolationKeys[fmt.Sprintf("%s:%d:%s", v.SourceRelPath, v.LineNumber, v.RawTarget)] = struct{}{}
		} else if v.TargetCanonical != "" {
			boundaryViolationKeys[fmt.Sprintf("%s:%d:%s", v.SourceRelPath, v.LineNumber, v.TargetCanonical)] = struct{}{}
		} else {
			// Line-level fallback
			boundaryViolationKeys[fmt.Sprintf("%s:%d", v.SourceRelPath, v.LineNumber)] = struct{}{}
		}
	}

	for _, f := range scannedFiles {
		if f.IsMedia || (f.Ext != ".md" && f.Ext != ".markdown") {
			continue
		}

		content, err := reader.ReadDocument(f.RelPath)
		if err != nil {
			continue
		}

		links := ParseMarkdownLinks(content, f.CanonicalFilename)
		if len(links) == 0 {
			continue
		}

		var filePatches []LinkPatch
		finalSourceRel := f.RelPath
		if moved, ok := relocationMap[f.RelPath]; ok {
			finalSourceRel = moved
		}
		sourceDir := path.Dir(f.RelPath)

		for _, link := range links {
			// Skip links that are security boundary violations
			specificKey := fmt.Sprintf("%s:%d:%s", f.RelPath, link.LineNumber, link.RawTarget)
			canonicalKey := fmt.Sprintf("%s:%d:%s", f.RelPath, link.LineNumber, link.TargetCanonical)
			fallbackKey := fmt.Sprintf("%s:%d", f.RelPath, link.LineNumber)

			_, isSpecific := boundaryViolationKeys[specificKey]
			_, isCanonical := boundaryViolationKeys[canonicalKey]
			_, isFallback := boundaryViolationKeys[fallbackKey]

			if isSpecific || isCanonical || isFallback {
				diagnostics = append(diagnostics, BrokenLinkDiagnostic{
					SourceRelPath: f.RelPath,
					LineNumber:    link.LineNumber,
					RawTarget:     link.RawTarget,
					Reason:        "Security boundary violation (cross-context reference)",
					Category:      "BOUNDARY_VIOLATION",
				})
				continue
			}

			unquotedPath, err := url.PathUnescape(link.TargetPath)
			if err != nil {
				unquotedPath = link.TargetPath
			}

			var expectedRel string
			if sourceDir != "." && sourceDir != "/" {
				expectedRel = path.Clean(path.Join(sourceDir, unquotedPath))
			} else {
				expectedRel = path.Clean(unquotedPath)
			}

			// Resolve final target relative path
			finalTargetRel := ""
			if target, ok := relocationMap[expectedRel]; ok {
				finalTargetRel = target
			} else if target, ok := relocationMap[expectedRel+".md"]; ok {
				finalTargetRel = target
			} else if target, ok := canonicalToFinalRel[link.TargetCanonical]; ok {
				finalTargetRel = target
			} else if target, ok := relocationMap[link.TargetCanonical]; ok {
				finalTargetRel = target
			}

			if finalTargetRel == "" {
				diagnostics = append(diagnostics, BrokenLinkDiagnostic{
					SourceRelPath: f.RelPath,
					LineNumber:    link.LineNumber,
					RawTarget:     link.RawTarget,
					Reason:        "Target document or asset does not exist in vault",
					Category:      "DEAD_LINK",
				})
				continue
			}

			// Compute deterministic relative link from final source to final target
			newRel := ComputeRelativeLink(finalSourceRel, finalTargetRel)
			newFullTarget := fmt.Sprintf("%s%s", newRel, link.Suffix)

			if newFullTarget != link.RawTarget {
				formattedTarget := newFullTarget
				if link.HasAngleBrackets || strings.Contains(newFullTarget, " ") {
					formattedTarget = fmt.Sprintf("<%s>", newFullTarget)
				}

				filePatches = append(filePatches, LinkPatch{
					SourceRelPath: f.RelPath,
					StartChar:     link.StartChar,
					EndChar:       link.EndChar,
					OldTarget:     link.RawTarget,
					NewTarget:     formattedTarget,
				})
			}
		}

		if len(filePatches) > 0 {
			// Sort patches descending by StartChar to guarantee non-conflicting slices
			sort.Slice(filePatches, func(i, j int) bool {
				return filePatches[i].StartChar > filePatches[j].StartChar
			})

			// Overlap assertion: ensure no patch spans overlap
			for i := 0; i < len(filePatches)-1; i++ {
				later := filePatches[i]
				earlier := filePatches[i+1]
				if earlier.EndChar > later.StartChar {
					return nil, nil, fmt.Errorf(
						"patch collision detected in %q: span [%d:%d] overlaps with [%d:%d]",
						f.RelPath, earlier.StartChar, earlier.EndChar, later.StartChar, later.EndChar,
					)
				}
			}

			plan.PatchesByFile[f.RelPath] = filePatches
		}
	}

	return plan, diagnostics, nil
}

// ApplyPatchesToString applies a set of LinkPatches to document content.
// Patches are sorted descending by StartChar and applied from bottom to top,
// preserving preceding character offsets.
func ApplyPatchesToString(content string, patches []LinkPatch) (string, error) {
	if len(patches) == 0 {
		return content, nil
	}

	// Copy and sort descending
	sorted := make([]LinkPatch, len(patches))
	copy(sorted, patches)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].StartChar > sorted[j].StartChar
	})

	contentLen := len(content)

	// Validate bounds and check overlaps
	for i := 0; i < len(sorted); i++ {
		p := sorted[i]
		if p.StartChar < 0 || p.EndChar > contentLen || p.StartChar > p.EndChar {
			return "", fmt.Errorf("invalid patch bounds [%d:%d] for content length %d", p.StartChar, p.EndChar, contentLen)
		}
		if i < len(sorted)-1 {
			earlier := sorted[i+1]
			if earlier.EndChar > p.StartChar {
				return "", fmt.Errorf("overlapping patch spans: [%d:%d] overlaps with [%d:%d]",
					earlier.StartChar, earlier.EndChar, p.StartChar, p.EndChar)
			}
		}
	}

	// Apply bottom-up string slicing
	res := content
	for _, p := range sorted {
		res = res[:p.StartChar] + p.NewTarget + res[p.EndChar:]
	}

	return res, nil
}

// ApplyFilePatches applies patches in-place to absPath using an atomic temporary file.
func ApplyFilePatches(absPath string, patches []LinkPatch) error {
	if len(patches) == 0 {
		return nil
	}

	contentBytes, err := os.ReadFile(absPath)
	if err != nil {
		return fmt.Errorf("reading file for patching %q: %w", absPath, err)
	}

	patchedContent, err := ApplyPatchesToString(string(contentBytes), patches)
	if err != nil {
		return fmt.Errorf("applying patches to %q: %w", absPath, err)
	}

	dir := filepath.Dir(absPath)
	base := filepath.Base(absPath)
	tmpPath := filepath.Join(dir, fmt.Sprintf(".tmp_patch_%s_%s", randomHex(6), base))

	if err := os.WriteFile(tmpPath, []byte(patchedContent), 0644); err != nil {
		return fmt.Errorf("writing temporary patch file %q: %w", tmpPath, err)
	}

	if err := os.Rename(tmpPath, absPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("atomic rename failed from %q to %q: %w", tmpPath, absPath, err)
	}

	return nil
}

// ExecuteHealingPlan applies all staged patches across affected files under contentRoot.
func ExecuteHealingPlan(contentRoot string, plan *HealingPlan) (patchedFiles int, patchedLinks int, err error) {
	if plan == nil || !plan.HasPatches() {
		return 0, 0, nil
	}

	for relPath, patches := range plan.PatchesByFile {
		if len(patches) == 0 {
			continue
		}

		absPath := filepath.Join(contentRoot, filepath.FromSlash(relPath))
		if err := ApplyFilePatches(absPath, patches); err != nil {
			return patchedFiles, patchedLinks, fmt.Errorf("healing file %q: %w", relPath, err)
		}

		patchedFiles++
		patchedLinks += len(patches)
	}

	return patchedFiles, patchedLinks, nil
}

func randomHex(bytes int) string {
	b := make([]byte, bytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
