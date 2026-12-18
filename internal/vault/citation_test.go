package vault

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestExtractBibTeXKeys(t *testing.T) {
	bibContent := `
@article{shannon1948,
    title = {A Mathematical Theory of Communication},
    author = {Shannon, Claude E.},
    journal = {Bell System Technical Journal},
    year = {1948}
}

@book{knuth1984,
    title = {The TeXbook},
    author = {Knuth, Donald E.},
    year = {1984}
}

@inproceedings{lamport1978,
    title = {Time, Clocks, and the Ordering of Events in a Distributed System},
    author = {Lamport, Leslie},
    booktitle = {Communications of the ACM},
    year = {1978}
}

@ARTICLE{upper_article_2020,
    title = {Uppercase Entry Type},
    year = {2020}
}

@misc  {  nist_sp800-38d:2007  ,
    title = {Recommendation for Block Cipher Modes of Operation: GCM and GMAC},
    year = {2007}
}

@techreport{
    rfc:7519.v1-draft,
    title = {JSON Web Token (JWT)},
    year = {2015}
}
`
	tmpDir := t.TempDir()
	bibFile := filepath.Join(tmpDir, "library.bib")
	if err := os.WriteFile(bibFile, []byte(bibContent), 0644); err != nil {
		t.Fatalf("writing test bib file: %v", err)
	}

	keys := ExtractBibTeXKeys(bibFile)
	expectedKeys := map[string]struct{}{
		"shannon1948":         {},
		"knuth1984":           {},
		"lamport1978":         {},
		"upper_article_2020":  {},
		"nist_sp800-38d:2007": {},
		"rfc:7519.v1-draft":   {},
	}

	if !reflect.DeepEqual(keys, expectedKeys) {
		t.Errorf("ExtractBibTeXKeys = %v; want %v", keys, expectedKeys)
	}

	// Non-existent file returns empty map without panicking
	missingKeys := ExtractBibTeXKeys(filepath.Join(tmpDir, "does-not-exist.bib"))
	if len(missingKeys) != 0 {
		t.Errorf("expected empty map for missing file, got %v", missingKeys)
	}
}

func TestExtractYAMLBibliographyKeys(t *testing.T) {
	// 1. Structured list of references
	yamlContent1 := `
references:
  - id: shannon1948
    title: A Mathematical Theory of Communication
  - id: 'knuth1984'
    title: The TeXbook
  - id: "rfc:7519.v1-draft"
    title: JWT Spec
`
	tmpDir := t.TempDir()
	yamlFile1 := filepath.Join(tmpDir, "bibliography.yaml")
	if err := os.WriteFile(yamlFile1, []byte(yamlContent1), 0644); err != nil {
		t.Fatalf("writing test yaml file: %v", err)
	}

	keys1 := ExtractYAMLBibliographyKeys(yamlFile1)
	expectedKeys1 := map[string]struct{}{
		"shannon1948":       {},
		"knuth1984":         {},
		"rfc:7519.v1-draft": {},
	}
	if !reflect.DeepEqual(keys1, expectedKeys1) {
		t.Errorf("ExtractYAMLBibliographyKeys (references:) = %v; want %v", keys1, expectedKeys1)
	}

	// 2. Top-level sequence of entries
	yamlContent2 := `
- id: entry_alpha
  title: Alpha Note
- id: entry_beta
  title: Beta Note
`
	yamlFile2 := filepath.Join(tmpDir, "references.yml")
	if err := os.WriteFile(yamlFile2, []byte(yamlContent2), 0644); err != nil {
		t.Fatalf("writing test yml file: %v", err)
	}

	keys2 := ExtractYAMLBibliographyKeys(yamlFile2)
	expectedKeys2 := map[string]struct{}{
		"entry_alpha": {},
		"entry_beta":  {},
	}
	if !reflect.DeepEqual(keys2, expectedKeys2) {
		t.Errorf("ExtractYAMLBibliographyKeys (top-level list) = %v; want %v", keys2, expectedKeys2)
	}
}

func TestExtractBibliographyKeysAutoDetect(t *testing.T) {
	tmpDir := t.TempDir()

	bibFile := filepath.Join(tmpDir, "refs.bib")
	if err := os.WriteFile(bibFile, []byte("@article{key_bib, title={B}}"), 0644); err != nil {
		t.Fatalf("writing bib: %v", err)
	}

	yamlFile := filepath.Join(tmpDir, "refs.yaml")
	if err := os.WriteFile(yamlFile, []byte("references:\n  - id: key_yaml\n"), 0644); err != nil {
		t.Fatalf("writing yaml: %v", err)
	}

	keysBib := ExtractBibliographyKeys(bibFile)
	if _, ok := keysBib["key_bib"]; !ok {
		t.Errorf("expected key_bib to be extracted from refs.bib")
	}

	keysYAML := ExtractBibliographyKeys(yamlFile)
	if _, ok := keysYAML["key_yaml"]; !ok {
		t.Errorf("expected key_yaml to be extracted from refs.yaml")
	}
}

func TestExtractCitationKeysWithLines(t *testing.T) {
	markdownText := `# Introduction to Distributed Notes
Foundational entropy principles are described in [@shannon1948].
For inquiries, contact user@example.com or admin@internal.net.

Later extended by @lamport1978 in classic distributed theory.
Do not parse inline code ` + "`[@fake_inline_cite]`" + ` or ` + "`user@domain`" + `.
` + "```python\n# In code fence: [@fake_fence_key] or @another_fake\ncode_var = '@ignored_key'\n```" + `
Author suppression syntax [-@knuth1984] should also be recognized.
Punctuation handling: [@nist_sp800-38d:2007]. And inline @rfc:7519;
~~~
Tilde fenced code [@fake_tilde]
~~~
Final remark referencing [@final_ref].`

	extracted := ExtractCitationKeysWithLines(markdownText)

	expected := []CitationOccurrence{
		{Key: "shannon1948", Line: 2},
		{Key: "lamport1978", Line: 5},
		{Key: "knuth1984", Line: 11},
		{Key: "nist_sp800-38d:2007", Line: 12},
		{Key: "rfc:7519", Line: 12},
		{Key: "final_ref", Line: 16},
	}

	if !reflect.DeepEqual(extracted, expected) {
		t.Errorf("ExtractCitationKeysWithLines got:\n%+v\nwant:\n%+v", extracted, expected)
	}
}

func TestExtractCitationKeysWithFrontmatter(t *testing.T) {
	markdownWithFM := `---
title: "Note with Citations"
author: "Author Name <author@example.com>"
date: 2026-12-18
---
Line five references [@shannon1948].
Line six mentions @knuth1984.`

	extracted := ExtractCitationKeysWithLines(markdownWithFM)

	expected := []CitationOccurrence{
		{Key: "shannon1948", Line: 6},
		{Key: "knuth1984", Line: 7},
	}

	if !reflect.DeepEqual(extracted, expected) {
		t.Errorf("ExtractCitationKeysWithLines with frontmatter got:\n%+v\nwant:\n%+v", extracted, expected)
	}
}

func TestExtractEmbeddedReferenceIDs(t *testing.T) {
	// Structured dictionary entries
	contentStructured := `---
title: Embedded Refs Note
references:
  - id: ref_alpha_1
    title: Alpha Reference Document
  - id: ref_beta_2
    title: Beta Reference Document
---
Body referencing [@ref_alpha_1] and [@ref_beta_2].`

	parsed1, err := ParseNote(contentStructured, "embedded-refs")
	if err != nil {
		t.Fatalf("ParseNote failed: %v", err)
	}
	rawFM1, _ := splitFrontmatter(contentStructured)
	ids1 := ExtractEmbeddedReferenceIDs(rawFM1, parsed1.Frontmatter.References)

	expectedIDs1 := map[string]struct{}{
		"ref_alpha_1": {},
		"ref_beta_2":  {},
	}
	if !reflect.DeepEqual(ids1, expectedIDs1) {
		t.Errorf("ExtractEmbeddedReferenceIDs (structured) = %v; want %v", ids1, expectedIDs1)
	}

	// String list / fallback scalar entries
	contentStrings := `---
title: String References
references:
  - id: ref_gamma_3
  - id: 'ref_delta_4'
  - id: "ref_epsilon_5"
---
Body content.`

	parsed2, err := ParseNote(contentStrings, "string-refs")
	if err != nil {
		t.Fatalf("ParseNote failed: %v", err)
	}
	rawFM2, _ := splitFrontmatter(contentStrings)
	ids2 := ExtractEmbeddedReferenceIDs(rawFM2, parsed2.Frontmatter.References)

	expectedIDs2 := map[string]struct{}{
		"ref_gamma_3":   {},
		"ref_delta_4":   {},
		"ref_epsilon_5": {},
	}
	if !reflect.DeepEqual(ids2, expectedIDs2) {
		t.Errorf("ExtractEmbeddedReferenceIDs (strings) = %v; want %v", ids2, expectedIDs2)
	}

	// Document without references block
	contentNone := `---
title: No References
keywords: [test, plain]
---
Body without embedded citations.`
	parsed3, err := ParseNote(contentNone, "no-refs")
	if err != nil {
		t.Fatalf("ParseNote failed: %v", err)
	}
	rawFM3, _ := splitFrontmatter(contentNone)
	ids3 := ExtractEmbeddedReferenceIDs(rawFM3, parsed3.Frontmatter.References)
	if len(ids3) != 0 {
		t.Errorf("ExtractEmbeddedReferenceIDs (none) = %v; want empty", ids3)
	}
}

func TestAuditCitations(t *testing.T) {
	// Case 1: Clean vault with library.bib and embedded references
	t.Run("Clean Vault", func(t *testing.T) {
		tmpDir := t.TempDir()
		bibContent := `@article{shannon1948, title = {Communication}}
@book{knuth1984, title = {TeXbook}}`
		if err := os.WriteFile(filepath.Join(tmpDir, "library.bib"), []byte(bibContent), 0644); err != nil {
			t.Fatal(err)
		}

		note1 := `---
title: Clean Note
date: 2026-11-01
---
Referencing Shannon [@shannon1948] and Knuth @knuth1984.`
		if err := os.WriteFile(filepath.Join(tmpDir, "20261101000000-clean-note.md"), []byte(note1), 0644); err != nil {
			t.Fatal(err)
		}

		note2 := `---
title: Embedded References Note
references:
  - id: local_ref_2026
    title: Local Manuscript
---
Anchored to embedded reference [@local_ref_2026].`
		if err := os.WriteFile(filepath.Join(tmpDir, "20261102000000-embedded-note.md"), []byte(note2), 0644); err != nil {
			t.Fatal(err)
		}

		scanResult, err := ScanVault(tmpDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		diags, err := AuditCitations(scanResult)
		if err != nil {
			t.Fatalf("AuditCitations failed: %v", err)
		}
		if len(diags) != 0 {
			t.Errorf("expected 0 diagnostics on clean vault, got %d: %+v", len(diags), diags)
		}
	})

	// Case 2: Clean vault with bibliography.yml (CSL YAML)
	t.Run("Clean Vault with bibliography.yml", func(t *testing.T) {
		tmpDir := t.TempDir()
		yamlContent := `references:
  - id: shannon1948
    title: Communication
  - id: knuth1984
    title: TeXbook`
		if err := os.WriteFile(filepath.Join(tmpDir, "bibliography.yml"), []byte(yamlContent), 0644); err != nil {
			t.Fatal(err)
		}

		note := `---
title: YAML Citing Note
date: 2026-11-01
---
Referencing [@shannon1948] and @knuth1984.`
		if err := os.WriteFile(filepath.Join(tmpDir, "20261101000000-cite-yaml.md"), []byte(note), 0644); err != nil {
			t.Fatal(err)
		}

		scanResult, err := ScanVault(tmpDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		diags, err := AuditCitations(scanResult)
		if err != nil {
			t.Fatalf("AuditCitations failed: %v", err)
		}
		if len(diags) != 0 {
			t.Errorf("expected 0 diagnostics with bibliography.yml, got %d: %+v", len(diags), diags)
		}
	})

	// Case 3: Unanchored citekey in note against library.bib
	t.Run("Unanchored Citation", func(t *testing.T) {
		tmpDir := t.TempDir()
		bibContent := `@article{shannon1948, title = {Communication}}`
		if err := os.WriteFile(filepath.Join(tmpDir, "library.bib"), []byte(bibContent), 0644); err != nil {
			t.Fatal(err)
		}

		brokenNote := `---
title: Broken Note
date: 2026-11-03
---
Referencing existing [@shannon1948] and unanchored [@ghost2026].`
		if err := os.WriteFile(filepath.Join(tmpDir, "20261103000000-broken-cite.md"), []byte(brokenNote), 0644); err != nil {
			t.Fatal(err)
		}

		scanResult, err := ScanVault(tmpDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		diags, err := AuditCitations(scanResult)
		if err != nil {
			t.Fatalf("AuditCitations failed: %v", err)
		}
		if len(diags) != 1 {
			t.Fatalf("expected 1 diagnostic, got %d", len(diags))
		}

		diag := diags[0]
		if diag.CiteKey != "ghost2026" {
			t.Errorf("CiteKey = %q; want %q", diag.CiteKey, "ghost2026")
		}
		if diag.LineNumber != 5 {
			t.Errorf("LineNumber = %d; want 5", diag.LineNumber)
		}
		if diag.SourceRelPath != "20261103000000-broken-cite.md" {
			t.Errorf("SourceRelPath = %q; want %q", diag.SourceRelPath, "20261103000000-broken-cite.md")
		}
	})

	// Case 4: Citations present without any bibliography file
	t.Run("No Bibliography Found", func(t *testing.T) {
		tmpDir := t.TempDir()
		note := `---
title: Isolated Cite Note
---
Reference to [@missing_bib_key].`
		if err := os.WriteFile(filepath.Join(tmpDir, "20261104000000-isolated-cite.md"), []byte(note), 0644); err != nil {
			t.Fatal(err)
		}

		scanResult, err := ScanVault(tmpDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		diags, err := AuditCitations(scanResult)
		if err != nil {
			t.Fatalf("AuditCitations failed: %v", err)
		}
		if len(diags) != 1 {
			t.Fatalf("expected 1 diagnostic, got %d", len(diags))
		}
		if diags[0].CiteKey != "missing_bib_key" {
			t.Errorf("CiteKey = %q; want missing_bib_key", diags[0].CiteKey)
		}
		if diags[0].Reason != "No bibliography file or embedded references found in repository." {
			t.Errorf("unexpected reason: %q", diags[0].Reason)
		}
	})

	// Case 5: Note declares custom bibliography that does not exist
	t.Run("Missing Custom Bibliography", func(t *testing.T) {
		tmpDir := t.TempDir()
		note := `---
title: Custom Bib Note
bibliography: non_existent.bib
---
Reference to [@some_citekey].`
		if err := os.WriteFile(filepath.Join(tmpDir, "20261105000000-custom-bib.md"), []byte(note), 0644); err != nil {
			t.Fatal(err)
		}

		scanResult, err := ScanVault(tmpDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		diags, err := AuditCitations(scanResult)
		if err != nil {
			t.Fatalf("AuditCitations failed: %v", err)
		}
		if len(diags) != 1 {
			t.Fatalf("expected 1 diagnostic, got %d: %+v", len(diags), diags)
		}
		if diags[0].CiteKey != "non_existent.bib" {
			t.Errorf("CiteKey = %q; want non_existent.bib", diags[0].CiteKey)
		}
		expectedReason := "Custom bibliography 'non_existent.bib' declared in frontmatter not found."
		if diags[0].Reason != expectedReason {
			t.Errorf("Reason = %q; want %q", diags[0].Reason, expectedReason)
		}
	})

	// Case 6: Custom bibliography overrides central bibliography
	t.Run("Custom Bibliography Override", func(t *testing.T) {
		tmpDir := t.TempDir()

		// Central library has shannon1948
		centralBib := `@article{shannon1948, title={Central}}`
		if err := os.WriteFile(filepath.Join(tmpDir, "library.bib"), []byte(centralBib), 0644); err != nil {
			t.Fatal(err)
		}

		// Custom library has only knuth1984
		customBib := `@book{knuth1984, title={Custom}}`
		if err := os.WriteFile(filepath.Join(tmpDir, "custom.bib"), []byte(customBib), 0644); err != nil {
			t.Fatal(err)
		}

		// Note declares custom.bib and cites shannon1948 (which is in central, but NOT custom)
		note := `---
title: Override Note
bibliography: custom.bib
---
Citing Shannon [@shannon1948] should fail because custom.bib overrides central.`
		if err := os.WriteFile(filepath.Join(tmpDir, "20261106000000-override.md"), []byte(note), 0644); err != nil {
			t.Fatal(err)
		}

		scanResult, err := ScanVault(tmpDir, nil)
		if err != nil {
			t.Fatalf("ScanVault failed: %v", err)
		}

		diags, err := AuditCitations(scanResult)
		if err != nil {
			t.Fatalf("AuditCitations failed: %v", err)
		}
		if len(diags) != 1 {
			t.Fatalf("expected 1 diagnostic, got %d", len(diags))
		}
		if diags[0].CiteKey != "shannon1948" {
			t.Errorf("CiteKey = %q; want shannon1948", diags[0].CiteKey)
		}
	})
}

func init() {
	// Ensure sort package is used if required by compiler
	_ = sort.Strings
}
