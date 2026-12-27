package pipeline_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BonJustin/kykloi/internal/crypto"
	"github.com/BonJustin/kykloi/internal/ledger"
	"github.com/BonJustin/kykloi/internal/pipeline"
	"github.com/BonJustin/kykloi/internal/vault"
)

func TestHTMLPipeline_Clean(t *testing.T) {
	tmpDir := t.TempDir()

	v, err := vault.Open(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	testFile := filepath.Join(v.DistDir(), "dummy.html")
	if err := os.WriteFile(testFile, []byte("<h1>test</h1>"), 0644); err != nil {
		t.Fatal(err)
	}

	pipe := pipeline.NewHTMLPipeline()
	if err := pipe.Clean(v); err != nil {
		t.Fatalf("Clean failed: %v", err)
	}

	if _, err := os.Stat(v.DistDir()); err == nil {
		t.Errorf("expected dist dir to be removed after Clean")
	}
}

func TestHTMLPipeline_Build_DryRun(t *testing.T) {
	tmpDir := t.TempDir()

	v, err := vault.Open(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	// Add a note
	notePath := filepath.Join(v.ContentDir(), "sample.md")
	if err := os.WriteFile(notePath, []byte("# Sample Note"), 0644); err != nil {
		t.Fatal(err)
	}

	db, err := ledger.Open(v.LedgerFile())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := pipeline.ResolvePandoc(); err != nil {
		t.Skip("skipping Pandoc-dependent test: pandoc >= 3.0 not installed on host")
	}

	pipe := pipeline.NewHTMLPipeline()
	res, err := pipe.Build(context.Background(), v, db, pipeline.BuildOptions{DryRun: true})
	if err != nil {
		t.Fatalf("dry-run build failed: %v", err)
	}

	if !res.Success {
		t.Errorf("expected build success in dry run")
	}

	// In dry run, dist/index.html must not be created
	if _, err := os.Stat(filepath.Join(v.DistDir(), "index.html")); err == nil {
		t.Errorf("index.html was created during dry run")
	}
}

func TestHTMLPipeline_Build_EndToEnd(t *testing.T) {
	if _, err := pipeline.ResolvePandoc(); err != nil {
		t.Skip("skipping end-to-end build test: pandoc >= 3.0 not installed on host")
	}

	tmpDir := t.TempDir()
	v, err := vault.Open(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	v.Config.VaultTitle = "Test Architecture Vault"
	v.Config.BrandText = "ArchVault"
	if err := v.SaveConfig(); err != nil {
		t.Fatal(err)
	}

	// 1. Create notes and media
	note1 := `---
title: "First Architecture Document"
date_edtf: "2026-12-19"
keywords: [arch, golang]
---

# First Architecture Document

This is the body of the note. See [second note](second-doc.md) and [Diagram](media/diag.png) and view [Report PDF](media/report.pdf) and download [Archive ZIP](media/bundle.zip).
`
	if err := os.WriteFile(filepath.Join(v.ContentDir(), "first-doc.md"), []byte(note1), 0644); err != nil {
		t.Fatal(err)
	}

	note2 := `---
title: "Second Document"
date_edtf: "2026-12-18"
keywords: [testing]
---

# Second Document

Content here.
`
	if err := os.WriteFile(filepath.Join(v.ContentDir(), "second-doc.md"), []byte(note2), 0644); err != nil {
		t.Fatal(err)
	}

	mediaDir := filepath.Join(v.ContentDir(), "media")
	if err := os.MkdirAll(mediaDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediaDir, "diag.png"), []byte("fakepng"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediaDir, "report.pdf"), []byte("fakepdf"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mediaDir, "bundle.zip"), []byte("fakezip"), 0644); err != nil {
		t.Fatal(err)
	}

	db, err := ledger.Open(v.LedgerFile())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	pipe := pipeline.NewHTMLPipeline()
	ctx := context.Background()

	// Initial build
	res, err := pipe.Build(ctx, v, db, pipeline.BuildOptions{})
	if err != nil {
		t.Fatalf("initial build failed: %v", err)
	}

	if !res.Success {
		t.Fatal("expected build success")
	}

	// 2. Verify static runtime output
	indexPath := filepath.Join(v.DistDir(), "index.html")
	indexBytes, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatalf("reading dist/index.html: %v", err)
	}
	indexContent := string(indexBytes)

	if !strings.Contains(indexContent, "Test Architecture Vault") {
		t.Errorf("expected VaultTitle in index.html, got:\n%s", indexContent[:min(500, len(indexContent))])
	}
	if !strings.Contains(indexContent, "ArchVault") {
		t.Errorf("expected BrandText in index.html")
	}
	if !strings.Contains(indexContent, "data-tag=\"arch\"") {
		t.Errorf("expected tag pill #arch in index.html")
	}

	// Check webmanifest
	manifestPath := filepath.Join(v.DistDir(), "site.webmanifest")
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("reading site.webmanifest: %v", err)
	}
	if !strings.Contains(string(manifestBytes), "ArchVault") {
		t.Errorf("expected BrandText in webmanifest")
	}

	// Check css and wasm assets
	cssPath := filepath.Join(v.DistDir(), "assets", "css", "pico.css")
	if _, err := os.Stat(cssPath); err != nil {
		t.Errorf("pico.css not found: %v", err)
	}

	wasmPath := filepath.Join(v.DistDir(), "assets", "js", "sqlite3.wasm")
	if _, err := os.Stat(wasmPath); err != nil {
		t.Errorf("sqlite3.wasm not found: %v", err)
	}

	// 3. Verify compiled HTML documents
	firstHTMLPath := filepath.Join(v.DistDir(), "first-doc.html")
	firstHTMLBytes, err := os.ReadFile(firstHTMLPath)
	if err != nil {
		t.Fatalf("reading first-doc.html: %v", err)
	}
	if !strings.Contains(string(firstHTMLBytes), "First Architecture Document") {
		t.Errorf("expected document title in first-doc.html")
	}
	// Viewable PDF: target="_blank", class="media-viewable file-pdf", no download attribute
	if !strings.Contains(string(firstHTMLBytes), `href="media/report.pdf"`) ||
		!strings.Contains(string(firstHTMLBytes), `target="_blank"`) ||
		!strings.Contains(string(firstHTMLBytes), "media-viewable") ||
		!strings.Contains(string(firstHTMLBytes), "file-pdf") {
		t.Errorf("expected media viewable attributes for report.pdf in first-doc.html, got:\n%s", string(firstHTMLBytes))
	}
	// Downloadable ZIP: download="bundle.zip", class="media-download file-zip"
	if !strings.Contains(string(firstHTMLBytes), `href="media/bundle.zip"`) ||
		!strings.Contains(string(firstHTMLBytes), `download="bundle.zip"`) ||
		!strings.Contains(string(firstHTMLBytes), "media-download") ||
		!strings.Contains(string(firstHTMLBytes), "file-zip") {
		t.Errorf("expected media download attributes for bundle.zip in first-doc.html, got:\n%s", string(firstHTMLBytes))
	}

	// 4. Verify search.db
	searchDBPath := filepath.Join(v.DistDir(), "search.db")
	if info, err := os.Stat(searchDBPath); err != nil || info.Size() == 0 {
		t.Fatalf("search.db missing or empty: %v", err)
	}

	inbound, err := db.GetInboundLinks("second-doc.md")
	if err != nil || len(inbound) == 0 {
		t.Errorf("expected inbound link to second-doc.md in ledger links table, got %d (err: %v)", len(inbound), err)
	}

	secondHTMLPath := filepath.Join(v.DistDir(), "second-doc.html")
	secondHTMLBytes, err := os.ReadFile(secondHTMLPath)
	if err != nil {
		t.Fatalf("reading second-doc.html: %v", err)
	}
	if !strings.Contains(string(secondHTMLBytes), `href="first-doc.html"`) || !strings.Contains(string(secondHTMLBytes), "First Architecture Document") {
		t.Errorf("expected backlink to first-doc.html in second-doc.html footer")
	}

	// 5. Test incremental build: running Build again without changes should build 0 artifacts
	res2, err := pipe.Build(ctx, v, db, pipeline.BuildOptions{})
	if err != nil {
		t.Fatalf("incremental build failed: %v", err)
	}

	if res2.ArtifactsBuilt != 0 {
		t.Errorf("expected 0 artifacts built in incremental build, got %d", res2.ArtifactsBuilt)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

var resolveVaultFile = pipeline.ResolveVaultFile

func TestResolveVaultFile(t *testing.T) {
	tmpDir := t.TempDir()
	contentDir := filepath.Join(tmpDir, "content")
	notesDir := filepath.Join(contentDir, "notes")
	bibDir := filepath.Join(contentDir, "bibliography")
	_ = os.MkdirAll(notesDir, 0755)
	_ = os.MkdirAll(bibDir, 0755)

	cslFile := filepath.Join(bibDir, "apa.csl")
	_ = os.WriteFile(cslFile, []byte("csl content"), 0644)

	localBib := filepath.Join(notesDir, "local.bib")
	_ = os.WriteFile(localBib, []byte("bib content"), 0644)

	rootBib := filepath.Join(contentDir, "references.bib")
	_ = os.WriteFile(rootBib, []byte("bib content"), 0644)

	canonicalMap := map[string]string{
		"apa.csl": cslFile,
	}

	tests := []struct {
		name       string
		raw        string
		noteDir    string
		defaultExt string
		expected   string
	}{
		{
			name:     "empty returns empty",
			raw:      "",
			expected: "",
		},
		{
			name:     "existing absolute path returns absolute",
			raw:      cslFile,
			expected: cslFile,
		},
		{
			name:     "note relative path",
			raw:      "local.bib",
			noteDir:  notesDir,
			expected: localBib,
		},
		{
			name:     "content relative path",
			raw:      "references.bib",
			noteDir:  notesDir,
			expected: rootBib,
		},
		{
			name:       "canonical lookup with extension",
			raw:        "apa.csl",
			noteDir:    notesDir,
			defaultExt: ".csl",
			expected:   cslFile,
		},
		{
			name:       "canonical lookup without extension using defaultExt",
			raw:        "apa",
			noteDir:    notesDir,
			defaultExt: ".csl",
			expected:   cslFile,
		},
		{
			name:       "passthrough for unknown styles",
			raw:        "chicago-author-date",
			noteDir:    notesDir,
			defaultExt: ".csl",
			expected:   "chicago-author-date",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := resolveVaultFile(tt.raw, tt.noteDir, contentDir, canonicalMap, tt.defaultExt)
			if actual != tt.expected {
				t.Errorf("resolveVaultFile(%q) = %q, expected %q", tt.raw, actual, tt.expected)
			}
		})
	}
}

func TestHTMLPipeline_SecureMediaDownload_EndToEnd(t *testing.T) {
	if _, err := pipeline.ResolvePandoc(); err != nil {
		t.Skip("skipping secure media download test: pandoc >= 3.0 not installed on host")
	}

	tmpDir := t.TempDir()
	v, err := vault.Open(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := v.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	secureDir := filepath.Join(v.ContentDir(), "secure")
	if err := os.MkdirAll(secureDir, 0755); err != nil {
		t.Fatal(err)
	}

	pdfPlain := []byte("%PDF-1.4 confidential payload")
	if err := os.WriteFile(filepath.Join(secureDir, "secret-report.pdf"), pdfPlain, 0644); err != nil {
		t.Fatal(err)
	}

	zipPlain := []byte("PK confidential archive")
	if err := os.WriteFile(filepath.Join(secureDir, "secret-bundle.zip"), zipPlain, 0644); err != nil {
		t.Fatal(err)
	}

	secureNote := `---
title: "Classified Note"
date_edtf: "2026-12-26"
---

# Classified Note

View the [Secret Report](secret-report.pdf) and download [Secret Archive](secret-bundle.zip).
`
	if err := os.WriteFile(filepath.Join(secureDir, "classified.md"), []byte(secureNote), 0644); err != nil {
		t.Fatal(err)
	}

	db, err := ledger.Open(v.LedgerFile())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	pipe := pipeline.NewHTMLPipeline()
	ctx := context.Background()
	passphrase := "supersecretpass"

	res, err := pipe.Build(ctx, v, db, pipeline.BuildOptions{
		Passphrase: passphrase,
	})
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	if !res.Success {
		t.Fatal("expected build success")
	}

	// 1. Verify encrypted media on disk
	encPDFPath := filepath.Join(v.DistDir(), "secure", "secret-report.pdf.enc")
	encBytes, err := os.ReadFile(encPDFPath)
	if err != nil {
		t.Fatalf("encrypted pdf not found at %s: %v", encPDFPath, err)
	}
	if string(encBytes) == string(pdfPlain) {
		t.Fatal("pdf should not be plain text on disk")
	}

	// Plain PDF must not exist
	plainPDFPath := filepath.Join(v.DistDir(), "secure", "secret-report.pdf")
	if _, err := os.Stat(plainPDFPath); err == nil {
		t.Fatalf("plain pdf should not exist in dist")
	}

	// Verify decrypting the binary file returns original content
	decryptedPDF, err := crypto.Decrypt(encBytes, passphrase)
	if err != nil {
		t.Fatalf("decrypting binary blob: %v", err)
	}
	if string(decryptedPDF) != string(pdfPlain) {
		t.Fatalf("expected decrypted pdf to match original, got %q", string(decryptedPDF))
	}

	// 2. Verify secure HTML envelope and decrypted payload link targets
	htmlPath := filepath.Join(v.DistDir(), "secure", "classified.html")
	htmlBytes, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatalf("reading classified.html: %v", err)
	}
	htmlContent := string(htmlBytes)
	if !strings.Contains(htmlContent, `id="kykloi-encrypted-payload"`) {
		t.Fatalf("expected encrypted payload container in classified.html")
	}

	// Extract encrypted payload
	startTag := `<div id="kykloi-encrypted-payload" style="display:none;">`
	endTag := `</div>`
	startIdx := strings.Index(htmlContent, startTag)
	if startIdx == -1 {
		t.Fatalf("start tag not found in classified.html")
	}
	rem := htmlContent[startIdx+len(startTag):]
	endIdx := strings.Index(rem, endTag)
	if endIdx == -1 {
		t.Fatalf("end tag not found in classified.html")
	}
	payloadB64 := strings.TrimSpace(rem[:endIdx])

	decryptedBody, err := crypto.DecryptPayload(payloadB64, passphrase)
	if err != nil {
		t.Fatalf("decrypting payload: %v", err)
	}

	if !strings.Contains(decryptedBody, `href="secret-report.pdf.enc"`) {
		t.Errorf("expected link href to point to secret-report.pdf.enc, got:\n%s", decryptedBody)
	}
	if !strings.Contains(decryptedBody, `data-encrypted-view="true"`) {
		t.Errorf("expected data-encrypted-view attribute in decrypted HTML")
	}
	if !strings.Contains(decryptedBody, `media-viewable`) || !strings.Contains(decryptedBody, `file-pdf`) {
		t.Errorf("expected media-viewable and file-pdf classes in decrypted HTML")
	}
	if !strings.Contains(decryptedBody, `href="secret-bundle.zip.enc"`) {
		t.Errorf("expected link href to point to secret-bundle.zip.enc, got:\n%s", decryptedBody)
	}
	if !strings.Contains(decryptedBody, `data-encrypted-download="true"`) {
		t.Errorf("expected data-encrypted-download attribute for zip in decrypted HTML")
	}
	if !strings.Contains(decryptedBody, `download="secret-bundle.zip"`) {
		t.Errorf("expected download=\"secret-bundle.zip\" for zip in decrypted HTML")
	}
	if !strings.Contains(decryptedBody, `media-download`) || !strings.Contains(decryptedBody, `file-zip`) {
		t.Errorf("expected media-download and file-zip classes for zip in decrypted HTML")
	}
}
