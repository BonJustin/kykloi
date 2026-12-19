package pipeline_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/BonJustin/wyrdgewin/assets"
	"github.com/BonJustin/wyrdgewin/internal/pipeline"
)

func TestStagePandocAssets(t *testing.T) {
	tmpDir := t.TempDir()

	staged, err := pipeline.StagePandocAssets(tmpDir)
	if err != nil {
		t.Fatalf("StagePandocAssets failed: %v", err)
	}

	if staged.StagingDir != filepath.Join(tmpDir, "staging") {
		t.Errorf("unexpected staging dir: %s", staged.StagingDir)
	}

	files := []struct {
		stagedPath string
		embedPath  string
	}{
		{staged.DefaultsYAML, "templates/html-config.yaml"},
		{staged.TemplateHTML, "templates/pandoc-template.html"},
		{staged.LuaFilter, "filters/translate-links.lua"},
	}

	for _, item := range files {
		info, err := os.Stat(item.stagedPath)
		if err != nil {
			t.Fatalf("staged file %s does not exist: %v", item.stagedPath, err)
		}
		if info.Size() == 0 {
			t.Errorf("staged file %s is empty", item.stagedPath)
		}

		diskBytes, err := os.ReadFile(item.stagedPath)
		if err != nil {
			t.Fatal(err)
		}

		embedBytes, err := assets.Content.ReadFile(item.embedPath)
		if err != nil {
			t.Fatal(err)
		}

		if string(diskBytes) != string(embedBytes) {
			t.Errorf("staged file %s does not match embedded source", item.stagedPath)
		}
	}

	if len(staged.GlobalDepsHash) != 64 {
		t.Errorf("expected 64-char sha256 hash, got %q", staged.GlobalDepsHash)
	}

	// Idempotency: re-running against the same directory should succeed without errors
	staged2, err := pipeline.StagePandocAssets(tmpDir)
	if err != nil {
		t.Fatalf("second call to StagePandocAssets failed: %v", err)
	}
	if staged2.GlobalDepsHash != staged.GlobalDepsHash {
		t.Errorf("hash mismatch on second stage run: %s vs %s", staged.GlobalDepsHash, staged2.GlobalDepsHash)
	}
}

func TestComputeGlobalDepsHash(t *testing.T) {
	tmpDir := t.TempDir()

	baseHash := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	bibPath := filepath.Join(tmpDir, "references.bib")
	if err := os.WriteFile(bibPath, []byte("@article{key1,\n  title={Paper 1}\n}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	hash1 := pipeline.ComputeGlobalDepsHash(baseHash, bibPath)
	if hash1 == baseHash {
		t.Errorf("expected hash1 to differ from baseHash")
	}

	// Modifying bibliography should change the hash
	if err := os.WriteFile(bibPath, []byte("@article{key2,\n  title={Paper 2}\n}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	hash2 := pipeline.ComputeGlobalDepsHash(baseHash, bibPath)
	if hash2 == hash1 {
		t.Errorf("expected hash2 to differ after modifying bibliography")
	}
}

func TestProbePandocVersion_Mock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping shell script mock test on Windows")
	}

	tmpDir := t.TempDir()

	// Mock valid pandoc 3.1.8
	mockValid := filepath.Join(tmpDir, "pandoc-valid")
	scriptValid := "#!/bin/sh\necho 'pandoc 3.1.8'\necho 'Compiled with pandoc-types 1.23'\n"
	if err := os.WriteFile(mockValid, []byte(scriptValid), 0755); err != nil {
		t.Fatal(err)
	}

	verStr, maj, min, ok, err := pipeline.ProbePandocVersion(mockValid)
	if err != nil {
		t.Fatalf("unexpected probe error: %v", err)
	}
	if !ok || maj != 3 || min != 1 || verStr != "3.1" {
		t.Errorf("expected 3.1 ok=true, got ver=%s maj=%d min=%d ok=%v", verStr, maj, min, ok)
	}

	// Mock older pandoc 2.19 (below minimum 3.0)
	mockOld := filepath.Join(tmpDir, "pandoc-old")
	scriptOld := "#!/bin/sh\necho 'pandoc 2.19.2'\n"
	if err := os.WriteFile(mockOld, []byte(scriptOld), 0755); err != nil {
		t.Fatal(err)
	}

	verStr, maj, min, ok, err = pipeline.ProbePandocVersion(mockOld)
	if err != nil {
		t.Fatalf("unexpected probe error: %v", err)
	}
	if ok {
		t.Errorf("expected pandoc 2.19 to fail minimum version check, got ok=true")
	}
	if maj != 2 || min != 19 || verStr != "2.19" {
		t.Errorf("unexpected version parse: %s (%d.%d)", verStr, maj, min)
	}
}
