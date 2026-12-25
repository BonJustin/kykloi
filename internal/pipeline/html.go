// Package pipeline provides static site publishing and client search index compilation.
package pipeline

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/BonJustin/kykloi/assets"
	"github.com/BonJustin/kykloi/internal/crypto"
	"github.com/BonJustin/kykloi/internal/graph"
	"github.com/BonJustin/kykloi/internal/ledger"
	"github.com/BonJustin/kykloi/internal/vault"
)

var tagSplitRegex = regexp.MustCompile(`[,;\s]+`)

// BacklinkItem represents an inbound reference for Pandoc template iteration ($for(backlinks)$).
type BacklinkItem struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

// HTMLPipeline implements the Pipeline interface for static website publishing.
type HTMLPipeline struct{}

// NewHTMLPipeline creates a new HTML SSG pipeline instance.
func NewHTMLPipeline() *HTMLPipeline {
	return &HTMLPipeline{}
}

// Name returns the pipeline identifier.
func (p *HTMLPipeline) Name() string {
	return "html"
}

// Description returns a human-readable summary.
func (p *HTMLPipeline) Description() string {
	return "Static site generator producing accessible HTML with Pico.css, KaTeX, and SQLite FTS5 search"
}

// Clean purges the compiled dist directory and cached build artifacts.
func (p *HTMLPipeline) Clean(v *vault.Vault) error {
	distDir := v.DistDir()
	if _, err := os.Stat(distDir); err == nil {
		if err := os.RemoveAll(distDir); err != nil {
			return fmt.Errorf("removing dist dir: %w", err)
		}
	}
	return nil
}

// Build executes the full HTML publishing pipeline.
func (p *HTMLPipeline) Build(ctx context.Context, v *vault.Vault, db *ledger.DB, opts BuildOptions) (*BuildResult, error) {
	t0 := time.Now()

	if opts.Clean {
		if err := p.Clean(v); err != nil {
			return nil, err
		}
		if db != nil {
			_ = db.DeleteArtifactsByPipeline(p.Name())
		}
	}

	distDir := v.DistDir()
	if !opts.DryRun {
		if err := os.MkdirAll(distDir, 0755); err != nil {
			return nil, fmt.Errorf("creating dist directory: %w", err)
		}
	}

	// 1. Resolve and verify Pandoc executable
	pandocBin, err := ResolvePandoc()
	if err != nil {
		return nil, fmt.Errorf("resolving pandoc: %w", err)
	}

	// 2. Stage embedded Pandoc templates and Lua filter
	staged, err := StagePandocAssets(v.MetaDir())
	if err != nil {
		return nil, fmt.Errorf("staging pandoc assets: %w", err)
	}

	// 3. Scan vault and load ledger state
	if db != nil {
		_, _, _ = ledger.RecoverUncommittedJournal(v.ContentDir(), db)
	}

	var statCache vault.StatCache
	if db != nil {
		statCache, _ = db.LoadStatCache()
	}

	scanResult, err := v.Scan(statCache)
	if err != nil {
		return nil, fmt.Errorf("scanning vault: %w", err)
	}

	// Synchronize files table in ledger
	if db != nil && !opts.DryRun {
		dbFiles, err := db.GetAllFiles()
		if err == nil {
			var deletedPaths []string
			for p := range dbFiles {
				if _, exists := scanResult.FilesByPath[p]; !exists {
					deletedPaths = append(deletedPaths, p)
				}
			}
			if len(deletedPaths) > 0 {
				sort.Strings(deletedPaths)
				_ = db.DeleteFilesByPathsBatch(deletedPaths)
			}
		}

		records := make([]ledger.FileRecord, 0, len(scanResult.Files))
		for _, f := range scanResult.Files {
			records = append(records, ledger.FileRecord{
				CanonicalFilename: f.CanonicalFilename,
				Stem:              f.Stem,
				Ext:               f.Ext,
				RelPath:           f.RelPath,
				SHA256:            f.SHA256,
				ModTimeNs:         f.ModTimeNs,
				Size:              f.Size,
				IsMedia:           f.IsMedia,
				IsSecure:          f.IsSecure,
			})
		}
		_ = db.UpsertFilesBatch(records)
	}

	// 4. Resolve passphrases and security
	hasSecure := false
	for _, f := range scanResult.Files {
		if f.IsSecure {
			hasSecure = true
			break
		}
	}

	passphrase := opts.Passphrase
	if passphrase == "" && hasSecure {
		passphrase = strings.TrimSpace(os.Getenv("KYKLOI_PASSPHRASE"))
	}
	if hasSecure && passphrase == "" && !opts.DryRun {
		return nil, errors.New("passphrase required for /secure/ notes; provide via options, KYKLOI_PASSPHRASE, or prompt")
	}

	var keyFingerprint string
	passphraseChanged := false
	if hasSecure && passphrase != "" {
		keyFingerprint = crypto.ComputePassphraseFingerprint(passphrase)
		if db != nil {
			oldFingerprint, found, _ := db.GetMeta("__PASSPHRASE_FINGERPRINT__")
			if found && oldFingerprint != "" && oldFingerprint != keyFingerprint {
				passphraseChanged = true
			}
		}
	}

	// 5. Global dependencies hash check
	centralBib := findVaultBibliography(v.ContentDir(), scanResult.Files)
	currentGlobalHash := ComputeGlobalDepsHash(staged.GlobalDepsHash, centralBib, v.ConfigFile())

	globalDepsChanged := false
	if db != nil {
		oldGlobalHash, found, _ := db.GetMeta("__GLOBAL_DEPENDENCIES__")
		if !found || oldGlobalHash != currentGlobalHash {
			globalDepsChanged = true
		}
	}

	// 6. Load metadata and existing cached artifacts
	canonicalMap := make(map[string]string, len(scanResult.Files))
	canonicalToRel := make(map[string]string, len(scanResult.Files))
	currentCanonicals := make(map[string]struct{}, len(scanResult.Files))
	for _, f := range scanResult.Files {
		canonicalMap[strings.ToLower(f.CanonicalFilename)] = filepath.Join(v.ContentDir(), filepath.FromSlash(f.RelPath))
		canonicalToRel[f.CanonicalFilename] = f.RelPath
		currentCanonicals[f.CanonicalFilename] = struct{}{}
	}

	allLinks := make(map[string][]ledger.LinkRecord)
	metaMap := make(map[string]vault.NoteMetadata)
	for _, f := range scanResult.Files {
		if f.IsMedia {
			continue
		}
		absPath := filepath.Join(v.ContentDir(), filepath.FromSlash(f.RelPath))
		content, err := os.ReadFile(absPath)
		if err == nil {
			parsed, err := vault.ParseNote(string(content), f.Stem)
			if err == nil {
				metaMap[f.CanonicalFilename] = parsed.Metadata
				extractedLinks := graph.ParseMarkdownLinks(string(content), f.CanonicalFilename)
				allLinks[f.CanonicalFilename] = graph.ToLinkRecords(extractedLinks, canonicalToRel, currentCanonicals)

				if db != nil && !opts.DryRun {
					_ = db.UpsertDocMetadata(ledger.DocMetadataRecord{
						CanonicalFilename: f.CanonicalFilename,
						Title:             parsed.Metadata.Title,
						DateEDTF:          parsed.Metadata.DateEDTF,
						Keywords:          parsed.Metadata.Keywords,
						HasCitations:      parsed.Metadata.HasCitations,
					})
				}
			}
		}
	}
	if db != nil && !opts.DryRun && len(allLinks) > 0 {
		_ = db.ReplaceLinksBatch(allLinks)
	}

	type backlinkRef struct {
		relHTML string
		title   string
	}
	inboundMap := make(map[string][]backlinkRef)
	seenRefs := make(map[string]map[string]struct{})

	for sourceCanonical, links := range allLinks {
		sourceMeta := metaMap[sourceCanonical]
		sourceTitle := sourceMeta.Title
		if sourceTitle == "" {
			sourceTitle = vault.TitleFromStem(strings.TrimSuffix(sourceCanonical, filepath.Ext(sourceCanonical)))
		}

		sourceRel := canonicalToRel[sourceCanonical]
		sourceRelHTML := strings.TrimSuffix(sourceRel, filepath.Ext(sourceRel)) + ".html"

		for _, l := range links {
			if l.IsBroken || l.IsImage {
				continue
			}
			target := l.TargetCanonical
			if seenRefs[target] == nil {
				seenRefs[target] = make(map[string]struct{})
			}
			if _, seen := seenRefs[target][sourceCanonical]; !seen {
				seenRefs[target][sourceCanonical] = struct{}{}
				inboundMap[target] = append(inboundMap[target], backlinkRef{
					relHTML: sourceRelHTML,
					title:   sourceTitle,
				})
			}
		}
	}

	for _, refs := range inboundMap {
		sort.Slice(refs, func(i, j int) bool {
			return refs[i].title < refs[j].title
		})
	}

	existingArtifacts := make(map[string]ledger.BuildArtifactRecord)
	if db != nil {
		if arts, err := db.GetAllBuildArtifacts(p.Name()); err == nil {
			existingArtifacts = arts
		}
	}

	expectedOutputs := make(map[string]struct{})
	artifactsBuilt := 0

	// 7. Sync static runtime assets and render index.html / webmanifest
	tagsHTML := compileTagsList(metaMap)
	aboutHTML := compileAboutContent(ctx, pandocBin, staged, v.AboutFile())

	if err := syncWebAssets(distDir, v.Config, tagsHTML, aboutHTML, expectedOutputs, opts.DryRun); err != nil {
		return nil, fmt.Errorf("syncing web runtime: %w", err)
	}

	// 8. Media dispatch (plain copy or AES binary encryption)
	for _, f := range scanResult.Files {
		if !f.IsMedia {
			continue
		}

		srcAbs := filepath.Join(v.ContentDir(), filepath.FromSlash(f.RelPath))
		var dstRel string
		if f.IsSecure {
			dstRel = f.RelPath + ".enc"
		} else {
			dstRel = f.RelPath
		}
		dstAbs := filepath.Join(distDir, filepath.FromSlash(dstRel))
		expectedOutputs[dstAbs] = struct{}{}

		cached, hasCached := existingArtifacts[dstRel]
		isDirty := !fileExists(dstAbs) || !hasCached || cached.SrcSHA256 != f.SHA256 || (f.IsSecure && passphraseChanged)

		if isDirty && !opts.DryRun {
			if err := os.MkdirAll(filepath.Dir(dstAbs), 0755); err != nil {
				return nil, err
			}
			if f.IsSecure {
				if err := crypto.EncryptBinaryFile(srcAbs, dstAbs, passphrase); err != nil {
					return nil, fmt.Errorf("encrypting media %s: %w", f.RelPath, err)
				}
			} else {
				if err := copyFile(srcAbs, dstAbs); err != nil {
					return nil, fmt.Errorf("copying media %s: %w", f.RelPath, err)
				}
			}
			artifactsBuilt++

			if db != nil {
				artType := "media"
				if f.IsSecure {
					artType = "encrypted_blob"
				}
				_ = db.UpsertBuildArtifact(ledger.BuildArtifactRecord{
					Pipeline:       p.Name(),
					RelPath:        dstRel,
					SrcSHA256:      f.SHA256,
					GlobalDepsHash: currentGlobalHash,
					ArtifactType:   artType,
					BuiltAt:        time.Now(),
				})
			}
		}
	}

	// 9. Markdown compilation tasks dispatch
	type compileTask struct {
		file         vault.ScannedFile
		dstRel       string
		srcAbs       string
		dstAbs       string
		relativeRoot string
		docTitle     string
		hasCitations bool
		customBib    string
		customCSL    string
		backlinks    []BacklinkItem
	}

	var tasks []compileTask
	for _, f := range scanResult.Files {
		if f.IsMedia {
			continue
		}

		dstRel := strings.TrimSuffix(f.RelPath, f.Ext) + ".html"
		dstAbs := filepath.Join(distDir, filepath.FromSlash(dstRel))
		expectedOutputs[dstAbs] = struct{}{}

		cached, hasCached := existingArtifacts[dstRel]
		isDirty := !fileExists(dstAbs) || globalDepsChanged || !hasCached || cached.SrcSHA256 != f.SHA256 || (f.IsSecure && passphraseChanged)

		if !isDirty {
			continue
		}

		// Calculate relative root (e.g. "../" for each directory level)
		relDir := path.Dir(filepath.ToSlash(f.RelPath))
		relRoot := ""
		if relDir != "." && relDir != "" {
			parts := strings.Split(relDir, "/")
			relRoot = strings.Repeat("../", len(parts))
		}

		title := vault.TitleFromStem(f.Stem)
		hasCites := false
		customBib := ""
		customCSL := ""

		if meta, ok := metaMap[f.CanonicalFilename]; ok {
			if meta.Title != "" {
				title = meta.Title
			}
			hasCites = meta.HasCitations
			customBib = meta.Bibliography
			customCSL = meta.CSL
		}

		var backlinks []BacklinkItem
		if refs, ok := inboundMap[f.CanonicalFilename]; ok && len(refs) > 0 {
			currentHTMLRel := strings.TrimSuffix(f.RelPath, f.Ext) + ".html"
			for _, ref := range refs {
				relLink := graph.ComputeRelativeLink(currentHTMLRel, ref.relHTML)
				backlinks = append(backlinks, BacklinkItem{
					URL:   relLink,
					Title: ref.title,
				})
			}
		}

		tasks = append(tasks, compileTask{
			file:         f,
			dstRel:       dstRel,
			srcAbs:       filepath.Join(v.ContentDir(), filepath.FromSlash(f.RelPath)),
			dstAbs:       dstAbs,
			relativeRoot: relRoot,
			docTitle:     title,
			hasCitations: hasCites,
			customBib:    customBib,
			customCSL:    customCSL,
			backlinks:    backlinks,
		})
	}

	// 10. Worker pool executing Pandoc compilation tasks
	if len(tasks) > 0 && !opts.DryRun {
		workers := opts.Workers
		if workers <= 0 {
			workers = runtime.NumCPU()
		}
		if workers > len(tasks) {
			workers = len(tasks)
		}

		jobs := make(chan compileTask, len(tasks))
		errChan := make(chan error, len(tasks))
		var wg sync.WaitGroup

		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for task := range jobs {
					select {
					case <-ctx.Done():
						return
					default:
					}

					noteDir := filepath.Dir(task.srcAbs)
					bibPath := resolveVaultFile(task.customBib, noteDir, v.ContentDir(), canonicalMap, ".bib")
					if bibPath == "" {
						bibPath = centralBib
					}
					cslPath := resolveVaultFile(task.customCSL, noteDir, v.ContentDir(), canonicalMap, ".csl")

					err := compileMarkdownFile(
						ctx,
						pandocBin,
						staged,
						task.srcAbs,
						task.dstAbs,
						task.relativeRoot,
						task.docTitle,
						v.Config.BrandText,
						v.Config.TitlePrefix,
						task.hasCitations,
						bibPath,
						cslPath,
						task.backlinks,
						task.file.IsSecure,
						passphrase,
					)
					if err != nil {
						errChan <- fmt.Errorf("compiling %s: %w", task.file.RelPath, err)
						return
					}

					if db != nil {
						artType := "html"
						if task.file.IsSecure {
							artType = "encrypted_html"
						}
						_ = db.UpsertBuildArtifact(ledger.BuildArtifactRecord{
							Pipeline:       p.Name(),
							RelPath:        task.dstRel,
							SrcSHA256:      task.file.SHA256,
							GlobalDepsHash: currentGlobalHash,
							ArtifactType:   artType,
							BuiltAt:        time.Now(),
						})
					}
				}
			}()
		}

		for _, t := range tasks {
			jobs <- t
		}
		close(jobs)
		wg.Wait()
		close(errChan)

		if len(errChan) > 0 {
			return nil, <-errChan
		}
		artifactsBuilt += len(tasks)
	}

	// 11. Compile SQLite FTS5 search index
	searchDBPath := filepath.Join(distDir, "search.db")
	expectedOutputs[searchDBPath] = struct{}{}

	if !opts.DryRun {
		searchDocs := ExtractSearchDocuments(scanResult.Files, metaMap)
		if err := BuildSearchIndex(searchDocs, searchDBPath); err != nil {
			return nil, fmt.Errorf("building search index: %w", err)
		}
	}

	// 12. Prune orphan files from dist/ and build_artifacts
	orphansPruned := 0
	if !opts.DryRun {
		orphansPruned = pruneOrphans(distDir, expectedOutputs)
		if db != nil {
			var deadArtifacts []string
			for rel := range existingArtifacts {
				dstAbs := filepath.Join(distDir, filepath.FromSlash(rel))
				if _, expected := expectedOutputs[dstAbs]; !expected {
					deadArtifacts = append(deadArtifacts, rel)
				}
			}
			if len(deadArtifacts) > 0 {
				sort.Strings(deadArtifacts)
				_ = db.DeleteArtifactsByPathsBatch(p.Name(), deadArtifacts)
			}
		}
	}

	// 13. Save build state to ledger
	if db != nil && !opts.DryRun {
		_ = db.SetMeta("__GLOBAL_DEPENDENCIES__", currentGlobalHash)
		if hasSecure && keyFingerprint != "" {
			_ = db.SetMeta("__PASSPHRASE_FINGERPRINT__", keyFingerprint)
		}
	}

	duration := time.Since(t0)
	return &BuildResult{
		PipelineName:   p.Name(),
		Success:        true,
		ArtifactsBuilt: artifactsBuilt,
		TotalArtifacts: len(scanResult.Files),
		OrphansPruned:  orphansPruned,
		Duration:       duration,
	}, nil
}

func compileMarkdownFile(
	ctx context.Context,
	pandocBin string,
	staged *StagedAssets,
	srcAbs, dstAbs string,
	relativeRoot, docTitle, brandText, titlePrefix string,
	hasCitations bool,
	bibPath, cslPath string,
	backlinks []BacklinkItem,
	isSecure bool,
	passphrase string,
) error {
	if err := os.MkdirAll(filepath.Dir(dstAbs), 0755); err != nil {
		return err
	}

	var metaFile string
	if len(backlinks) > 0 {
		metaData, err := json.Marshal(map[string]any{
			"backlinks": backlinks,
		})
		if err == nil {
			f, err := os.CreateTemp(staged.StagingDir, "kykloi-backlinks-*.json")
			if err == nil {
				_, _ = f.Write(metaData)
				_ = f.Close()
				metaFile = f.Name()
				defer func() { _ = os.Remove(metaFile) }()
			}
		}
	}

	cssFiles := []string{"assets/css/pico.css", "assets/css/style.css"}

	if !isSecure {
		args := []string{
			srcAbs,
			"--defaults", staged.DefaultsYAML,
			"--template", staged.TemplateHTML,
			"--lua-filter", staged.LuaFilter,
			"-V", fmt.Sprintf("relative_root=%s", relativeRoot),
			"-V", fmt.Sprintf("pagetitle=%s", docTitle),
			"-V", fmt.Sprintf("brand_text=%s", brandText),
			fmt.Sprintf("--math-method=katex:%sassets/katex/", relativeRoot),
			"-o", dstAbs,
		}
		if titlePrefix != "" {
			args = append(args, "-V", fmt.Sprintf("title-prefix=%s", titlePrefix))
		}
		if metaFile != "" {
			args = append(args, "--metadata-file", metaFile)
		}
		if hasCitations || bibPath != "" {
			args = append(args, "--citeproc")
			if bibPath != "" {
				args = append(args, fmt.Sprintf("--bibliography=%s", bibPath))
			}
			if cslPath != "" {
				args = append(args, fmt.Sprintf("--csl=%s", cslPath))
			}
		}
		for _, css := range cssFiles {
			args = append(args, "--css", fmt.Sprintf("%s%s", relativeRoot, css))
		}

		cmd := exec.CommandContext(ctx, pandocBin, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("%w: %s", err, string(out))
		}
		return nil
	}

	// Secure compilation: compile body first, encrypt body, then generate template envelope
	bodyArgs := []string{
		srcAbs,
		"--defaults", staged.DefaultsYAML,
		"--lua-filter", staged.LuaFilter,
		fmt.Sprintf("--math-method=katex:%sassets/katex/", relativeRoot),
	}
	if hasCitations || bibPath != "" {
		bodyArgs = append(bodyArgs, "--citeproc")
		if bibPath != "" {
			bodyArgs = append(bodyArgs, fmt.Sprintf("--bibliography=%s", bibPath))
		}
		if cslPath != "" {
			bodyArgs = append(bodyArgs, fmt.Sprintf("--csl=%s", cslPath))
		}
	}

	bodyCmd := exec.CommandContext(ctx, pandocBin, bodyArgs...)
	bodyCmd.Env = append(os.Environ(), "KYKLOI_SECURE_BUILD=1")
	bodyOut, err := bodyCmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compiling secure body: %w: %s", err, string(bodyOut))
	}

	// Encrypt body using pure Go standard library AES-256-GCM
	envelopeB64, err := crypto.EncryptPayload(string(bodyOut), passphrase)
	if err != nil {
		return fmt.Errorf("encrypting payload: %w", err)
	}

	// Generate wrapper HTML envelope
	envelopeArgs := []string{
		srcAbs,
		"--defaults", staged.DefaultsYAML,
		"--template", staged.TemplateHTML,
		fmt.Sprintf("--math-method=katex:%sassets/katex/", relativeRoot),
		"-V", fmt.Sprintf("relative_root=%s", relativeRoot),
		"-V", fmt.Sprintf("pagetitle=%s", docTitle),
		"-V", fmt.Sprintf("brand_text=%s", brandText),
		"-V", "encrypted=true",
	}
	if titlePrefix != "" {
		envelopeArgs = append(envelopeArgs, "-V", fmt.Sprintf("title-prefix=%s", titlePrefix))
	}
	if metaFile != "" {
		envelopeArgs = append(envelopeArgs, "--metadata-file", metaFile)
	}
	for _, css := range cssFiles {
		envelopeArgs = append(envelopeArgs, "--css", fmt.Sprintf("%s%s", relativeRoot, css))
	}

	envCmd := exec.CommandContext(ctx, pandocBin, envelopeArgs...)
	envOut, err := envCmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("generating template envelope: %w: %s", err, string(envOut))
	}

	finalHTML := strings.Replace(string(envOut), "__KYKLOI_ENCRYPTED_PAYLOAD__", envelopeB64, 1)

	// Atomic write
	tmpFile := dstAbs + ".tmp"
	if err := os.WriteFile(tmpFile, []byte(finalHTML), 0644); err != nil {
		return err
	}
	return os.Rename(tmpFile, dstAbs)
}

func syncWebAssets(
	distDir string,
	cfg vault.Config,
	tagsHTML, aboutHTML string,
	expectedOutputs map[string]struct{},
	dryRun bool,
) error {
	// 1. Sync static assets from embed.FS (web/static -> dist/assets)
	webStatic, err := assets.WebStatic()
	if err != nil {
		return err
	}

	err = fs.WalkDir(webStatic, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		dstPath := filepath.Join(distDir, "assets", filepath.FromSlash(p))
		expectedOutputs[dstPath] = struct{}{}

		if dryRun {
			return nil
		}

		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			return err
		}

		data, err := fs.ReadFile(webStatic, p)
		if err != nil {
			return err
		}

		// Skip write if existing file has exact size and content
		if existing, err := os.ReadFile(dstPath); err == nil && bytes.Equal(existing, data) {
			return nil
		}

		return os.WriteFile(dstPath, data, 0644)
	})
	if err != nil {
		return err
	}

	// 2. Sync root files from embed.FS (web/root -> dist/) with in-memory templating
	webRoot, err := assets.WebRoot()
	if err != nil {
		return err
	}

	return fs.WalkDir(webRoot, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		dstPath := filepath.Join(distDir, filepath.FromSlash(p))
		expectedOutputs[dstPath] = struct{}{}

		if dryRun {
			return nil
		}

		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
			return err
		}

		data, err := fs.ReadFile(webRoot, p)
		if err != nil {
			return err
		}

		fileName := filepath.Base(p)
		if fileName == "index.html" {
			text := string(data)
			text = strings.ReplaceAll(text, "{{VAULT_TITLE}}", html.EscapeString(cfg.VaultTitle))
			text = strings.ReplaceAll(text, "{{BRAND_TEXT}}", html.EscapeString(cfg.BrandText))
			text = strings.ReplaceAll(text, "{{TAGS_LIST}}", tagsHTML)
			text = strings.ReplaceAll(text, "{{ABOUT_CONTENT}}", aboutHTML)
			data = []byte(text)
		} else if fileName == "site.webmanifest" {
			text := string(data)
			text = strings.ReplaceAll(text, "{{BRAND_TEXT}}", cfg.BrandText)
			data = []byte(text)
		}

		if existing, err := os.ReadFile(dstPath); err == nil && bytes.Equal(existing, data) {
			return nil
		}

		return os.WriteFile(dstPath, data, 0644)
	})
}

func compileTagsList(metaMap map[string]vault.NoteMetadata) string {
	uniqueTags := make(map[string]struct{})
	for _, meta := range metaMap {
		for _, kw := range meta.Keywords {
			tokens := tagSplitRegex.Split(kw, -1)
			for _, t := range tokens {
				cleaned := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(t, "#")))
				if cleaned != "" {
					uniqueTags[cleaned] = struct{}{}
				}
			}
		}
	}

	if len(uniqueTags) == 0 {
		return `<li class="empty-tags-hint" style="list-style: none; color: var(--pico-muted-color); font-size: 0.9rem;">No tags found.</li>`
	}

	sortedTags := make([]string, 0, len(uniqueTags))
	for t := range uniqueTags {
		sortedTags = append(sortedTags, t)
	}
	sort.Strings(sortedTags)

	var sb strings.Builder
	for _, t := range sortedTags {
		esc := html.EscapeString(t)
		sb.WriteString(fmt.Sprintf(`<li><a href="#" class="tag-pill" data-tag="%s">#%s</a></li>`+"\n", esc, esc))
	}
	return sb.String()
}

func compileAboutContent(ctx context.Context, pandocBin string, staged *StagedAssets, aboutPath string) string {
	fallback := "<p>Welcome to Kykloi!</p>\n<p>Use the search bar above to query titles, keywords, or dates, or browse recent items and topics using the tabs above.</p>"

	if !fileExists(aboutPath) {
		return fallback
	}

	cmd := exec.CommandContext(ctx, pandocBin,
		aboutPath,
		"--defaults", staged.DefaultsYAML,
		"--lua-filter", staged.LuaFilter,
		"--math-method=katex:assets/katex/",
	)
	out, err := cmd.Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return fallback
	}

	return strings.TrimSpace(string(out))
}

// resolveVaultFile deterministically resolves a CSL or bibliography reference:
// 1. Existing absolute path
// 2. Path relative to note's directory
// 3. Path relative to vault content root
// 4. Exact canonical filename match anywhere in vault
// 5. Canonical stem + default extension match (e.g. "apa" -> "apa.csl")
// 6. Raw passthrough (for Pandoc built-in styles)
func resolveVaultFile(raw string, noteDir, contentDir string, canonicalMap map[string]string, defaultExt string) string {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return ""
	}

	if filepath.IsAbs(clean) && fileExists(clean) {
		return clean
	}

	noteRel := filepath.Join(noteDir, filepath.FromSlash(clean))
	if fileExists(noteRel) {
		return noteRel
	}

	contentRel := filepath.Join(contentDir, filepath.FromSlash(clean))
	if fileExists(contentRel) {
		return contentRel
	}

	base := strings.ToLower(filepath.Base(filepath.ToSlash(clean)))
	if abs, ok := canonicalMap[base]; ok {
		return abs
	}

	if defaultExt != "" && !strings.Contains(base, ".") {
		if abs, ok := canonicalMap[base+defaultExt]; ok {
			return abs
		}
	}

	return clean
}

func findVaultBibliography(contentDir string, files []vault.ScannedFile) string {
	candidates := []string{
		"references.bib",
		"library.bib",
		"bibliography.bib",
		"references.yaml",
		"references.yml",
		"bibliography.yaml",
		"bibliography.yml",
	}

	for _, f := range files {
		for _, cand := range candidates {
			if strings.EqualFold(f.CanonicalFilename, cand) {
				return filepath.Join(contentDir, filepath.FromSlash(f.RelPath))
			}
		}
	}
	return ""
}

func pruneOrphans(distDir string, expectedOutputs map[string]struct{}) int {
	orphansRemoved := 0
	_ = filepath.WalkDir(distDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if _, ok := expectedOutputs[p]; !ok {
			if err := os.Remove(p); err == nil {
				orphansRemoved++
			}
		}
		return nil
	})

	_ = ledger.PruneEmptyDirectories(distDir)
	return orphansRemoved
}

func copyFile(src, dst string) error {
	s, err := os.Open(src)
	if err != nil {
		return err
	}
	defer s.Close()

	d, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer d.Close()

	_, err = io.Copy(d, s)
	return err
}

func fileExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir()
}
