// Package vault provides citation auditing, masking, vault scanning, and note scaffolding.
package vault

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Known junk directory and file patterns matching the Kykloi specification.
var (
	junkDirExact = map[string]struct{}{
		".obsidian": {},
		".trash":    {},
		".zettlr":   {},
		".logseq":   {},
		"logseq":    {},
		".git":      {},
		".vscode":   {},
		".idea":     {},
	}

	junkFileExact = map[string]struct{}{
		".ds_store":   {},
		"thumbs.db":   {},
		"desktop.ini": {},
	}

	junkFileSuffixes = []string{
		".ztr-directory",
		".ds_store",
	}

	markdownExtensions = map[string]struct{}{
		".md":       {},
		".markdown": {},
	}

	// 64 KiB buffer pool for high-throughput SHA-256 stream hashing
	bufferPool = sync.Pool{
		New: func() any {
			b := make([]byte, 64*1024)
			return &b
		},
	}
)

// StatCache defines the minimal interface required by ScanVault to verify
// unchanged files without coupling package vault to a concrete SQLite database.
type StatCache interface {
	// GetCachedSHA256 returns the cached SHA-256 hash if the relPath matches
	// the provided mtimeNs and size. Returns ("", false) on miss.
	GetCachedSHA256(relPath string, mtimeNs int64, size int64) (sha256Hash string, hit bool)
}

// ScannedFile represents a cataloged disk file within contentRoot.
type ScannedFile struct {
	AbsPath           string    `json:"abs_path"`
	RelPath           string    `json:"rel_path"` // POSIX format: forward slashes e.g. "notes/doc.md"
	CanonicalFilename string    `json:"canonical_filename"`
	Stem              string    `json:"stem"`
	Ext               string    `json:"ext"` // Lowercased with leading dot e.g. ".md"
	ModTime           time.Time `json:"mod_time"`
	ModTimeNs         int64     `json:"mod_time_ns"`
	Size              int64     `json:"size"`
	SHA256            string    `json:"sha256"`
	IsMedia           bool      `json:"is_media"`
	IsSecure          bool      `json:"is_secure"`
	IsCacheHit        bool      `json:"is_cache_hit"`
}

// ScanResult aggregates the scanned files and stat-cache hit metrics.
type ScanResult struct {
	Files       []ScannedFile          `json:"files"`
	FilesByPath map[string]ScannedFile `json:"files_by_path"`
	CacheHits   int                    `json:"cache_hits"`
	CacheMisses int                    `json:"cache_misses"`
}

// ScanVault traverses contentRoot applying junk pruning, symlink suppression,
// and stat-cache verification.
func ScanVault(contentRoot string, cache StatCache) (*ScanResult, error) {
	absRoot, err := filepath.Abs(contentRoot)
	if err != nil {
		return nil, fmt.Errorf("resolving vault root: %w", err)
	}

	info, err := os.Stat(absRoot)
	if errors.Is(err, os.ErrNotExist) || !info.IsDir() {
		return &ScanResult{
			Files:       []ScannedFile{},
			FilesByPath: make(map[string]ScannedFile),
		}, nil
	}

	result := &ScanResult{
		Files:       make([]ScannedFile, 0, 128),
		FilesByPath: make(map[string]ScannedFile),
	}

	walkFn := func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			// Skip unreadable files/folders gracefully rather than aborting scan
			return nil
		}

		// Skip the root folder itself
		if path == absRoot {
			return nil
		}

		name := d.Name()

		// Boundary Guard 1: Suppress all symlinks (directory and file)
		if d.Type()&os.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Boundary Guard 2: Directory junk filter & subtree pruning
		if d.IsDir() {
			if isJunkDir(name) {
				return filepath.SkipDir
			}
			return nil
		}

		// Boundary Guard 3: File junk filter
		if isJunkFile(name) {
			return nil
		}

		// Compute clean POSIX relative path
		relPath, err := filepath.Rel(absRoot, path)
		if err != nil || strings.HasPrefix(relPath, "..") {
			// Path escaped contentRoot; ignore
			return nil
		}
		posixRelPath := filepath.ToSlash(relPath)

		// File stat metadata
		fileInfo, err := d.Info()
		if err != nil {
			return nil
		}

		modTime := fileInfo.ModTime()
		mtimeNs := modTime.UnixNano()
		size := fileInfo.Size()

		ext := strings.ToLower(filepath.Ext(name))
		_, isMarkdown := markdownExtensions[ext]
		isMedia := !isMarkdown
		isSecure := isSecureRelPath(posixRelPath)
		stem := strings.TrimSuffix(name, filepath.Ext(name))

		// SlugifyStem will be provided by note.go in package vault
		canonicalFilename := fmt.Sprintf("%s%s", SlugifyStem(stem), ext)

		// Stat-cache verification
		var (
			fileHash string
			cacheHit bool
		)

		if cache != nil {
			fileHash, cacheHit = cache.GetCachedSHA256(posixRelPath, mtimeNs, size)
			if cacheHit {
				result.CacheHits++
			}
		}

		if !cacheHit {
			hash, err := computeFileSHA256(path)
			if err != nil {
				return fmt.Errorf("hashing file %s: %w", posixRelPath, err)
			}
			fileHash = hash
			result.CacheMisses++
		}

		record := ScannedFile{
			AbsPath:           path,
			RelPath:           posixRelPath,
			CanonicalFilename: canonicalFilename,
			Stem:              stem,
			Ext:               ext,
			ModTime:           modTime,
			ModTimeNs:         mtimeNs,
			Size:              size,
			SHA256:            fileHash,
			IsMedia:           isMedia,
			IsSecure:          isSecure,
			IsCacheHit:        cacheHit,
		}

		result.Files = append(result.Files, record)
		result.FilesByPath[posixRelPath] = record

		return nil
	}

	if err := filepath.WalkDir(absRoot, walkFn); err != nil {
		return nil, fmt.Errorf("walking vault root: %w", err)
	}

	return result, nil
}

// isJunkDir returns true if the directory name matches Kykloi junk patterns
// or starts with a dot.
func isJunkDir(name string) bool {
	lower := strings.ToLower(name)
	if _, ok := junkDirExact[lower]; ok {
		return true
	}
	// Any hidden directory (e.g., .obsidian, .git, .trash, etc.)
	if strings.HasPrefix(lower, ".") && lower != "." {
		return true
	}
	return false
}

// isJunkFile returns true if the file is an OS artifact, editor file, or dotfile.
func isJunkFile(name string) bool {
	lower := strings.ToLower(name)

	// Hidden dotfiles (e.g., .DS_Store, .gitkeep, .tmp_patch)
	if strings.HasPrefix(lower, ".") {
		return true
	}

	if _, ok := junkFileExact[lower]; ok {
		return true
	}

	for _, suffix := range junkFileSuffixes {
		if strings.HasSuffix(lower, suffix) {
			return true
		}
	}

	return false
}

// isSecureRelPath checks if the file resides within a "secure" path segment.
func isSecureRelPath(posixRelPath string) bool {
	parts := strings.Split(posixRelPath, "/")
	// Only inspect directories containing the file, ignoring file stem itself
	for i := 0; i < len(parts)-1; i++ {
		if strings.EqualFold(parts[i], "secure") {
			return true
		}
	}
	return false
}

// computeFileSHA256 streams the file contents into crypto/sha256 using a pooled 64 KiB buffer.
func computeFileSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	bufPtr := bufferPool.Get().(*[]byte)
	defer bufferPool.Put(bufPtr)

	hasher := sha256.New()
	if _, err := io.CopyBuffer(hasher, f, *bufPtr); err != nil {
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}
