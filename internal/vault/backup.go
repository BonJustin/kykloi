// Package vault provides archival backup creation with deterministic ordering,
// metadata normalization, and cryptographic SHA-256 sidecars.
package vault

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// BackupResult encapsulates the metrics and paths of a completed vault backup.
type BackupResult struct {
	ZipPath          string `json:"zip_path"`
	SHA256Path       string `json:"sha256_path"`
	SHA256           string `json:"sha256"`
	FileCount        int    `json:"file_count"`
	UncompressedSize int64  `json:"uncompressed_size"`
	ArchiveSize      int64  `json:"archive_size"`
}

// BackupFile represents an inspected source file queued for archival.
type BackupFile struct {
	AbsPath string
	RelPath string // Canonical POSIX path with forward slashes
	ModTime time.Time
	Size    int64
}

// CreateBackup creates a deterministic, hardened ZIP archive of the contentDir
// and places it in outputDir alongside a companion .sha256 sidecar file.
// If archiveName is empty, a timestamped name in the format
// "kykloi-backup-content-YYYYMMDDTHHMMSSZ.zip" is automatically generated.
func CreateBackup(contentDir, outputDir, archiveName string) (*BackupResult, error) {
	absContent, err := filepath.Abs(contentDir)
	if err != nil {
		return nil, fmt.Errorf("resolving content dir: %w", err)
	}

	info, err := os.Stat(absContent)
	if err != nil {
		return nil, fmt.Errorf("content directory does not exist %q: %w", absContent, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("content path %q is not a directory", absContent)
	}

	absOutput, err := filepath.Abs(outputDir)
	if err != nil {
		return nil, fmt.Errorf("resolving output dir: %w", err)
	}

	if err := os.MkdirAll(absOutput, 0755); err != nil {
		return nil, fmt.Errorf("creating output dir %q: %w", absOutput, err)
	}

	// 1. Resolve canonical archive and sidecar names
	if strings.TrimSpace(archiveName) == "" {
		stamp := time.Now().UTC().Format("20060102T150405Z")
		archiveName = fmt.Sprintf("kykloi-backup-content-%s.zip", stamp)
	}
	if !strings.HasSuffix(archiveName, ".zip") {
		archiveName += ".zip"
	}

	finalZipPath := filepath.Join(absOutput, archiveName)
	finalSidecarPath := filepath.Join(absOutput, archiveName+".sha256")

	// 2. Collect and filter files deterministically
	candidates, err := collectBackupFiles(absContent, absOutput, finalZipPath, finalSidecarPath)
	if err != nil {
		return nil, fmt.Errorf("collecting backup files: %w", err)
	}

	// 3. Stage archive via temporary file for atomic creation
	tmpZipPath := filepath.Join(absOutput, fmt.Sprintf(".tmp_%s_%d", archiveName, time.Now().UnixNano()))
	tmpSidecarPath := filepath.Join(absOutput, fmt.Sprintf(".tmp_%s_%d.sha256", archiveName, time.Now().UnixNano()))

	defer func() {
		_ = os.Remove(tmpZipPath)
		_ = os.Remove(tmpSidecarPath)
	}()

	zipFile, err := os.OpenFile(tmpZipPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return nil, fmt.Errorf("creating temp zip file: %w", err)
	}

	hasher := sha256.New()
	mw := io.MultiWriter(zipFile, hasher)
	zw := zip.NewWriter(mw)

	var totalUncompressed int64
	archivedCount := 0

	for _, bf := range candidates {
		relPosix := filepath.ToSlash(bf.RelPath)

		header := &zip.FileHeader{
			Name:     relPosix,
			Method:   zip.Deflate,
			Modified: bf.ModTime.UTC().Truncate(2 * time.Second),
		}
		header.SetMode(0644)

		writer, err := zw.CreateHeader(header)
		if err != nil {
			_ = zw.Close()
			_ = zipFile.Close()
			return nil, fmt.Errorf("creating zip header for %q: %w", relPosix, err)
		}

		srcFile, err := os.Open(bf.AbsPath)
		if err != nil {
			_ = zw.Close()
			_ = zipFile.Close()
			return nil, fmt.Errorf("opening file %q: %w", bf.AbsPath, err)
		}

		n, err := io.Copy(writer, srcFile)
		_ = srcFile.Close()
		if err != nil {
			_ = zw.Close()
			_ = zipFile.Close()
			return nil, fmt.Errorf("streaming file %q into zip: %w", bf.AbsPath, err)
		}

		totalUncompressed += n
		archivedCount++
	}

	if err := zw.Close(); err != nil {
		_ = zipFile.Close()
		return nil, fmt.Errorf("closing zip writer: %w", err)
	}

	if err := zipFile.Close(); err != nil {
		return nil, fmt.Errorf("closing zip file: %w", err)
	}

	zipStat, err := os.Stat(tmpZipPath)
	if err != nil {
		return nil, fmt.Errorf("stat temp zip file: %w", err)
	}
	archiveSize := zipStat.Size()

	digestHex := hex.EncodeToString(hasher.Sum(nil))

	// 4. Write SHA-256 sidecar file (standard sha256sum format: "<hash>  <filename>\n")
	sidecarContent := fmt.Sprintf("%s  %s\n", digestHex, archiveName)
	if err := os.WriteFile(tmpSidecarPath, []byte(sidecarContent), 0644); err != nil {
		return nil, fmt.Errorf("writing temp sidecar: %w", err)
	}

	// 5. Atomic promotion of archive and sidecar
	if err := os.Rename(tmpZipPath, finalZipPath); err != nil {
		return nil, fmt.Errorf("promoting backup archive to %q: %w", finalZipPath, err)
	}
	if err := os.Rename(tmpSidecarPath, finalSidecarPath); err != nil {
		return nil, fmt.Errorf("promoting backup sidecar to %q: %w", finalSidecarPath, err)
	}

	return &BackupResult{
		ZipPath:          finalZipPath,
		SHA256Path:       finalSidecarPath,
		SHA256:           digestHex,
		FileCount:        archivedCount,
		UncompressedSize: totalUncompressed,
		ArchiveSize:      archiveSize,
	}, nil
}

// CreateBackup creates a backup archive of the vault's content directory in its backups directory.
func (v *Vault) CreateBackup(archiveName string) (*BackupResult, error) {
	return CreateBackup(v.ContentDir(), v.BackupsDir(), archiveName)
}

func collectBackupFiles(contentDir, outputDir, targetZip, targetSidecar string) ([]BackupFile, error) {
	var candidates []BackupFile

	walkFn := func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil // Skip unreadable paths gracefully
		}

		if path == contentDir {
			return nil
		}

		// Suppress symlinks
		if d.Type()&os.ModeSymlink != 0 {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Boundary Guard: prune outputDir if located within contentDir
		absPath, err := filepath.Abs(path)
		if err == nil && absPath == outputDir {
			return filepath.SkipDir
		}

		name := d.Name()

		if d.IsDir() {
			if isJunkDir(name) {
				return filepath.SkipDir
			}
			return nil
		}

		if isJunkFile(name) {
			return nil
		}

		// Skip backup archives or digests matching standard prefix
		if strings.HasPrefix(name, "kykloi-backup-content-") &&
			(strings.HasSuffix(name, ".zip") || strings.HasSuffix(name, ".sha256")) {
			return nil
		}

		// Boundary Guard: skip target output files if located within source tree
		if absPath == targetZip || absPath == targetSidecar {
			return nil
		}

		// Verify regular file
		info, err := d.Info()
		if err != nil || !info.Mode().IsRegular() {
			return nil
		}

		relPath, err := filepath.Rel(contentDir, absPath)
		if err != nil || strings.HasPrefix(relPath, "..") {
			return nil
		}

		candidates = append(candidates, BackupFile{
			AbsPath: absPath,
			RelPath: filepath.ToSlash(relPath),
			ModTime: info.ModTime(),
			Size:    info.Size(),
		})

		return nil
	}

	if err := filepath.WalkDir(contentDir, walkFn); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	// Deterministic sort by POSIX relative path
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].RelPath < candidates[j].RelPath
	})

	return candidates, nil
}
