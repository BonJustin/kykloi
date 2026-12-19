package graph_test

import (
	"testing"

	"github.com/BonJustin/wyrdgewin/internal/graph"
)

func TestParseMarkdownLinksBasic(t *testing.T) {
	content := `# Title

Here is a [link to energy](notes/energy.md) and an image ![diagram](media/diagram.png).
Also an anchor [jump to section](notes/doc.md#second-law) and with title [named](doc.md "My Doc").
`

	links := graph.ParseMarkdownLinks(content, "source.md")
	if len(links) != 4 {
		t.Fatalf("expected 4 links, got %d", len(links))
	}

	// Link 1: notes/energy.md
	l1 := links[0]
	if l1.Label != "link to energy" || l1.TargetCanonical != "energy.md" || l1.IsImage {
		t.Errorf("unexpected link 1: %+v", l1)
	}
	if content[l1.StartChar:l1.EndChar] != "notes/energy.md" {
		t.Errorf("expected span 'notes/energy.md', got %q", content[l1.StartChar:l1.EndChar])
	}
	if l1.LineNumber != 3 {
		t.Errorf("expected line number 3, got %d", l1.LineNumber)
	}

	// Link 2: media/diagram.png (Image)
	l2 := links[1]
	if l2.Label != "diagram" || l2.TargetCanonical != "diagram.png" || !l2.IsImage {
		t.Errorf("unexpected link 2 (image): %+v", l2)
	}
	if content[l2.StartChar:l2.EndChar] != "media/diagram.png" {
		t.Errorf("expected span 'media/diagram.png', got %q", content[l2.StartChar:l2.EndChar])
	}

	// Link 3: notes/doc.md#second-law
	l3 := links[2]
	if l3.TargetPath != "notes/doc.md" || l3.Suffix != "#second-law" || l3.TargetCanonical != "doc.md" {
		t.Errorf("unexpected link 3: %+v", l3)
	}

	// Link 4: doc.md with title
	l4 := links[3]
	if l4.TargetCanonical != "doc.md" || l4.TargetPath != "doc.md" {
		t.Errorf("unexpected link 4: %+v", l4)
	}
	if content[l4.StartChar:l4.EndChar] != "doc.md" {
		t.Errorf("expected span 'doc.md', got %q", content[l4.StartChar:l4.EndChar])
	}
}

func TestParseMarkdownLinksAngleBracketsAndEscapes(t *testing.T) {
	content := `See [my file](<notes/my spaced file.md>) for details.`
	links := graph.ParseMarkdownLinks(content, "source.md")
	if len(links) != 1 {
		t.Fatalf("expected 1 link, got %d", len(links))
	}

	l := links[0]
	if !l.HasAngleBrackets {
		t.Errorf("expected HasAngleBrackets to be true")
	}
	if l.TargetCanonical != "my-spaced-file.md" {
		t.Errorf("expected canonical 'my-spaced-file.md', got %q", l.TargetCanonical)
	}
	// Angle brackets span should include < and >
	span := content[l.StartChar:l.EndChar]
	if span != "<notes/my spaced file.md>" {
		t.Errorf("expected span '<notes/my spaced file.md>', got %q", span)
	}
}

func TestParseMarkdownLinksPercentEncoded(t *testing.T) {
	content := `See [vector](Math%20Notes/Vector%20Calculus.md).`
	links := graph.ParseMarkdownLinks(content, "source.md")
	if len(links) != 1 {
		t.Fatalf("expected 1 link, got %d", len(links))
	}

	l := links[0]
	if l.TargetCanonical != "vector-calculus.md" {
		t.Errorf("expected canonical 'vector-calculus.md', got %q", l.TargetCanonical)
	}
}

func TestParseMarkdownLinksMaskedContentIgnored(t *testing.T) {
	content := `# Masking Test

Regular: [real link](real.md)

Fenced block:
` + "```markdown" + `
[ignored link in code](fake1.md)
` + "```" + `

Inline backticks: ` + "`[ignored inline](fake2.md)`" + `

HTML comment:
<!-- [ignored comment](fake3.md) -->

After comment: [another real](real2.md)
`

	links := graph.ParseMarkdownLinks(content, "source.md")
	if len(links) != 2 {
		t.Fatalf("expected exactly 2 links, got %d", len(links))
	}

	if links[0].TargetCanonical != "real.md" {
		t.Errorf("expected real.md, got %s", links[0].TargetCanonical)
	}
	if links[1].TargetCanonical != "real2.md" {
		t.Errorf("expected real2.md, got %s", links[1].TargetCanonical)
	}
}

func TestParseMarkdownLinksExternalAndAnchorSkipped(t *testing.T) {
	content := `
External: [Google](https://google.com)
Protocol-relative: [CDN](//cdn.example.com/lib.js)
Mailto: [Email](mailto:user@example.com)
In-page anchor: [Top](#top)
Internal: [Valid](notes/valid.md)
`
	links := graph.ParseMarkdownLinks(content, "source.md")
	if len(links) != 1 {
		t.Fatalf("expected exactly 1 link, got %d", len(links))
	}
	if links[0].TargetCanonical != "valid.md" {
		t.Errorf("expected valid.md, got %s", links[0].TargetCanonical)
	}
}

func TestComputeRelativeLink(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		target   string
		expected string
	}{
		{
			name:     "sibling in same folder",
			source:   "notes/alpha.md",
			target:   "notes/beta.md",
			expected: "beta.md",
		},
		{
			name:     "sibling folder to media",
			source:   "notes/alpha.md",
			target:   "media/diagram.png",
			expected: "../media/diagram.png",
		},
		{
			name:     "root file to nested media",
			source:   "welcome.md",
			target:   "media/diagram.png",
			expected: "media/diagram.png",
		},
		{
			name:     "deeply nested to parent folder",
			source:   "a/b/c/doc.md",
			target:   "a/other.md",
			expected: "../../other.md",
		},
		{
			name:     "nested to root",
			source:   "notes/deep/doc.md",
			target:   "welcome.md",
			expected: "../../welcome.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rel := graph.ComputeRelativeLink(tt.source, tt.target)
			if rel != tt.expected {
				t.Errorf("ComputeRelativeLink(%q, %q) = %q, expected %q", tt.source, tt.target, rel, tt.expected)
			}
		})
	}
}

func TestToLinkRecords(t *testing.T) {
	extracted := []graph.ExtractedLink{
		{
			SourceCanonical: "source.md",
			TargetCanonical: "existing.md",
			TargetPath:      "notes/existing.md",
			RawTarget:       "notes/existing.md",
			LineNumber:      5,
			StartChar:       20,
			EndChar:         37,
			IsImage:         false,
		},
		{
			SourceCanonical: "source.md",
			TargetCanonical: "missing.md",
			TargetPath:      "notes/missing.md",
			RawTarget:       "notes/missing.md",
			LineNumber:      8,
			StartChar:       50,
			EndChar:         66,
			IsImage:         false,
		},
	}

	targetRelMap := map[string]string{
		"existing.md": "published/existing.md",
	}

	currentCanonicals := map[string]struct{}{
		"existing.md": {},
	}

	records := graph.ToLinkRecords(extracted, targetRelMap, currentCanonicals)
	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}

	rec1 := records[0]
	if rec1.TargetRelPath != "published/existing.md" || rec1.IsBroken {
		t.Errorf("unexpected record 1: %+v", rec1)
	}

	rec2 := records[1]
	if rec2.TargetRelPath != "notes/missing.md" || !rec2.IsBroken {
		t.Errorf("unexpected record 2 (should be broken): %+v", rec2)
	}
}
