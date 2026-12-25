package pipeline_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/BonJustin/kykloi/internal/pipeline"
)

func TestExtractBinaryFromArchive_TarGz(t *testing.T) {
	tmpDir := t.TempDir()
	expectedContent := []byte("#!/bin/sh\necho 'pandoc 3.15'\n")

	// Create in-memory tar.gz
	var buf bytes.Buffer
	gzw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gzw)

	hdr := &tar.Header{
		Name: "pandoc-3.15/bin/pandoc",
		Mode: 0755,
		Size: int64(len(expectedContent)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(expectedContent); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatal(err)
	}

	asset := pipeline.PandocAsset{
		ArchiveType:   "tar.gz",
		BinarySubpath: "pandoc-3.15/bin/pandoc",
	}

	destPath := filepath.Join(tmpDir, "extracted-pandoc")
	if err := pipeline.ExtractBinaryFromArchive(buf.Bytes(), asset, destPath); err != nil {
		t.Fatalf("ExtractBinaryFromArchive failed: %v", err)
	}

	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, expectedContent) {
		t.Errorf("extracted content mismatch: got %q, want %q", got, expectedContent)
	}

	// Verify file permissions on non-windows
	if runtime.GOOS != "windows" {
		info, err := os.Stat(destPath)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode()&0111 == 0 {
			t.Errorf("expected executable bit to be set, got mode %v", info.Mode())
		}
	}
}

func TestExtractBinaryFromArchive_Zip(t *testing.T) {
	tmpDir := t.TempDir()
	expectedContent := []byte("mock binary payload for zip")

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	w, err := zw.Create("pandoc-3.15/pandoc.exe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(expectedContent); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	asset := pipeline.PandocAsset{
		ArchiveType:   "zip",
		BinarySubpath: "pandoc-3.15/pandoc.exe",
	}

	destPath := filepath.Join(tmpDir, "extracted-pandoc.exe")
	if err := pipeline.ExtractBinaryFromArchive(buf.Bytes(), asset, destPath); err != nil {
		t.Fatalf("ExtractBinaryFromArchive failed: %v", err)
	}

	got, err := os.ReadFile(destPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, expectedContent) {
		t.Errorf("extracted zip content mismatch: got %q, want %q", got, expectedContent)
	}
}

func TestVerifyPandocBinary_Mock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping shell script mock test on Windows")
	}

	tmpDir := t.TempDir()

	validMock := filepath.Join(tmpDir, "mock-pandoc")
	if err := os.WriteFile(validMock, []byte("#!/bin/sh\necho 'pandoc 3.15'\n"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := pipeline.VerifyPandocBinary(validMock); err != nil {
		t.Errorf("expected valid mock to pass, got error: %v", err)
	}

	invalidMock := filepath.Join(tmpDir, "invalid-mock")
	if err := os.WriteFile(invalidMock, []byte("#!/bin/sh\necho 'something else'\n"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := pipeline.VerifyPandocBinary(invalidMock); err == nil {
		t.Errorf("expected invalid mock to fail verification, got nil")
	}
}

func TestEnsurePandocForPlatform(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Unsupported platform
	if _, err := pipeline.EnsurePandocForPlatform("unsupported-os-arch", tmpDir); err == nil {
		t.Errorf("expected error for unsupported platform, got nil")
	}

	// 2. Existing binary for non-host platform (windows-amd64)
	winDir := filepath.Join(tmpDir, "win")
	if err := os.MkdirAll(winDir, 0755); err != nil {
		t.Fatal(err)
	}
	winExe := filepath.Join(winDir, "pandoc.exe")
	if err := os.WriteFile(winExe, []byte("mock-win-pandoc"), 0755); err != nil {
		t.Fatal(err)
	}

	resPath, err := pipeline.EnsurePandocForPlatform("windows-amd64", winDir)
	if err != nil {
		t.Fatalf("expected existing binary to succeed, got: %v", err)
	}
	if resPath != winExe {
		t.Errorf("expected %s, got %s", winExe, resPath)
	}
}
