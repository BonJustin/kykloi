package vault

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"

	"gopkg.in/yaml.v3"
)

var (
	// Strict archival stem specification: starts with [a-z0-9], followed by [a-z0-9], '-', or '_'
	stemRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9\-_]*$`)

	// Forbidden characters across POSIX and Windows filesystems
	forbiddenCharsRegex = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

	// Non-alphanumeric punctuation and whitespace to replace with hyphens
	punctuationRegex = regexp.MustCompile(`[\s\.,;!#$@%^&()\[\]{}+=~` + "`" + `\'\"]+`)

	// Collapsing multiple dashes or underscores
	collapseHyphensRegex     = regexp.MustCompile(`-{2,}`)
	collapseUnderscoresRegex = regexp.MustCompile(`_{2,}`)

	// Detects timestamp prefixes (8, 12, or 14 digits) for automatic title synthesis
	timestampPrefixRegex = regexp.MustCompile(`^(\d{8}|\d{12}|\d{14})[-_\s]+(.+)$`)

	// Reserved stems colliding with web / pipeline roots
	reservedStems = map[string]struct{}{
		"index": {},
	}

	// Quick regex for citation keys in markdown body
	citeKeyQuickRegex = regexp.MustCompile(`\[@[a-zA-Z0-9_][a-zA-Z0-9_\.\-:]*\]|@[a-zA-Z0-9_][a-zA-Z0-9_\.\-:]*`)
)

// FlexibleStringSlice unmarshals both YAML string arrays and single strings.
type FlexibleStringSlice []string

func (f *FlexibleStringSlice) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.SequenceNode {
		var list []string
		for _, item := range value.Content {
			list = append(list, strings.TrimSpace(item.Value))
		}
		*f = list
		return nil
	}
	if value.Kind == yaml.ScalarNode {
		raw := strings.TrimSpace(value.Value)
		if raw == "" {
			*f = []string{}
			return nil
		}
		// Space or comma-delimited fallback
		parts := strings.Fields(raw)
		*f = parts
		return nil
	}
	return nil
}

// Frontmatter represents the parsed YAML header of a note.
type Frontmatter struct {
	Title        string              `yaml:"title"`
	DateEDTF     string              `yaml:"date_edtf"`
	Date         string              `yaml:"date"` // Fallback alias for date_edtf
	Keywords     FlexibleStringSlice `yaml:"keywords"`
	Bibliography any                 `yaml:"bibliography"` // string or []string
	CSL          string              `yaml:"csl"`
	References   any                 `yaml:"references"`
}

// NoteMetadata encapsulates normalized metadata used across the ledger and SSG.
type NoteMetadata struct {
	Title        string   `json:"title"`
	DateEDTF     string   `json:"date_edtf"`
	Keywords     []string `json:"keywords"`
	HasCitations bool     `json:"has_citations"`
	Bibliography string   `json:"bibliography,omitempty"`
	CSL          string   `json:"csl,omitempty"`
}

// ParsedNote represents a parsed markdown note with frontmatter and body.
type ParsedNote struct {
	Frontmatter Frontmatter
	Metadata    NoteMetadata
	Body        string
	Raw         string
}

// --------------------------------------------------------------------------
// 1. Slugification & Stem Sanitization
// --------------------------------------------------------------------------

// IsValidStem checks whether a stem complies with the strict Kykloi UID rule:
//   - Pattern: ^[a-z0-9][a-z0-9\-_]*$
//   - Disallows reserved stems (e.g. 'index')
//   - Length between 1 and 255 characters
func IsValidStem(stem string) bool {
	if stem == "" || len(stem) > 255 {
		return false
	}
	lower := strings.ToLower(stem)
	if _, ok := reservedStems[lower]; ok {
		return false
	}
	return stemRegex.MatchString(lower)
}

// SlugifyStem converts arbitrary titles or stems into a canonical UID:
//  1. Normalizes diacritics / accents to ASCII approximations.
//  2. Strips illegal filesystem characters.
//  3. Replaces punctuation and whitespace clusters with hyphens.
//  4. Collapses repetitive hyphens and underscores.
//  5. Enforces leading alphanumeric constraint.
//  6. Reconciles reserved stems (e.g. 'index' -> 'index-note').
func SlugifyStem(rawStem string) string {
	cleaned := strings.TrimSpace(rawStem)
	if cleaned == "" {
		return "untitled"
	}

	// Step 1: Lowercase first so diacritics match lowercase folding tables
	text := strings.ToLower(cleaned)
	text = foldToASCII(text)

	// Step 2: Strip explicitly forbidden filesystem characters
	text = forbiddenCharsRegex.ReplaceAllString(text, "")

	// Step 3: Replace punctuation & whitespace clusters with '-'
	text = punctuationRegex.ReplaceAllString(text, "-")

	// Step 4: Retain only [a-z0-9\-_]
	var buf strings.Builder
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			buf.WriteRune(r)
		}
	}
	text = buf.String()

	// Step 5: Collapse consecutive hyphens and underscores
	text = collapseHyphensRegex.ReplaceAllString(text, "-")
	text = collapseUnderscoresRegex.ReplaceAllString(text, "_")

	// Step 6: Trim trailing/leading hyphens and underscores
	text = strings.Trim(text, "-_")
	if text == "" {
		return "untitled"
	}

	// Step 7: Ensure leading character is alphanumeric [a-z0-9]
	first := rune(text[0])
	if !(unicode.IsLetter(first) || unicode.IsDigit(first)) {
		text = "doc-" + strings.TrimLeft(text, "-_")
	}

	// Step 8: Reconcile reserved stems
	if _, ok := reservedStems[strings.ToLower(text)]; ok {
		text = text + "-note"
	}

	if len(text) > 255 {
		text = text[:255]
	}
	return text
}

// SanitizePathSegments normalizes all directory components and the filename stem
// into canonical slugified forms while keeping the original extension.
func SanitizePathSegments(relPosixPath string) string {
	cleaned := path.Clean(relPosixPath)
	dir := path.Dir(cleaned)
	base := path.Base(cleaned)
	ext := strings.ToLower(path.Ext(base))
	stem := strings.TrimSuffix(base, path.Ext(base))

	canonicalFilename := fmt.Sprintf("%s%s", SlugifyStem(stem), ext)

	if dir == "." || dir == "/" || dir == "" {
		return canonicalFilename
	}

	parts := strings.Split(dir, "/")
	sanitizedParts := make([]string, 0, len(parts))
	for _, p := range parts {
		if p == "" || p == "." {
			continue
		}
		sanitizedParts = append(sanitizedParts, SlugifyStem(p))
	}

	return path.Join(append(sanitizedParts, canonicalFilename)...)
}

// --------------------------------------------------------------------------
// 2. Frontmatter Parsing & Note Extraction
// --------------------------------------------------------------------------

// ParseNote extracts YAML frontmatter, derives fallback titles, and captures
// the markdown body.
func ParseNote(content string, stem string) (*ParsedNote, error) {
	clean := strings.TrimPrefix(content, "\ufeff") // Strip UTF-8 BOM if present

	fmRaw, body := splitFrontmatter(clean)

	var fm Frontmatter
	if fmRaw != "" {
		if err := yaml.Unmarshal([]byte(fmRaw), &fm); err != nil {
			// Continue with empty frontmatter if invalid YAML
			fm = Frontmatter{}
		}
	}

	// 1. Resolve Title
	title := strings.TrimSpace(fm.Title)
	if title == "" {
		title = TitleFromStem(stem)
	}

	// 2. Resolve EDTF Date
	dateEDTF := strings.TrimSpace(fm.DateEDTF)
	if dateEDTF == "" {
		dateEDTF = strings.TrimSpace(fm.Date)
	}

	// 3. Resolve Bibliography
	var customBib string
	switch v := fm.Bibliography.(type) {
	case string:
		customBib = strings.TrimSpace(v)
	case []any:
		if len(v) > 0 {
			customBib = strings.TrimSpace(fmt.Sprint(v[0]))
		}
	}

	// 4. Citation presence indicator (masks code/delimiters to avoid false positives)
	maskedBody := MaskCodeAndDelimiters(body)
	hasCitations := customBib != "" || fm.CSL != "" || fm.References != nil || hasCitationKeys(maskedBody)

	metadata := NoteMetadata{
		Title:        title,
		DateEDTF:     dateEDTF,
		Keywords:     fm.Keywords,
		HasCitations: hasCitations,
		Bibliography: customBib,
		CSL:          strings.TrimSpace(fm.CSL),
	}

	return &ParsedNote{
		Frontmatter: fm,
		Metadata:    metadata,
		Body:        body,
		Raw:         content,
	}, nil
}

// splitFrontmatter partitions a markdown document into raw YAML frontmatter
// and body content. Adheres strictly to CommonMark / Pandoc rules:
//   - Document must start with "---" on line 1.
//   - Closing fence must be a line with solely "---" or "..." (ignoring whitespace).
//   - Line endings (\n or \r\n) are handled agnostically without index arithmetic.
func splitFrontmatter(clean string) (fmRaw string, body string) {
	// Must start with "---" followed immediately by newline or EOF
	if !strings.HasPrefix(clean, "---\n") && !strings.HasPrefix(clean, "---\r\n") && clean != "---" {
		return "", clean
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

		// CommonMark / YAML closing delimiters: "---" or "..."
		if trimmed == "---" || trimmed == "..." {
			fmRaw = strings.TrimRight(rest[:pos], "\r\n")
			bodyRaw := rest[nextPos:]
			// Trim leading newline from body if present
			body = strings.TrimPrefix(strings.TrimPrefix(bodyRaw, "\r\n"), "\n")
			return fmRaw, body
		}

		pos = nextPos
	}

	// No closing delimiter found; entire content is treated as body
	return "", clean
}

// TitleFromStem converts a file stem into a readable document title:
//   - Strips leading timestamp UID prefixes (e.g. '20261214064909-my-note' -> 'my-note').
//   - Replaces hyphens and underscores with spaces.
//   - Converts words to Title Case.
func TitleFromStem(stem string) string {
	cleanStem := stem
	if matches := timestampPrefixRegex.FindStringSubmatch(cleanStem); len(matches) == 3 {
		cleanStem = matches[2]
	}

	words := strings.FieldsFunc(cleanStem, func(r rune) bool {
		return r == '-' || r == '_' || unicode.IsSpace(r)
	})

	for i, w := range words {
		if len(w) > 0 {
			r := []rune(w)
			r[0] = unicode.ToUpper(r[0])
			words[i] = string(r)
		}
	}
	return strings.Join(words, " ")
}

// --------------------------------------------------------------------------
// 3. Scaffolding Template Generator
// --------------------------------------------------------------------------

// ScaffoldOptions specifies options for generating a new archival document.
type ScaffoldOptions struct {
	Title        string
	UseTimestamp bool
	Timestamp    time.Time
	IsSecure     bool
	SubDir       string
}

// ScaffoldDocument generates the canonical filename, POSIX relative path,
// and initial markdown content for a new note.
func ScaffoldDocument(opts ScaffoldOptions) (filename string, relPath string, content string) {
	if opts.Timestamp.IsZero() {
		opts.Timestamp = time.Now()
	}

	slug := SlugifyStem(opts.Title)
	if opts.UseTimestamp {
		filename = fmt.Sprintf("%s-%s.md", opts.Timestamp.Format("20060102150405"), slug)
	} else {
		filename = fmt.Sprintf("%s.md", slug)
	}

	dir := ""
	if opts.SubDir != "" {
		dir = SanitizePathSegments(opts.SubDir)
	}
	if opts.IsSecure {
		if dir != "" {
			dir = path.Join(dir, "secure")
		} else {
			dir = "secure"
		}
	}

	if dir != "" {
		relPath = path.Join(dir, filename)
	} else {
		relPath = filename
	}

	var buf bytes.Buffer
	buf.WriteString("---\n")
	buf.WriteString(fmt.Sprintf("title: %q\n", opts.Title))
	buf.WriteString(fmt.Sprintf("date_edtf: %q\n", opts.Timestamp.Format("2006-01-02")))
	buf.WriteString("keywords: []\n")
	buf.WriteString("---\n\n")
	buf.WriteString(fmt.Sprintf("# %s\n\n", opts.Title))

	return filename, relPath, buf.String()
}

// --------------------------------------------------------------------------
// Helper Functions
// --------------------------------------------------------------------------

func hasCitationKeys(body string) bool {
	return citeKeyQuickRegex.MatchString(body)
}

func foldToASCII(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case unicode.IsSpace(r):
			b.WriteRune(' ')
		default:
			// Common European diacritic folding
			switch r {
			case 'à', 'á', 'â', 'ã', 'ä', 'å', 'æ':
				b.WriteByte('a')
			case 'è', 'é', 'ê', 'ë':
				b.WriteByte('e')
			case 'ì', 'í', 'î', 'ï':
				b.WriteByte('i')
			case 'ò', 'ó', 'ô', 'õ', 'ö', 'ø':
				b.WriteByte('o')
			case 'ù', 'ú', 'û', 'ü':
				b.WriteByte('u')
			case 'ñ':
				b.WriteByte('n')
			case 'ç':
				b.WriteByte('c')
			case 'ß':
				b.WriteString("ss")
			default:
				// Skip non-ASCII runes that don't match common diacritics
			}
		}
	}
	return b.String()
}
