package pipeline

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	// PinnedPandocVersion defines the target pinned version.
	PinnedPandocVersion = "3.15"
)

// PandocAsset describes the packaging format, subpath, and cryptographic digest
// for a specific target operating system and architecture.
type PandocAsset struct {
	ArchiveName   string
	ArchiveType   string // "tar.gz" or "zip"
	BinarySubpath string // relative path within the archive
	SHA256        string // Expected 64-char hex SHA-256 digest of the archive
	URLs          []string
}

// PandocAssets maps platform key (runtime.GOOS-runtime.GOARCH) to its release asset metadata.
var PandocAssets = map[string]PandocAsset{
	"linux-amd64": {
		ArchiveName:   fmt.Sprintf("pandoc-%s-linux-amd64.tar.gz", PinnedPandocVersion),
		ArchiveType:   "tar.gz",
		BinarySubpath: fmt.Sprintf("pandoc-%s/bin/pandoc", PinnedPandocVersion),
		SHA256:        "b1b952cf00581713d9141f571b1855bc40fc766061ea97e51bba6f48efa0ddac",
		URLs: []string{
			fmt.Sprintf("https://github.com/jgm/pandoc/releases/download/%s/pandoc-%s-linux-amd64.tar.gz", PinnedPandocVersion, PinnedPandocVersion),
		},
	},
	"linux-arm64": {
		ArchiveName:   fmt.Sprintf("pandoc-%s-linux-arm64.tar.gz", PinnedPandocVersion),
		ArchiveType:   "tar.gz",
		BinarySubpath: fmt.Sprintf("pandoc-%s/bin/pandoc", PinnedPandocVersion),
		SHA256:        "715e5137b7594c243c4f5462ebae6d62d9d3f5bfa826f4ae833ade5e40a07052",
		URLs: []string{
			fmt.Sprintf("https://github.com/jgm/pandoc/releases/download/%s/pandoc-%s-linux-arm64.tar.gz", PinnedPandocVersion, PinnedPandocVersion),
		},
	},
	"darwin-amd64": {
		ArchiveName:   fmt.Sprintf("pandoc-%s-x86_64-macOS.zip", PinnedPandocVersion),
		ArchiveType:   "zip",
		BinarySubpath: fmt.Sprintf("pandoc-%s/bin/pandoc", PinnedPandocVersion),
		SHA256:        "90e0c66d00fb4dd2333c11d26498f57093548a68e58a1d0f5ffe874dd8624ca8",
		URLs: []string{
			fmt.Sprintf("https://github.com/jgm/pandoc/releases/download/%s/pandoc-%s-x86_64-macOS.zip", PinnedPandocVersion, PinnedPandocVersion),
		},
	},
	"darwin-arm64": {
		ArchiveName:   fmt.Sprintf("pandoc-%s-arm64-macOS.zip", PinnedPandocVersion),
		ArchiveType:   "zip",
		BinarySubpath: fmt.Sprintf("pandoc-%s/bin/pandoc", PinnedPandocVersion),
		SHA256:        "71b87dae3a842e217588afcc2a263562eed7e97c262b15793721d7a687f17903",
		URLs: []string{
			fmt.Sprintf("https://github.com/jgm/pandoc/releases/download/%s/pandoc-%s-arm64-macOS.zip", PinnedPandocVersion, PinnedPandocVersion),
		},
	},
	"windows-amd64": {
		ArchiveName:   fmt.Sprintf("pandoc-%s-windows-x86_64.zip", PinnedPandocVersion),
		ArchiveType:   "zip",
		BinarySubpath: fmt.Sprintf("pandoc-%s/pandoc.exe", PinnedPandocVersion),
		SHA256:        "e2a4ef90759932b574f4e4afcf624b7f8b9b14cbba8744e86266a9096d351247",
		URLs: []string{
			fmt.Sprintf("https://github.com/jgm/pandoc/releases/download/%s/pandoc-%s-windows-x86_64.zip", PinnedPandocVersion, PinnedPandocVersion),
		},
	},
}

// CurrentPlatformKey returns "<runtime.GOOS>-<runtime.GOARCH>".
func CurrentPlatformKey() string {
	return fmt.Sprintf("%s-%s", runtime.GOOS, runtime.GOARCH)
}

// GetPinnedPandocDir returns the isolated directory where the pinned version lives.
func GetPinnedPandocDir() (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("resolving user cache dir: %w", err)
	}
	return filepath.Join(cacheDir, "kykloi", "toolchain", "pandoc-"+PinnedPandocVersion), nil
}

// EnsurePandocForPlatform installs and verifies Pandoc for a specific target platform into targetDir.
func EnsurePandocForPlatform(platformKey, targetDir string) (string, error) {
	asset, supported := PandocAssets[platformKey]
	if !supported {
		return "", fmt.Errorf("platform %s is not supported in pinned pandoc manifest", platformKey)
	}

	binName := "pandoc"
	if strings.HasPrefix(platformKey, "windows") {
		binName = "pandoc.exe"
	}

	finalBinPath := filepath.Join(targetDir, binName)

	// 1. Check if valid binary is already cached
	if fileExists(finalBinPath) {
		if platformKey == CurrentPlatformKey() {
			if err := VerifyPandocBinary(finalBinPath); err == nil {
				return finalBinPath, nil
			}
			_ = os.Remove(finalBinPath)
		} else {
			if fi, err := os.Stat(finalBinPath); err == nil && fi.Size() > 0 {
				return finalBinPath, nil
			}
			_ = os.Remove(finalBinPath)
		}
	}

	// Fast path: if targeting host platform and binary is already cached in user toolchain dir
	if platformKey == CurrentPlatformKey() {
		if pinnedDir, err := GetPinnedPandocDir(); err == nil && filepath.Clean(pinnedDir) != filepath.Clean(targetDir) {
			cachedBin := filepath.Join(pinnedDir, binName)
			if fileExists(cachedBin) && VerifyPandocBinary(cachedBin) == nil {
				if err := os.MkdirAll(targetDir, 0755); err != nil {
					return "", fmt.Errorf("creating directory %s: %w", targetDir, err)
				}
				if err := copyExecutable(cachedBin, finalBinPath); err == nil {
					return finalBinPath, nil
				}
			}
		}
	}

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("creating toolchain directory %s: %w", targetDir, err)
	}

	// 2. Download archive and cryptographically verify SHA-256
	archiveData, err := downloadArchiveWithChecksum(asset.URLs, asset.SHA256)
	if err != nil {
		return "", fmt.Errorf("acquiring pandoc archive for %s: %w", platformKey, err)
	}

	// 3. Extract to a temp file in the same directory (enabling atomic os.Rename)
	tmpBinPath := filepath.Join(targetDir, fmt.Sprintf(".tmp_%s_%d", binName, time.Now().UnixNano()))
	if err := ExtractBinaryFromArchive(archiveData, asset, tmpBinPath); err != nil {
		_ = os.Remove(tmpBinPath)
		return "", fmt.Errorf("extracting binary from archive: %w", err)
	}

	// 4. Verify executable before finalizing
	if platformKey == CurrentPlatformKey() {
		if err := VerifyPandocBinary(tmpBinPath); err != nil {
			_ = os.Remove(tmpBinPath)
			return "", fmt.Errorf("downloaded binary failed sanity check: %w", err)
		}
	} else {
		fi, err := os.Stat(tmpBinPath)
		if err != nil || fi.Size() == 0 {
			_ = os.Remove(tmpBinPath)
			return "", fmt.Errorf("downloaded binary for %s is empty or invalid", platformKey)
		}
	}

	// 5. Atomic promotion
	if err := os.Rename(tmpBinPath, finalBinPath); err != nil {
		_ = os.Remove(tmpBinPath)
		return "", fmt.Errorf("promoting binary to %s: %w", finalBinPath, err)
	}

	// Opportunistically mirror to pinned dir for subsequent fast lookups if targeting current platform
	if platformKey == CurrentPlatformKey() {
		if pinnedDir, err := GetPinnedPandocDir(); err == nil && filepath.Clean(pinnedDir) != filepath.Clean(targetDir) {
			_ = os.MkdirAll(pinnedDir, 0755)
			_ = copyExecutable(finalBinPath, filepath.Join(pinnedDir, binName))
		}
	}

	return finalBinPath, nil
}

// EnsurePinnedPandoc checks for or downloads, verifies, and installs the pinned Pandoc binary.
func EnsurePinnedPandoc() (string, error) {
	installDir, err := GetPinnedPandocDir()
	if err != nil {
		return "", err
	}
	return EnsurePandocForPlatform(CurrentPlatformKey(), installDir)
}

func copyExecutable(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	if err := out.Sync(); err != nil {
		return err
	}
	return os.Chmod(dst, 0755)
}

// ExtractBinaryFromArchive extracts the single pandoc executable from a tar.gz or zip archive in memory.
func ExtractBinaryFromArchive(data []byte, asset PandocAsset, destPath string) error {
	switch asset.ArchiveType {
	case "tar.gz":
		gzr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return fmt.Errorf("creating gzip reader: %w", err)
		}
		defer gzr.Close()

		tr := tar.NewReader(gzr)
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return fmt.Errorf("reading tar entry: %w", err)
			}

			cleanName := filepath.Clean(hdr.Name)
			if cleanName == filepath.Clean(asset.BinarySubpath) || strings.HasSuffix(cleanName, "/pandoc") || cleanName == "pandoc" {
				return writeExecutable(destPath, tr)
			}
		}
		return errors.New("pandoc binary not found inside tar.gz archive")

	case "zip":
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return fmt.Errorf("creating zip reader: %w", err)
		}

		for _, f := range zr.File {
			cleanName := filepath.Clean(f.Name)
			if cleanName == filepath.Clean(asset.BinarySubpath) ||
				strings.HasSuffix(cleanName, "/pandoc.exe") ||
				strings.HasSuffix(cleanName, "/pandoc") ||
				cleanName == "pandoc.exe" ||
				cleanName == "pandoc" {
				rc, err := f.Open()
				if err != nil {
					return err
				}
				defer rc.Close()
				return writeExecutable(destPath, rc)
			}
		}
		return errors.New("pandoc binary not found inside zip archive")

	default:
		return fmt.Errorf("unsupported archive type %q", asset.ArchiveType)
	}
}

func writeExecutable(destPath string, src io.Reader) error {
	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, src); err != nil {
		return err
	}
	return out.Sync()
}

func downloadArchiveWithChecksum(urls []string, expectedSHA256 string) ([]byte, error) {
	client := &http.Client{Timeout: 90 * time.Second}
	var lastErr error

	for _, url := range urls {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
		if err != nil {
			lastErr = err
			continue
		}

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		// Cryptographic digest check
		hasher := sha256.New()
		hasher.Write(body)
		actualSHA256 := hex.EncodeToString(hasher.Sum(nil))

		// If placeholder hash is present, fail with clear guidance rather than opaque mismatch
		if strings.HasPrefix(expectedSHA256, "PLACEHOLDER_") {
			return nil, fmt.Errorf("SHA-256 for %s is not set (actual checksum: %s)", url, actualSHA256)
		}

		if !strings.EqualFold(actualSHA256, expectedSHA256) {
			lastErr = fmt.Errorf("sha256 mismatch for %s: expected %s, got %s", url, expectedSHA256, actualSHA256)
			continue
		}

		return body, nil
	}

	return nil, fmt.Errorf("all download sources failed (last error: %v)", lastErr)
}

// VerifyPandocBinary runs `<path> --version` with a 3-second timeout and ensures it executes cleanly.
func VerifyPandocBinary(path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, "--version")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("running %s --version: %w", path, err)
	}

	outStr := string(out)
	if !strings.Contains(strings.ToLower(outStr), "pandoc") {
		return fmt.Errorf("binary at %s did not output pandoc signature: %q", path, outStr)
	}

	return nil
}
