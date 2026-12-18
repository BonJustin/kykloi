package vault

import (
	"reflect"
	"testing"
	"time"
)

func TestParseNoteFrontmatter(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		stem         string
		wantTitle    string
		wantDate     string
		wantKeywords []string
		wantBody     string
		wantCites    bool
	}{
		{
			name: "Standard Unix note with LF",
			content: "---\n" +
				"title: \"Standard Note\"\n" +
				"date_edtf: \"2026-12-18\"\n" +
				"keywords: [go, testing]\n" +
				"---\n\n" +
				"# Heading\nContent here.",
			stem:         "standard-note",
			wantTitle:    "Standard Note",
			wantDate:     "2026-12-18",
			wantKeywords: []string{"go", "testing"},
			wantBody:     "# Heading\nContent here.",
			wantCites:    false,
		},
		{
			name: "Windows CRLF note",
			content: "---\r\n" +
				"title: \"CRLF Note\"\r\n" +
				"date_edtf: \"2026-12-18\"\r\n" +
				"---\r\n\r\n" +
				"Body text with CRLF.",
			stem:      "crlf-note",
			wantTitle: "CRLF Note",
			wantDate:  "2026-12-18",
			wantBody:  "Body text with CRLF.",
			wantCites: false,
		},
		{
			name: "YAML closed by dots (...)",
			content: "---\n" +
				"title: \"Dots Note\"\n" +
				"...\n" +
				"Body follows dots.",
			stem:      "dots-note",
			wantTitle: "Dots Note",
			wantBody:  "Body follows dots.",
			wantCites: false,
		},
		{
			name: "UTF-8 BOM strip",
			content: "\ufeff---\n" +
				"title: \"BOM Note\"\n" +
				"---\n" +
				"BOM content.",
			stem:      "bom-note",
			wantTitle: "BOM Note",
			wantBody:  "BOM content.",
			wantCites: false,
		},
		{
			name: "Fallback title from timestamp stem",
			content: "---\n" +
				"date_edtf: \"2026-12-18\"\n" +
				"---\n" +
				"No title in frontmatter.",
			stem:      "20261218120000-deep-learning-notes",
			wantTitle: "Deep Learning Notes",
			wantBody:  "No title in frontmatter.",
			wantCites: false,
		},
		{
			name: "Citations masked in code block should not trigger HasCitations",
			content: "---\n" +
				"title: \"Masked Cite\"\n" +
				"---\n" +
				"```python\n" +
				"# Citation in code [@turing1936]\n" +
				"```\n" +
				"Regular text without cites.",
			stem:      "masked-cite",
			wantTitle: "Masked Cite",
			wantCites: false,
		},
		{
			name: "Real citation in body triggers HasCitations",
			content: "---\n" +
				"title: \"Real Cite\"\n" +
				"---\n" +
				"According to [@shannon1948], entropy is...",
			stem:      "real-cite",
			wantTitle: "Real Cite",
			wantCites: true,
		},
		{
			name: "No frontmatter - starts with regular heading",
			content: "# Just a heading\n" +
				"---\n" +
				"Horizontal rule in body.",
			stem:      "no-fm",
			wantTitle: "No Fm",
			wantBody:  "# Just a heading\n---\nHorizontal rule in body.",
			wantCites: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := ParseNote(tt.content, tt.stem)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if parsed.Metadata.Title != tt.wantTitle {
				t.Errorf("Title = %q; want %q", parsed.Metadata.Title, tt.wantTitle)
			}
			if tt.wantDate != "" && parsed.Metadata.DateEDTF != tt.wantDate {
				t.Errorf("DateEDTF = %q; want %q", parsed.Metadata.DateEDTF, tt.wantDate)
			}
			if tt.wantBody != "" && parsed.Body != tt.wantBody {
				t.Errorf("Body = %q; want %q", parsed.Body, tt.wantBody)
			}
			if tt.wantKeywords != nil && !reflect.DeepEqual([]string(parsed.Frontmatter.Keywords), tt.wantKeywords) {
				t.Errorf("Keywords = %v; want %v", parsed.Frontmatter.Keywords, tt.wantKeywords)
			}
			if parsed.Metadata.HasCitations != tt.wantCites {
				t.Errorf("HasCitations = %v; want %v", parsed.Metadata.HasCitations, tt.wantCites)
			}
		})
	}
}

func TestSlugifyStem(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"Hello World", "hello-world"},
		{"Über Den Wolken", "uber-den-wolken"},
		{"Special!@# Characters$%^", "special-characters"},
		{"index", "index-note"}, // reserved stem
		{"___multiple___underscores---", "multiple_underscores"},
		{"20261214064909-my-note", "20261214064909-my-note"},
	}

	for _, tc := range cases {
		got := SlugifyStem(tc.input)
		if got != tc.expected {
			t.Errorf("SlugifyStem(%q) = %q; want %q", tc.input, got, tc.expected)
		}
	}
}

func TestIsValidStem(t *testing.T) {
	if !IsValidStem("valid-stem-123") {
		t.Errorf("expected valid-stem-123 to be valid")
	}
	if IsValidStem("index") {
		t.Errorf("expected 'index' to be invalid (reserved stem)")
	}
	if IsValidStem("-leading-dash") {
		t.Errorf("expected leading dash to be invalid")
	}
	if IsValidStem("") {
		t.Errorf("expected empty string to be invalid")
	}
}

func TestScaffoldDocument(t *testing.T) {
	fixedTime := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	opts := ScaffoldOptions{
		Title:        "System Architecture",
		UseTimestamp: true,
		Timestamp:    fixedTime,
		IsSecure:     true,
		SubDir:       "research",
	}

	filename, relPath, content := ScaffoldDocument(opts)

	expectedFilename := "20261218100000-system-architecture.md"
	expectedRelPath := "research/secure/20261218100000-system-architecture.md"

	if filename != expectedFilename {
		t.Errorf("filename = %q; want %q", filename, expectedFilename)
	}
	if relPath != expectedRelPath {
		t.Errorf("relPath = %q; want %q", relPath, expectedRelPath)
	}

	parsed, err := ParseNote(content, "20261218100000-system-architecture")
	if err != nil {
		t.Fatalf("failed to parse scaffolded note: %v", err)
	}
	if parsed.Metadata.Title != "System Architecture" {
		t.Errorf("scaffolded title = %q; want %q", parsed.Metadata.Title, "System Architecture")
	}
	if parsed.Metadata.DateEDTF != "2026-12-18" {
		t.Errorf("scaffolded date = %q; want %q", parsed.Metadata.DateEDTF, "2026-12-18")
	}
}
