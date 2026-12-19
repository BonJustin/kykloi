package graph_test

import (
	"testing"

	"github.com/BonJustin/wyrdgewin/internal/graph"
)

func TestAuditDocumentBoundariesClean(t *testing.T) {
	profiles := []graph.FileSecurityProfile{
		{
			RelPath:           "media/public-chart.png",
			CanonicalFilename: "public-chart.png",
			Stem:              "public-chart",
			IsMedia:           true,
			IsSecure:          false,
		},
		{
			RelPath:           "secure/media/secret-chart.png",
			CanonicalFilename: "secret-chart.png",
			Stem:              "secret-chart",
			IsMedia:           true,
			IsSecure:          true,
		},
		{
			RelPath:           "notes/public-ref.md",
			CanonicalFilename: "public-ref.md",
			Stem:              "public-ref",
			IsMedia:           false,
			IsSecure:          false,
		},
	}
	resolver := graph.BuildTargetResolver(profiles)

	// Public note embedding public media and linking to public note
	publicLinks := []graph.ExtractedLink{
		{
			TargetCanonical: "public-chart.png",
			TargetStem:      "public-chart",
			IsImage:         true,
			LineNumber:      5,
		},
		{
			TargetCanonical: "public-ref.md",
			TargetStem:      "public-ref",
			IsImage:         false,
			LineNumber:      10,
		},
	}
	violations := graph.AuditDocumentBoundaries("notes/welcome.md", false, publicLinks, resolver)
	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for clean public note, got %d", len(violations))
	}

	// Secure note embedding secure media and text-linking to public reference note
	secureLinks := []graph.ExtractedLink{
		{
			TargetCanonical: "secret-chart.png",
			TargetStem:      "secret-chart",
			IsImage:         true,
			LineNumber:      3,
		},
		{
			TargetCanonical: "public-ref.md",
			TargetStem:      "public-ref",
			IsImage:         false,
			LineNumber:      7,
		},
	}
	violations = graph.AuditDocumentBoundaries("secure/private.md", true, secureLinks, resolver)
	if len(violations) != 0 {
		t.Fatalf("expected 0 violations for clean secure note, got %d", len(violations))
	}
}

func TestAuditDocumentBoundariesViolations(t *testing.T) {
	profiles := []graph.FileSecurityProfile{
		{
			RelPath:           "media/public-chart.png",
			CanonicalFilename: "public-chart.png",
			Stem:              "public-chart",
			IsMedia:           true,
			IsSecure:          false,
		},
		{
			RelPath:           "secure/media/secret-diagram.png",
			CanonicalFilename: "secret-diagram.png",
			Stem:              "secret-diagram",
			IsMedia:           true,
			IsSecure:          true,
		},
	}
	resolver := graph.BuildTargetResolver(profiles)

	// Violation 1: Public document embedding secure media
	publicDocLinks := []graph.ExtractedLink{
		{
			TargetCanonical: "secret-diagram.png",
			TargetStem:      "secret-diagram",
			TargetPath:      "secure/media/secret-diagram.png",
			IsImage:         true,
			LineNumber:      14,
		},
	}

	v1 := graph.AuditDocumentBoundaries("notes/leak.md", false, publicDocLinks, resolver)
	if len(v1) != 1 {
		t.Fatalf("expected 1 violation for public doc embedding secure media, got %d", len(v1))
	}
	if v1[0].SourceRelPath != "notes/leak.md" || v1[0].TargetRelPath != "secure/media/secret-diagram.png" {
		t.Errorf("unexpected violation details: %+v", v1[0])
	}
	if v1[0].LineNumber != 14 || v1[0].SourceIsSecure || !v1[0].TargetIsSecure {
		t.Errorf("unexpected context flags: %+v", v1[0])
	}

	// Violation 2: Secure document embedding public media
	secureDocLinks := []graph.ExtractedLink{
		{
			TargetCanonical: "public-chart.png",
			TargetStem:      "public-chart",
			TargetPath:      "media/public-chart.png",
			IsImage:         true,
			LineNumber:      22,
		},
	}

	v2 := graph.AuditDocumentBoundaries("secure/confidential.md", true, secureDocLinks, resolver)
	if len(v2) != 1 {
		t.Fatalf("expected 1 violation for secure doc embedding public media, got %d", len(v2))
	}
	if v2[0].SourceRelPath != "secure/confidential.md" || v2[0].TargetRelPath != "media/public-chart.png" {
		t.Errorf("unexpected violation details: %+v", v2[0])
	}
	if v2[0].LineNumber != 22 || !v2[0].SourceIsSecure || v2[0].TargetIsSecure {
		t.Errorf("unexpected context flags: %+v", v2[0])
	}

	// Violation 3: Public document with regular text link to secure media asset (is_media = true)
	publicDocMediaLink := []graph.ExtractedLink{
		{
			TargetCanonical: "secret-diagram.png",
			TargetStem:      "secret-diagram",
			TargetPath:      "secure/media/secret-diagram.png",
			IsImage:         false, // regular [download link](...)
			LineNumber:      30,
		},
	}

	v3 := graph.AuditDocumentBoundaries("notes/download.md", false, publicDocMediaLink, resolver)
	if len(v3) != 1 {
		t.Fatalf("expected 1 violation for public doc linking to secure media, got %d", len(v3))
	}
}

func TestAuditDocumentBoundariesMissingTargetIgnored(t *testing.T) {
	resolver := graph.BuildTargetResolver(nil)

	links := []graph.ExtractedLink{
		{
			TargetCanonical: "non-existent.png",
			TargetStem:      "non-existent",
			IsImage:         true,
			LineNumber:      5,
		},
	}

	violations := graph.AuditDocumentBoundaries("notes/test.md", false, links, resolver)
	if len(violations) != 0 {
		t.Errorf("expected 0 violations for non-existent target, got %d", len(violations))
	}
}
