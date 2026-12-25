package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/BonJustin/kykloi/assets"
	"github.com/BonJustin/kykloi/internal/pipeline"
)

// DefaultSupportedPlatforms lists all multi-platform targets supported by the portable packager.
var DefaultSupportedPlatforms = []string{
	"linux-amd64",
	"linux-arm64",
	"darwin-amd64",
	"darwin-arm64",
	"windows-amd64",
}

func runPortable(args []string) error {
	fs := flag.NewFlagSet("portable", flag.ContinueOnError)
	targetDir := fs.String("out", "", "Target directory for portable bundle")
	fs.StringVar(targetDir, "o", "", "Target directory (shorthand)")
	fs.StringVar(targetDir, "target", "", "Target directory")
	fs.StringVar(targetDir, "t", "", "Target directory (shorthand)")

	platformsFlag := fs.String("platforms", "", "Comma-separated target platforms (default: all supported)")
	binDir := fs.String("bin-dir", "", "Directory containing pre-built Kykloi binaries")
	skipPandoc := fs.Bool("skip-pandoc", false, "Skip downloading/staging Pandoc binaries")
	skipKykloi := fs.Bool("skip-kykloi", false, "Skip compiling/staging Kykloi binaries")
	clean := fs.Bool("clean", false, "Clean target directory before staging")
	fs.BoolVar(clean, "c", false, "Clean target directory before staging (shorthand)")
	dryRun := fs.Bool("dry-run", false, "Preview staging actions without writing files")
	fs.BoolVar(dryRun, "n", false, "Preview staging actions (shorthand)")
	verbose := fs.Bool("verbose", false, "Print verbose staging progress")
	fs.BoolVar(verbose, "v", false, "Print verbose progress (shorthand)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	// 1. Resolve target directory
	dest := *targetDir
	if dest == "" && len(fs.Args()) > 0 {
		dest = fs.Args()[0]
	}
	if dest == "" {
		dest = "portable"
	}

	// Expand ~ if needed
	if strings.HasPrefix(dest, "~/") || dest == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			if dest == "~" {
				dest = home
			} else {
				dest = filepath.Join(home, dest[2:])
			}
		}
	}
	absDest, err := filepath.Abs(dest)
	if err != nil {
		return fmt.Errorf("resolving target directory: %w", err)
	}

	// 2. Resolve platforms
	targetPlatforms := DefaultSupportedPlatforms
	if *platformsFlag != "" {
		var selected []string
		for _, p := range strings.Split(*platformsFlag, ",") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			if _, ok := pipeline.PandocAssets[p]; !ok {
				return fmt.Errorf("unsupported platform %q (supported: %s)", p, strings.Join(DefaultSupportedPlatforms, ", "))
			}
			selected = append(selected, p)
		}
		if len(selected) == 0 {
			return errors.New("no valid target platforms specified")
		}
		targetPlatforms = selected
	}

	fmt.Printf("Staging Kykloi portable distribution: %s\n", absDest)
	fmt.Printf("Target platforms: %s\n", strings.Join(targetPlatforms, ", "))

	launcherNames := []string{"kykloi", "kykloi.bat", "kykloi.ps1"}

	// 3. Clean if requested
	if *clean && !*dryRun {
		if *verbose {
			fmt.Println("Cleaning previous artifacts...")
		}
		_ = os.RemoveAll(filepath.Join(absDest, ".tools"))
		for _, name := range launcherNames {
			_ = os.Remove(filepath.Join(absDest, name))
		}
	}

	if !*dryRun {
		if err := os.MkdirAll(absDest, 0755); err != nil {
			return fmt.Errorf("creating directory %s: %w", absDest, err)
		}
	}

	// 4. Stage embedded launcher scripts
	fmt.Println("Writing portable launcher scripts...")
	for _, name := range launcherNames {
		scriptData, err := assets.PortableScript(name)
		if err != nil {
			return fmt.Errorf("reading embedded launcher script %q: %w", name, err)
		}

		outPath := filepath.Join(absDest, name)
		if *dryRun {
			fmt.Printf("  [dry-run] Would write launcher: %s\n", outPath)
			continue
		}

		perm := os.FileMode(0644)
		if name == "kykloi" {
			perm = 0755
		}
		if err := os.WriteFile(outPath, scriptData, perm); err != nil {
			return fmt.Errorf("writing launcher %s: %w", outPath, err)
		}
		if name == "kykloi" {
			_ = os.Chmod(outPath, 0755)
		}
		fmt.Printf("  + %s\n", name)
	}

	// 5. Stage toolchains for each platform
	repoRoot := findRepoRoot()
	ctx := context.Background()

	fmt.Println("Staging multi-platform toolchains into .tools/ ...")
	for _, platform := range targetPlatforms {
		platformDir := filepath.Join(absDest, ".tools", platform)
		fmt.Printf("  [%s]\n", platform)

		if !*dryRun {
			if err := os.MkdirAll(platformDir, 0755); err != nil {
				return fmt.Errorf("creating platform directory %s: %w", platformDir, err)
			}
		}

		// Stage Kykloi binary
		if *skipKykloi {
			if *verbose {
				fmt.Println("    - kykloi: skipped (--skip-kykloi)")
			}
		} else {
			if *dryRun {
				fmt.Println("    [dry-run] Would stage Kykloi binary")
			} else {
				kykloiPath, err := stageKykloiBinary(ctx, platform, platformDir, repoRoot, *binDir, *dryRun, *verbose)
				if err != nil {
					return fmt.Errorf("staging Kykloi binary for %s: %w", platform, err)
				}
				fmt.Printf("    - kykloi: %s\n", filepath.Base(kykloiPath))
			}
		}

		// Stage Pandoc binary
		if *skipPandoc {
			if *verbose {
				fmt.Println("    - pandoc: skipped (--skip-pandoc)")
			}
		} else {
			if *dryRun {
				fmt.Println("    [dry-run] Would stage Pandoc binary")
			} else {
				pandocPath, err := pipeline.EnsurePandocForPlatform(platform, platformDir)
				if err != nil {
					return fmt.Errorf("staging Pandoc binary for %s: %w", platform, err)
				}
				fmt.Printf("    - pandoc: %s\n", filepath.Base(pandocPath))
			}
		}
	}

	if *dryRun {
		fmt.Println("\nPortable distribution staging complete (dry-run).")
		return nil
	}

	fmt.Printf("\nPortable distribution ready at: %s\n", absDest)
	return nil
}

func stageKykloiBinary(ctx context.Context, platformKey, platformDir, repoRoot, binDirFlag string, dryRun, verbose bool) (string, error) {
	binName := "kykloi"
	if strings.HasPrefix(platformKey, "windows") {
		binName = "kykloi.exe"
	}
	finalBinPath := filepath.Join(platformDir, binName)

	if dryRun {
		return finalBinPath, nil
	}

	// 1. If explicit bin-dir provided, look for pre-built binaries there
	if binDirFlag != "" {
		candidates := []string{
			filepath.Join(binDirFlag, platformKey, binName),
			filepath.Join(binDirFlag, fmt.Sprintf("kykloi_%s", strings.ReplaceAll(platformKey, "-", "_")), binName),
			filepath.Join(binDirFlag, binName),
		}
		for _, cand := range candidates {
			if fi, err := os.Stat(cand); err == nil && !fi.IsDir() && fi.Size() > 0 {
				if err := copyFile(cand, finalBinPath, 0755); err == nil {
					return finalBinPath, nil
				}
			}
		}
	}

	parts := strings.Split(platformKey, "-")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid platform key format %q", platformKey)
	}
	goos, goarch := parts[0], parts[1]

	// 2. Try compiling via 'go build' if go toolchain is present
	if goBin, err := exec.LookPath("go"); err == nil {
		cmd := exec.CommandContext(ctx, goBin, "build", "-trimpath",
			"-ldflags", fmt.Sprintf("-s -w -X main.Version=%s", Version),
			"-o", finalBinPath, "./cmd/kykloi")

		if repoRoot != "" {
			cmd.Dir = repoRoot
		}
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+goos, "GOARCH="+goarch)

		var outBuf bytes.Buffer
		cmd.Stdout = &outBuf
		cmd.Stderr = &outBuf

		if err := cmd.Run(); err == nil {
			_ = os.Chmod(finalBinPath, 0755)
			return finalBinPath, nil
		} else if verbose {
			fmt.Printf("      (go build for %s: %v: %s)\n", platformKey, err, strings.TrimSpace(outBuf.String()))
		}
	}

	// 3. If targeting current host, copy the running executable
	if platformKey == pipeline.CurrentPlatformKey() {
		if exe, err := os.Executable(); err == nil {
			if fi, err := os.Stat(exe); err == nil && fi.Size() > 0 {
				if err := copyFile(exe, finalBinPath, 0755); err == nil {
					return finalBinPath, nil
				}
			}
		}
	}

	// 4. Try downloading release asset from GitHub
	ext := "tar.gz"
	if goos == "windows" {
		ext = "zip"
	}
	cleanVer := strings.TrimPrefix(Version, "v")
	urls := []string{
		fmt.Sprintf("https://github.com/BonJustin/kykloi/releases/download/v%s/kykloi_%s_%s_%s.%s", cleanVer, cleanVer, goos, goarch, ext),
		fmt.Sprintf("https://github.com/BonJustin/kykloi/releases/download/%s/kykloi_%s_%s_%s.%s", cleanVer, cleanVer, goos, goarch, ext),
	}

	archiveData, err := fetchReleaseArchive(ctx, urls)
	if err == nil {
		if err := extractKykloiArchive(archiveData, ext == "zip", binName, finalBinPath); err == nil {
			return finalBinPath, nil
		}
	}

	// 5. If already exists on disk from prior run
	if fi, err := os.Stat(finalBinPath); err == nil && fi.Size() > 0 {
		return finalBinPath, nil
	}

	return "", fmt.Errorf("unable to acquire kykloi binary for %s: no go compiler available, and download failed", platformKey)
}

func fetchReleaseArchive(ctx context.Context, urls []string) ([]byte, error) {
	client := &http.Client{Timeout: 90 * time.Second}
	var lastErr error
	for _, u := range urls {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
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
			lastErr = fmt.Errorf("HTTP %d from %s", resp.StatusCode, u)
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		return body, nil
	}
	return nil, fmt.Errorf("all download sources failed: %w", lastErr)
}

func extractKykloiArchive(data []byte, isZip bool, binName, destPath string) error {
	if isZip {
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return err
		}
		for _, f := range zr.File {
			clean := filepath.Clean(f.Name)
			if clean == binName || strings.HasSuffix(clean, "/"+binName) {
				rc, err := f.Open()
				if err != nil {
					return err
				}
				defer rc.Close()
				return writeExecutableFile(destPath, rc)
			}
		}
		return fmt.Errorf("%s not found in zip archive", binName)
	}

	gzr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		clean := filepath.Clean(hdr.Name)
		if clean == binName || strings.HasSuffix(clean, "/"+binName) {
			return writeExecutableFile(destPath, tr)
		}
	}
	return fmt.Errorf("%s not found in tar.gz archive", binName)
}

func writeExecutableFile(destPath string, src io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}
	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, src); err != nil {
		return err
	}
	if err := out.Sync(); err != nil {
		return err
	}
	return os.Chmod(destPath, 0755)
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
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
	return os.Chmod(dst, mode)
}

func findRepoRoot() string {
	if cwd, err := os.Getwd(); err == nil {
		if dir := searchRepoRoot(cwd); dir != "" {
			return dir
		}
	}
	if exe, err := os.Executable(); err == nil {
		if dir := searchRepoRoot(filepath.Dir(exe)); dir != "" {
			return dir
		}
	}
	return ""
}

func searchRepoRoot(start string) string {
	curr := start
	for {
		goMod := filepath.Join(curr, "go.mod")
		if data, err := os.ReadFile(goMod); err == nil {
			if strings.Contains(string(data), "module github.com/BonJustin/kykloi") {
				return curr
			}
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}
	return ""
}
