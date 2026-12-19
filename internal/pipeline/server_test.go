package pipeline_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BonJustin/wyrdgewin/internal/pipeline"
)

func TestServer_Start_And_Stop(t *testing.T) {
	tmpDir := t.TempDir()
	distDir := filepath.Join(tmpDir, "dist")
	if err := os.MkdirAll(distDir, 0755); err != nil {
		t.Fatal(err)
	}

	indexHTML := "<h1>Welcome to Preview</h1>"
	if err := os.WriteFile(filepath.Join(distDir, "index.html"), []byte(indexHTML), 0644); err != nil {
		t.Fatal(err)
	}

	srv, err := pipeline.NewServer(pipeline.ServerOptions{
		Host:        "127.0.0.1",
		Port:        0, // Random ephemeral port
		MaxAttempts: 1,
		DistDir:     distDir,
	})
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	go func() {
		_ = srv.Start()
	}()

	// Query index
	reqURL := fmt.Sprintf("http://127.0.0.1:%d/index.html", srv.Port)
	resp, err := http.Get(reqURL)
	if err != nil {
		t.Fatalf("GET /index.html failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != indexHTML {
		t.Errorf("expected %q, got %q", indexHTML, string(body))
	}

	// Verify Cache-Control and Accept-Ranges
	if !strings.Contains(resp.Header.Get("Cache-Control"), "no-cache") {
		t.Errorf("expected no-cache Cache-Control, got: %s", resp.Header.Get("Cache-Control"))
	}
	if resp.Header.Get("Accept-Ranges") != "bytes" {
		t.Errorf("expected Accept-Ranges: bytes, got: %s", resp.Header.Get("Accept-Ranges"))
	}

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.Stop(ctx); err != nil {
		t.Fatalf("server stop failed: %v", err)
	}
}

func TestServer_AutoPortFallback(t *testing.T) {
	tmpDir := t.TempDir()
	distDir := filepath.Join(tmpDir, "dist")
	_ = os.MkdirAll(distDir, 0755)
	_ = os.WriteFile(filepath.Join(distDir, "index.html"), []byte("ok"), 0644)

	// Block a port with a raw listener
	blocker, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Close()

	blockedPort := blocker.Addr().(*net.TCPAddr).Port

	// Server configured to start on blockedPort should increment and succeed on next port
	srv, err := pipeline.NewServer(pipeline.ServerOptions{
		Host:        "127.0.0.1",
		Port:        blockedPort,
		MaxAttempts: 10,
		DistDir:     distDir,
	})
	if err != nil {
		t.Fatalf("expected port fallback to succeed, got error: %v", err)
	}
	defer func() { _ = srv.Stop(context.Background()) }()

	if srv.Port == blockedPort {
		t.Errorf("expected port to differ from blockedPort %d, got %d", blockedPort, srv.Port)
	}
}

func TestServer_MIMETypes(t *testing.T) {
	tmpDir := t.TempDir()
	distDir := filepath.Join(tmpDir, "dist")
	_ = os.MkdirAll(distDir, 0755)
	_ = os.WriteFile(filepath.Join(distDir, "index.html"), []byte("ok"), 0644)

	files := map[string]string{
		"engine.wasm":      "application/wasm",
		"site.webmanifest": "application/manifest+json",
		"font.woff2":       "font/woff2",
		"data.enc":         "application/octet-stream",
	}

	for f := range files {
		_ = os.WriteFile(filepath.Join(distDir, f), []byte("binary data"), 0644)
	}

	srv, err := pipeline.NewServer(pipeline.ServerOptions{
		Host:        "127.0.0.1",
		Port:        0,
		MaxAttempts: 1,
		DistDir:     distDir,
	})
	if err != nil {
		t.Fatal(err)
	}

	go func() { _ = srv.Start() }()
	defer func() { _ = srv.Stop(context.Background()) }()

	for f, expectedMime := range files {
		reqURL := fmt.Sprintf("http://127.0.0.1:%d/%s", srv.Port, f)
		resp, err := http.Get(reqURL)
		if err != nil {
			t.Fatalf("GET %s failed: %v", f, err)
		}
		_ = resp.Body.Close()

		contentType := resp.Header.Get("Content-Type")
		if !strings.HasPrefix(contentType, expectedMime) {
			t.Errorf("file %s: expected Content-Type %s, got %s", f, expectedMime, contentType)
		}
	}
}

func TestServer_RangeRequests(t *testing.T) {
	tmpDir := t.TempDir()
	distDir := filepath.Join(tmpDir, "dist")
	_ = os.MkdirAll(distDir, 0755)
	_ = os.WriteFile(filepath.Join(distDir, "index.html"), []byte("ok"), 0644)

	testData := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	targetPath := filepath.Join(distDir, "search.db")
	_ = os.WriteFile(targetPath, []byte(testData), 0644)

	srv, err := pipeline.NewServer(pipeline.ServerOptions{
		Host:        "127.0.0.1",
		Port:        0,
		MaxAttempts: 1,
		DistDir:     distDir,
	})
	if err != nil {
		t.Fatal(err)
	}

	go func() { _ = srv.Start() }()
	defer func() { _ = srv.Stop(context.Background()) }()

	// Send Range: bytes=10-19
	reqURL := fmt.Sprintf("http://127.0.0.1:%d/search.db", srv.Port)
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Range", "bytes=10-19")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Range request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("expected 206 Partial Content, got %d", resp.StatusCode)
	}

	expectedRange := fmt.Sprintf("bytes 10-19/%d", len(testData))
	if resp.Header.Get("Content-Range") != expectedRange {
		t.Errorf("expected Content-Range %q, got %q", expectedRange, resp.Header.Get("Content-Range"))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	expectedSlice := testData[10:20]
	if string(body) != expectedSlice {
		t.Errorf("expected range body %q, got %q", expectedSlice, string(body))
	}
}

func TestServer_UnbuiltVault_503(t *testing.T) {
	tmpDir := t.TempDir()
	emptyDist := filepath.Join(tmpDir, "dist")
	_ = os.MkdirAll(emptyDist, 0755) // no index.html

	srv, err := pipeline.NewServer(pipeline.ServerOptions{
		Host:        "127.0.0.1",
		Port:        0,
		MaxAttempts: 1,
		DistDir:     emptyDist,
	})
	if err != nil {
		t.Fatal(err)
	}

	go func() { _ = srv.Start() }()
	defer func() { _ = srv.Stop(context.Background()) }()

	reqURL := fmt.Sprintf("http://127.0.0.1:%d/index.html", srv.Port)
	resp, err := http.Get(reqURL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("expected 503 Service Unavailable for unbuilt vault, got %d", resp.StatusCode)
	}
}

func TestServer_CleanURL(t *testing.T) {
	tmpDir := t.TempDir()
	distDir := filepath.Join(tmpDir, "dist")
	_ = os.MkdirAll(distDir, 0755)
	_ = os.WriteFile(filepath.Join(distDir, "index.html"), []byte("root"), 0644)
	_ = os.WriteFile(filepath.Join(distDir, "my-note.html"), []byte("my note content"), 0644)

	srv, err := pipeline.NewServer(pipeline.ServerOptions{
		Host:        "127.0.0.1",
		Port:        0,
		MaxAttempts: 1,
		DistDir:     distDir,
	})
	if err != nil {
		t.Fatal(err)
	}

	go func() { _ = srv.Start() }()
	defer func() { _ = srv.Stop(context.Background()) }()

	// Request clean URL /my-note should serve /my-note.html
	reqURL := fmt.Sprintf("http://127.0.0.1:%d/my-note", srv.Port)
	resp, err := http.Get(reqURL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK for clean URL, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "my note content" {
		t.Errorf("expected 'my note content', got %q", string(body))
	}
}
