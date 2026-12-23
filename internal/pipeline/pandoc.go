package pipeline

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/BonJustin/kykloi/assets"
)

const (
	// MinPandocMajor is the minimum required major Pandoc version.
	MinPandocMajor = 3

	// MinPandocMinor is the minimum required minor Pandoc version.
	MinPandocMinor = 0

	// EnvPandocBinary allows overriding the Pandoc binary location.
	EnvPandocBinary = "KYKLOI_PANDOC"
)

var (
	// pandocVersionRegex matches outputs like "pandoc 3.1.8" or "pandoc.exe 3.2"
	pandocVersionRegex = regexp.MustCompile(`(?i)pandoc(?:\.exe)?\s+(\d+)\.(\d+)`)
)

// StagedAssets encapsulates physical filesystem paths for embedded assets staged for Pandoc.
type StagedAssets struct {
	StagingDir     string `json:"staging_dir"`
	DefaultsYAML   string `json:"defaults_yaml"`
	TemplateHTML   string `json:"template_html"`
	LuaFilter      string `json:"lua_filter"`
	GlobalDepsHash string `json:"global_deps_hash"`
}

// ResolvePandoc locates and verifies an operational Pandoc executable.
// Priority:
//  1. KYKLOI_PANDOC environment variable override
//  2. Portable/adjacent to current executable (e.g. flash drive bundle: exeDir/pandoc, exeDir/bin/pandoc, exeDir/tools/pandoc)
//  3. Pinned toolchain cache (<UserCacheDir>/kykloi/toolchain/pandoc-<version>/pandoc)
//  4. Deterministic acquisition of pinned Pandoc (download, SHA-256 verification, atomic install)
//  5. Current working directory (./pandoc, ./bin/pandoc, ./tools/pandoc)
//  6. Host system PATH (exec.LookPath)
func ResolvePandoc() (string, error) {
	// 1. Environment variable override
	if env := strings.TrimSpace(os.Getenv(EnvPandocBinary)); env != "" {
		if abs, err := filepath.Abs(env); err == nil {
			if _, _, _, ok, err := ProbePandocVersion(abs); err == nil && ok {
				return abs, nil
			}
		}
	}

	binName := "pandoc"
	if runtime.GOOS == "windows" {
		binName = "pandoc.exe"
	}

	// 2. Portable/adjacent to running executable (USB drive root or USB bin/ folder)
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		for _, sub := range []string{"", "bin", "tools"} {
			candidate := filepath.Join(exeDir, sub, binName)
			if _, err := os.Stat(candidate); err == nil {
				if _, _, _, ok, probeErr := ProbePandocVersion(candidate); probeErr == nil && ok {
					return candidate, nil
				}
			}
		}
	}

	// 3 & 4. Pinned toolchain cache and deterministic acquisition
	if pinnedBin, err := EnsurePinnedPandoc(); err == nil {
		return pinnedBin, nil
	}

	// 5 & 6. Fallback candidates: working directory, legacy cache, or system PATH
	var fallbackCandidates []string
	fallbackCandidates = append(fallbackCandidates, filepath.Join(".", binName))
	fallbackCandidates = append(fallbackCandidates, filepath.Join("bin", binName))
	fallbackCandidates = append(fallbackCandidates, filepath.Join("tools", binName))

	if path, err := exec.LookPath(binName); err == nil {
		fallbackCandidates = append(fallbackCandidates, path)
	}

	if cacheDir, err := os.UserCacheDir(); err == nil {
		fallbackCandidates = append(fallbackCandidates, filepath.Join(cacheDir, "kykloi", "bin", binName))
	}

	var probedErrors []string
	for _, c := range fallbackCandidates {
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		if _, err := os.Stat(abs); err != nil {
			continue
		}

		verStr, _, _, ok, err := ProbePandocVersion(abs)
		if err != nil {
			probedErrors = append(probedErrors, fmt.Sprintf("%s: %v", abs, err))
			continue
		}
		if !ok {
			probedErrors = append(probedErrors, fmt.Sprintf("%s: version %s does not meet minimum %d.%d", abs, verStr, MinPandocMajor, MinPandocMinor))
			continue
		}

		return abs, nil
	}

	errDetail := ""
	if len(probedErrors) > 0 {
		errDetail = " (checked: " + strings.Join(probedErrors, "; ") + ")"
	}
	return "", fmt.Errorf("pandoc executable >= %d.%d not found on PATH or in cache%s", MinPandocMajor, MinPandocMinor, errDetail)
}

// ProbePandocVersion executes `pandoc --version` with a 3-second timeout and
// extracts the semantic version. Returns ok=true if major.minor >= MinPandocMajor.MinPandocMinor.
func ProbePandocVersion(execPath string) (versionStr string, major int, minor int, ok bool, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, execPath, "--version")
	out, err := cmd.Output()
	if err != nil {
		return "", 0, 0, false, fmt.Errorf("executing %s --version: %w", execPath, err)
	}

	lines := strings.Split(string(out), "\n")
	if len(lines) == 0 {
		return "", 0, 0, false, errors.New("empty output from pandoc --version")
	}

	match := pandocVersionRegex.FindStringSubmatch(lines[0])
	if len(match) < 3 {
		return "", 0, 0, false, fmt.Errorf("unable to parse pandoc version from header %q", lines[0])
	}

	maj, err := strconv.Atoi(match[1])
	if err != nil {
		return "", 0, 0, false, err
	}
	min, err := strconv.Atoi(match[2])
	if err != nil {
		return "", 0, 0, false, err
	}

	versionStr = fmt.Sprintf("%d.%d", maj, min)
	meetsMin := (maj > MinPandocMajor) || (maj == MinPandocMajor && min >= MinPandocMinor)
	return versionStr, maj, min, meetsMin, nil
}

// StagePandocAssets extracts the embedded templates and Lua filter into a physical
// cache directory so Pandoc can read them as CLI arguments.
// If customCacheDir is empty, it uses <UserCacheDir>/kykloi/staging.
func StagePandocAssets(customCacheDir string) (*StagedAssets, error) {
	stagingDir := ""
	if customCacheDir != "" {
		stagingDir = filepath.Join(customCacheDir, "staging")
	} else {
		userCache, err := os.UserCacheDir()
		if err != nil {
			return nil, fmt.Errorf("getting user cache dir: %w", err)
		}
		stagingDir = filepath.Join(userCache, "kykloi", "staging")
	}

	if err := os.MkdirAll(stagingDir, 0755); err != nil {
		return nil, fmt.Errorf("creating staging dir %q: %w", stagingDir, err)
	}

	// Assets to stage: embedded relative path -> destination filename
	embeddedAssets := []struct {
		embedPath string
		fileName  string
	}{
		{embedPath: "templates/html-config.yaml", fileName: "html-config.yaml"},
		{embedPath: "templates/pandoc-template.html", fileName: "pandoc-template.html"},
		{embedPath: "filters/translate-links.lua", fileName: "translate-links.lua"},
	}

	hasher := sha256.New()
	stagedPaths := make(map[string]string)

	for _, item := range embeddedAssets {
		data, err := assets.Content.ReadFile(item.embedPath)
		if err != nil {
			return nil, fmt.Errorf("reading embedded asset %q: %w", item.embedPath, err)
		}

		dstPath := filepath.Join(stagingDir, item.fileName)
		stagedPaths[item.fileName] = dstPath

		// Include in global dependencies hash
		hasher.Write([]byte(item.fileName))
		itemHash := sha256.Sum256(data)
		hasher.Write(itemHash[:])

		// Check if file on disk already matches to avoid redundant writes
		if diskData, err := os.ReadFile(dstPath); err == nil {
			if sha256.Sum256(diskData) == itemHash {
				continue
			}
		}

		// Stage atomically via temp file
		tmpPath := filepath.Join(stagingDir, fmt.Sprintf(".tmp_%s_%d", item.fileName, time.Now().UnixNano()))
		if err := os.WriteFile(tmpPath, data, 0644); err != nil {
			return nil, fmt.Errorf("writing staged temp file: %w", err)
		}
		if err := os.Rename(tmpPath, dstPath); err != nil {
			_ = os.Remove(tmpPath)
			return nil, fmt.Errorf("promoting staged file to %q: %w", dstPath, err)
		}
	}

	return &StagedAssets{
		StagingDir:     stagingDir,
		DefaultsYAML:   stagedPaths["html-config.yaml"],
		TemplateHTML:   stagedPaths["pandoc-template.html"],
		LuaFilter:      stagedPaths["translate-links.lua"],
		GlobalDepsHash: hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}

// ComputeGlobalDepsHash combines the base staged assets hash with optional
// bibliography or custom config file hashes to track when templates or inputs change.
func ComputeGlobalDepsHash(baseHash string, extraFiles ...string) string {
	hasher := sha256.New()
	hasher.Write([]byte(baseHash))

	for _, path := range extraFiles {
		if path == "" {
			continue
		}
		data, err := os.ReadFile(path)
		if err == nil {
			hasher.Write([]byte(filepath.Base(path)))
			fileHash := sha256.Sum256(data)
			hasher.Write(fileHash[:])
		}
	}

	return hex.EncodeToString(hasher.Sum(nil))
}
