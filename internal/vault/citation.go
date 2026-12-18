package vault

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	// bibEntryRegex matches standard BibTeX entry declarations:
	// @<type>{<citekey>,
	// Case-insensitive entry type, flexible whitespace around braces and keys.
	bibEntryRegex = regexp.MustCompile(
		`(?i)@(?:article|book|inproceedings|conference|techreport|manual|misc|phdthesis|mastersthesis|unpublished|booklet|incollection|inbook)\s*\{\s*([a-zA-Z0-9_:.#$%&-]+)\s*,`,
	)

	// citeKeyRegex matches Pandoc citation patterns:
	// 1. Bracketed or author-suppression: [@key], [-@key], [ @key], [ -@key]
	// 2. In-text citation: @key, ensuring @ is preceded by a non-word character or start-of-line
	//    to strictly prevent matching emails like user@example.com.
	citeKeyRegex = regexp.MustCompile(
		`(?:\[\s*-?@|(?:\A|[^\w])@)([a-zA-Z0-9_:.#$%&-]+)`,
	)

	// yamlIDRegex serves as a robust fallback scanner for YAML bibliography entries:
	// matches lines like `  - id: citekey` or `id: "citekey"`
	yamlIDRegex = regexp.MustCompile(
		`(?m)^\s*(?:-\s+)?id:\s*['"]?([a-zA-Z0-9_:.#$%&-]+)['"]?\s*$`,
	)

	// Central bibliography discovery candidates across the vault (both BibTeX & CSL YAML).
	centralBibCandidates = []string{
		"references.bib",
		"library.bib",
		"bibliography.bib",
		"references.yaml",
		"references.yml",
		"bibliography.yaml",
		"bibliography.yml",
	}
)

// CitationDiagnostic records an unanchored citation, missing bibliography,
// or invalid custom bibliography reference.
type CitationDiagnostic struct {
	SourceRelPath string `json:"source_rel_path"`
	LineNumber    int    `json:"line_number"`
	CiteKey       string `json:"citekey"`
	Reason        string `json:"reason"`
}

// CitationOccurrence records a citation key found at a specific 1-based line number.
type CitationOccurrence struct {
	Key  string `json:"key"`
	Line int    `json:"line"`
}

// --------------------------------------------------------------------------
// 1. Key Extraction (BibTeX, CSL YAML, Frontmatter Embedded)
// --------------------------------------------------------------------------

// ExtractBibTeXKeys reads a .bib file and extracts all declared citation keys.
// Returns an empty set without error if the file cannot be read.
func ExtractBibTeXKeys(bibPath string) map[string]struct{} {
	content, err := os.ReadFile(bibPath)
	if err != nil {
		return make(map[string]struct{})
	}
	return ExtractBibTeXKeysFromBytes(content)
}

// ExtractBibTeXKeysFromBytes scans raw BibTeX bytes for entry keys.
func ExtractBibTeXKeysFromBytes(content []byte) map[string]struct{} {
	keys := make(map[string]struct{})
	matches := bibEntryRegex.FindAllSubmatch(content, -1)
	for _, m := range matches {
		if len(m) >= 2 {
			k := strings.TrimSpace(string(m[1]))
			if k != "" {
				keys[k] = struct{}{}
			}
		}
	}
	return keys
}

// ExtractYAMLBibliographyKeys reads a CSL YAML bibliography file (e.g. bibliography.yml)
// and extracts all entry IDs.
func ExtractYAMLBibliographyKeys(yamlPath string) map[string]struct{} {
	content, err := os.ReadFile(yamlPath)
	if err != nil {
		return make(map[string]struct{})
	}
	return ExtractYAMLBibliographyKeysFromBytes(content)
}

// ExtractYAMLBibliographyKeysFromBytes parses CSL YAML entries into a set of citation keys.
func ExtractYAMLBibliographyKeysFromBytes(content []byte) map[string]struct{} {
	keys := make(map[string]struct{})

	// 1. Try structured YAML unmarshaling
	var root any
	if err := yaml.Unmarshal(content, &root); err == nil {
		extractKeysFromYAMLNode(root, keys)
	}

	// 2. Regex fallback if YAML is lenient or non-standard
	if len(keys) == 0 {
		matches := yamlIDRegex.FindAllSubmatch(content, -1)
		for _, m := range matches {
			if len(m) >= 2 {
				k := strings.TrimSpace(string(m[1]))
				if k != "" {
					keys[k] = struct{}{}
				}
			}
		}
	}

	return keys
}

// ExtractBibliographyKeys auto-detects format (.bib vs .yaml/.yml) and extracts keys.
func ExtractBibliographyKeys(filePath string) map[string]struct{} {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".bib":
		return ExtractBibTeXKeys(filePath)
	case ".yaml", ".yml":
		return ExtractYAMLBibliographyKeys(filePath)
	default:
		// Attempt BibTeX first, then YAML
		keys := ExtractBibTeXKeys(filePath)
		if len(keys) == 0 {
			keys = ExtractYAMLBibliographyKeys(filePath)
		}
		return keys
	}
}

// ExtractEmbeddedReferenceIDs extracts IDs declared in a note's frontmatter `references:` block.
func ExtractEmbeddedReferenceIDs(rawFrontmatter string, fmReferences any) map[string]struct{} {
	keys := make(map[string]struct{})

	if fmReferences != nil {
		extractKeysFromYAMLNode(fmReferences, keys)
	}

	if len(keys) == 0 && rawFrontmatter != "" && strings.Contains(rawFrontmatter, "references:") {
		matches := yamlIDRegex.FindAllStringSubmatch(rawFrontmatter, -1)
		for _, m := range matches {
			if len(m) >= 2 {
				k := strings.TrimSpace(m[1])
				if k != "" {
					keys[k] = struct{}{}
				}
			}
		}
	}

	return keys
}

func extractKeysFromYAMLNode(node any, out map[string]struct{}) {
	switch v := node.(type) {
	case map[string]any:
		if refs, ok := v["references"]; ok {
			extractKeysFromYAMLNode(refs, out)
		}
		if idVal, ok := v["id"]; ok {
			s := strings.TrimSpace(fmt.Sprint(idVal))
			if s != "" && s != "<nil>" {
				out[s] = struct{}{}
			}
		}
	case map[any]any:
		if refs, ok := v["references"]; ok {
			extractKeysFromYAMLNode(refs, out)
		}
		if idVal, ok := v["id"]; ok {
			s := strings.TrimSpace(fmt.Sprint(idVal))
			if s != "" && s != "<nil>" {
				out[s] = struct{}{}
			}
		}
	case []any:
		for _, item := range v {
			extractKeysFromYAMLNode(item, out)
		}
	case string:
		// Supports scalar string forms like "id: citekey"
		trimmed := strings.TrimSpace(v)
		if strings.HasPrefix(trimmed, "id:") {
			id := strings.Trim(strings.TrimPrefix(trimmed, "id:"), " '\"\t")
			if id != "" {
				out[id] = struct{}{}
			}
		}
	}
}

// --------------------------------------------------------------------------
// 2. In-Text Citation Extraction
// --------------------------------------------------------------------------

// ExtractCitationKeysWithLines extracts all citation keys and their 1-based line numbers.
// Frontmatter (if present), code blocks, comments, and inline code are masked before
// scanning to strictly avoid false positives while keeping line numbers 1:1 with the source file.
func ExtractCitationKeysWithLines(content string) []CitationOccurrence {
	masked := maskFrontmatter(content)
	masked = MaskCodeAndDelimiters(masked)
	lines := strings.Split(masked, "\n")
	results := make([]CitationOccurrence, 0, len(lines)/4)

	for lineIdx, rawLine := range lines {
		lineNo := lineIdx + 1
		line := strings.TrimRight(rawLine, "\r")
		matches := citeKeyRegex.FindAllStringSubmatch(line, -1)
		for _, m := range matches {
			if len(m) < 2 {
				continue
			}
			// Strip trailing punctuation attached to sentence ends
			key := strings.TrimRight(m[1], ".,;:!?)]")
			if key != "" {
				results = append(results, CitationOccurrence{
					Key:  key,
					Line: lineNo,
				})
			}
		}
	}

	return results
}

// maskFrontmatter blanks out frontmatter lines with spaces while preserving
// exact line count and byte length so downstream body line numbers match 1:1 with disk.
func maskFrontmatter(content string) string {
	clean := strings.TrimPrefix(content, "\ufeff")
	bomLen := len(content) - len(clean)

	if !strings.HasPrefix(clean, "---\n") && !strings.HasPrefix(clean, "---\r\n") && clean != "---" {
		return content
	}

	start := 4
	if strings.HasPrefix(clean, "---\r\n") {
		start = 5
	}

	rest := clean[start:]
	pos := 0

	for pos < len(rest) {
		lineEnd := strings.IndexByte(rest[pos:], '\n')
		var line string
		var nextPos int

		if lineEnd == -1 {
			line = rest[pos:]
			nextPos = len(rest)
		} else {
			line = rest[pos : pos+lineEnd]
			nextPos = pos + lineEnd + 1
		}

		trimmed := strings.TrimSpace(strings.TrimRight(line, "\r"))
		if trimmed == "---" || trimmed == "..." {
			endOffset := bomLen + start + nextPos
			buf := []byte(content)
			for i := 0; i < endOffset && i < len(buf); i++ {
				if buf[i] != '\n' && buf[i] != '\r' {
					buf[i] = ' '
				}
			}
			return string(buf)
		}

		pos = nextPos
	}

	return content
}

// --------------------------------------------------------------------------
// 3. Vault-Level Citation Audit
// --------------------------------------------------------------------------

// AuditCitations validates citation consistency across all markdown notes in a ScanResult.
func AuditCitations(scanResult *ScanResult) ([]CitationDiagnostic, error) {
	if scanResult == nil {
		return nil, nil
	}

	diagnostics := make([]CitationDiagnostic, 0)

	// 1. Build canonical filename index
	canonicalMap := make(map[string]ScannedFile, len(scanResult.Files))
	for _, f := range scanResult.Files {
		canonicalMap[strings.ToLower(f.CanonicalFilename)] = f
	}

	// 2. Discover vault central bibliography candidate (.bib, .yaml, or .yml)
	var centralBibFile *ScannedFile
	for _, cand := range centralBibCandidates {
		if file, ok := canonicalMap[cand]; ok {
			f := file
			centralBibFile = &f
			break
		}
	}

	// 3. Cache extracted bibliography keys to avoid re-reading disk files
	bibCache := make(map[string]map[string]struct{})
	getKeysForFile := func(sf ScannedFile) map[string]struct{} {
		canon := sf.CanonicalFilename
		if cached, ok := bibCache[canon]; ok {
			return cached
		}
		keys := ExtractBibliographyKeys(sf.AbsPath)
		bibCache[canon] = keys
		return keys
	}

	var centralKeys map[string]struct{}
	if centralBibFile != nil {
		centralKeys = getKeysForFile(*centralBibFile)
	}

	// 4. Inspect each markdown document
	for _, f := range scanResult.Files {
		if f.IsMedia {
			continue
		}
		ext := strings.ToLower(f.Ext)
		if _, ok := markdownExtensions[ext]; !ok {
			continue
		}

		rawBytes, err := os.ReadFile(f.AbsPath)
		if err != nil {
			continue
		}
		content := string(rawBytes)

		parsed, err := ParseNote(content, f.Stem)
		if err != nil || !parsed.Metadata.HasCitations {
			continue
		}

		// Collect active keys for this document
		activeKeys := make(map[string]struct{})
		bibSourceParts := make([]string, 0, 2)

		// 4a. Embedded references
		fmRaw, _ := splitFrontmatter(content)
		embeddedKeys := ExtractEmbeddedReferenceIDs(fmRaw, parsed.Frontmatter.References)
		for k := range embeddedKeys {
			activeKeys[k] = struct{}{}
		}
		if len(embeddedKeys) > 0 {
			bibSourceParts = append(bibSourceParts, "embedded references")
		}

		// 4b. Custom bibliography override
		customBib := parsed.Metadata.Bibliography
		if customBib != "" {
			cleanCustom := strings.ToLower(path.Base(filepath.ToSlash(customBib)))
			if targetBib, ok := canonicalMap[cleanCustom]; ok {
				for k := range getKeysForFile(targetBib) {
					activeKeys[k] = struct{}{}
				}
				bibSourceParts = append(bibSourceParts, targetBib.RelPath)
			} else {
				// Fallback to path relative to current note's directory
				directPath := filepath.Join(filepath.Dir(f.AbsPath), filepath.FromSlash(customBib))
				if info, statErr := os.Stat(directPath); statErr == nil && !info.IsDir() {
					for k := range ExtractBibliographyKeys(directPath) {
						activeKeys[k] = struct{}{}
					}
					bibSourceParts = append(bibSourceParts, customBib)
				} else {
					diagnostics = append(diagnostics, CitationDiagnostic{
						SourceRelPath: f.RelPath,
						LineNumber:    1,
						CiteKey:       customBib,
						Reason:        fmt.Sprintf("Custom bibliography '%s' declared in frontmatter not found.", customBib),
					})
				}
			}
		} else if centralBibFile != nil {
			// 4c. Central vault bibliography fallback
			for k := range centralKeys {
				activeKeys[k] = struct{}{}
			}
			bibSourceParts = append(bibSourceParts, centralBibFile.RelPath)
		}

		bibSourceName := "none"
		if len(bibSourceParts) > 0 {
			bibSourceName = strings.Join(bibSourceParts, " and ")
		}

		// 4d. Validate in-text citations against active keys
		inTextCites := ExtractCitationKeysWithLines(content)
		if len(inTextCites) > 0 && len(activeKeys) == 0 && customBib == "" {
			for _, occ := range inTextCites {
				diagnostics = append(diagnostics, CitationDiagnostic{
					SourceRelPath: f.RelPath,
					LineNumber:    occ.Line,
					CiteKey:       occ.Key,
					Reason:        "No bibliography file or embedded references found in repository.",
				})
			}
		} else if len(inTextCites) > 0 && len(activeKeys) > 0 {
			for _, occ := range inTextCites {
				if _, ok := activeKeys[occ.Key]; !ok {
					diagnostics = append(diagnostics, CitationDiagnostic{
						SourceRelPath: f.RelPath,
						LineNumber:    occ.Line,
						CiteKey:       occ.Key,
						Reason:        fmt.Sprintf("Key '@%s' not found in %s.", occ.Key, bibSourceName),
					})
				}
			}
		}
	}

	// 5. Deterministic sort for predictable audit output and testing
	sort.Slice(diagnostics, func(i, j int) bool {
		if diagnostics[i].SourceRelPath != diagnostics[j].SourceRelPath {
			return diagnostics[i].SourceRelPath < diagnostics[j].SourceRelPath
		}
		if diagnostics[i].LineNumber != diagnostics[j].LineNumber {
			return diagnostics[i].LineNumber < diagnostics[j].LineNumber
		}
		return diagnostics[i].CiteKey < diagnostics[j].CiteKey
	})

	return diagnostics, nil
}
