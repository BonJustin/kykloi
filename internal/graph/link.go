// Package graph provides CommonMark link extraction, security boundary auditing,
// and in-place atomic markdown patch execution.
package graph

import (
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/BonJustin/wyrdgewin/internal/ledger"
	"github.com/BonJustin/wyrdgewin/internal/vault"
)

var (
	// Detects external protocols, protocol-relative URLs, or in-page anchors.
	externalOrAnchorRegex = regexp.MustCompile(`^(?:[a-zA-Z][a-zA-Z0-9+.-]*://|//|mailto:|tel:|#)`)

	// CommonMark link and image pattern:
	// Matches [label](url), [label](<url with spaces>), ![alt](img), and optional quoted title.
	linkOrImageRegex = regexp.MustCompile(
		`(!?\[((?:[^\[\]]|\\.)*)\])\(\s*(?:<([^>]+)>|([^\s\)\"']+(?:\s+[^\s\)\"']+)*))(?:\s+(?:"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'))?\s*\)`,
	)
)

// ExtractedLink represents a parsed Markdown hyperlink or embedded image reference.
type ExtractedLink struct {
	SourceCanonical  string `json:"source_canonical"`
	TargetCanonical  string `json:"target_canonical"`
	TargetStem       string `json:"target_stem"`
	RawTarget        string `json:"raw_target"`
	LineNumber       int    `json:"line_number"`
	IsImage          bool   `json:"is_image"`
	Label            string `json:"label"`
	TargetPath       string `json:"target_path"`
	Suffix           string `json:"suffix,omitempty"` // #anchor or ?query
	StartChar        int    `json:"start_char"`
	EndChar          int    `json:"end_char"`
	HasAngleBrackets bool   `json:"has_angle_brackets"`
}

// SplitTargetURL splits a raw link destination into its file path and fragment/query suffix.
// Example: '../notes/energy.md#first-law' -> ('../notes/energy.md', '#first-law')
func SplitTargetURL(rawTarget string) (pathPart, suffixPart string) {
	idx := strings.IndexAny(rawTarget, "#?")
	if idx >= 0 {
		return rawTarget[:idx], rawTarget[idx:]
	}
	return rawTarget, ""
}

// IsExternalOrAnchor returns true if the target URL is an external link or in-page anchor.
func IsExternalOrAnchor(target string) bool {
	clean := strings.TrimSpace(target)
	return externalOrAnchorRegex.MatchString(clean)
}

// ComputeRelativeLink calculates the canonical POSIX relative path from sourceRelPath to targetRelPath.
// Guaranteed deterministic forward-slash output across all host operating systems.
func ComputeRelativeLink(sourceRelPath, targetRelPath string) string {
	cleanedSrc := path.Clean(sourceRelPath)
	cleanedDst := path.Clean(targetRelPath)

	srcDir := path.Dir(cleanedSrc)
	if srcDir == "." || srcDir == "/" {
		return cleanedDst
	}

	srcParts := strings.Split(srcDir, "/")
	dstParts := strings.Split(cleanedDst, "/")

	// Find length of common directory prefix
	common := 0
	minLen := len(srcParts)
	if len(dstParts) < minLen {
		minLen = len(dstParts)
	}

	for i := 0; i < minLen; i++ {
		if srcParts[i] == dstParts[i] {
			common++
		} else {
			break
		}
	}

	var resultParts []string
	// Traverse up from source directory to common ancestor
	for i := common; i < len(srcParts); i++ {
		resultParts = append(resultParts, "..")
	}

	// Traverse down to target
	for i := common; i < len(dstParts); i++ {
		resultParts = append(resultParts, dstParts[i])
	}

	if len(resultParts) == 0 {
		return "."
	}

	return strings.Join(resultParts, "/")
}

// ParseMarkdownLinks extracts relative markdown links and embedded images with exact byte spans.
// It leverages vault.MaskCodeAndDelimiters to strictly ignore matches inside code blocks,
// inline backtick spans, and HTML comments.
func ParseMarkdownLinks(content, sourceCanonical string) []ExtractedLink {
	if content == "" {
		return nil
	}

	masked := vault.MaskCodeAndDelimiters(content)
	matches := linkOrImageRegex.FindAllStringSubmatchIndex(masked, -1)
	if len(matches) == 0 {
		return nil
	}

	var extracted []ExtractedLink

	for _, m := range matches {
		fullMatch := masked[m[0]:m[1]]
		isImage := strings.HasPrefix(fullMatch, "!")

		// Label (submatch index 2)
		var label string
		if m[4] >= 0 && m[5] >= 0 {
			label = masked[m[4]:m[5]]
		}

		var (
			rawURL           string
			startChar        int
			endChar          int
			hasAngleBrackets bool
		)

		// Group 3: Angle bracket URL <...>
		if m[6] >= 0 && m[7] >= 0 {
			rawURL = strings.TrimSpace(masked[m[6]:m[7]])
			// Include the '<' and '>' in the patch span
			startChar = m[6] - 1
			endChar = m[7] + 1
			hasAngleBrackets = true
		} else if m[8] >= 0 && m[9] >= 0 {
			// Group 4: Bare URL
			rawURL = strings.TrimSpace(masked[m[8]:m[9]])
			startChar = m[8]
			endChar = m[9]
		}

		if rawURL == "" || IsExternalOrAnchor(rawURL) {
			continue
		}

		pathPart, suffixPart := SplitTargetURL(rawURL)

		// Unquote percent-encoding (e.g. 'Math%20Notes/Matrix.md' -> 'Math Notes/Matrix.md')
		unquotedPath, err := url.PathUnescape(pathPart)
		if err != nil {
			unquotedPath = pathPart
		}

		cleanPath := path.Clean(unquotedPath)
		baseName := path.Base(cleanPath)
		ext := strings.ToLower(path.Ext(baseName))
		stem := strings.TrimSuffix(baseName, path.Ext(baseName))

		targetStem := vault.SlugifyStem(stem)
		if targetStem == "" {
			continue
		}

		if ext == "" {
			ext = ".md"
		}
		targetCanonical := fmt.Sprintf("%s%s", targetStem, ext)

		// Line number in original content
		lineNumber := strings.Count(content[:m[0]], "\n") + 1

		extracted = append(extracted, ExtractedLink{
			SourceCanonical:  sourceCanonical,
			TargetCanonical:  targetCanonical,
			TargetStem:       targetStem,
			RawTarget:        rawURL,
			LineNumber:       lineNumber,
			IsImage:          isImage,
			Label:            label,
			TargetPath:       pathPart,
			Suffix:           suffixPart,
			StartChar:        startChar,
			EndChar:          endChar,
			HasAngleBrackets: hasAngleBrackets,
		})
	}

	return extracted
}

// ToLinkRecords converts extracted links into SQLite LinkRecord objects,
// resolving target relative paths and flagging broken references.
func ToLinkRecords(
	extracted []ExtractedLink,
	targetRelMap map[string]string,
	currentCanonicals map[string]struct{},
) []ledger.LinkRecord {
	if len(extracted) == 0 {
		return nil
	}

	records := make([]ledger.LinkRecord, 0, len(extracted))
	for _, link := range extracted {
		isBroken := false
		if len(currentCanonicals) > 0 {
			if _, ok := currentCanonicals[link.TargetCanonical]; !ok {
				isBroken = true
			}
		}

		relTarget := link.TargetPath
		if targetRelMap != nil {
			if target, ok := targetRelMap[link.TargetCanonical]; ok {
				relTarget = target
			}
		}

		records = append(records, ledger.LinkRecord{
			SourceCanonical: link.SourceCanonical,
			TargetCanonical: link.TargetCanonical,
			TargetRelPath:   relTarget,
			RawTarget:       link.RawTarget,
			LineNumber:      link.LineNumber,
			StartChar:       link.StartChar,
			EndChar:         link.EndChar,
			IsImage:         link.IsImage,
			IsBroken:        isBroken,
		})
	}

	return records
}
