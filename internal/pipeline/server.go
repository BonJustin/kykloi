// Package pipeline provides static site publishing and preview server daemon.
package pipeline

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func init() {
	// Register custom MIME types for WebAssembly, webmanifest, fonts, and encrypted media
	_ = mime.AddExtensionType(".wasm", "application/wasm")
	_ = mime.AddExtensionType(".woff2", "font/woff2")
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
	_ = mime.AddExtensionType(".enc", "application/octet-stream")
	_ = mime.AddExtensionType(".svg", "image/svg+xml")
	_ = mime.AddExtensionType(".js", "application/javascript")
	_ = mime.AddExtensionType(".css", "text/css")
}

// ServerOptions configures the preview HTTP server.
type ServerOptions struct {
	Host        string
	Port        int
	MaxAttempts int
	DistDir     string
}

// DefaultServerOptions returns recommended preview defaults.
func DefaultServerOptions(distDir string) ServerOptions {
	return ServerOptions{
		Host:        "127.0.0.1",
		Port:        8000,
		MaxAttempts: 15,
		DistDir:     distDir,
	}
}

// Server encapsulates the preview HTTP daemon.
type Server struct {
	httpServer *http.Server
	listener   net.Listener
	Host       string
	Port       int
	DistDir    string
}

// NewServer initializes a preview server binding to the first available port
// within [opts.Port, opts.Port + opts.MaxAttempts).
func NewServer(opts ServerOptions) (*Server, error) {
	if opts.Host == "" {
		opts.Host = "127.0.0.1"
	}
	if opts.Port <= 0 {
		opts.Port = 8000
	}
	if opts.MaxAttempts <= 0 {
		opts.MaxAttempts = 15
	}

	absDist, err := filepath.Abs(opts.DistDir)
	if err != nil {
		return nil, fmt.Errorf("resolving dist path: %w", err)
	}

	ln, boundPort, err := listenWithFallback(opts.Host, opts.Port, opts.MaxAttempts)
	if err != nil {
		return nil, fmt.Errorf("binding listener: %w", err)
	}

	handler := NewVaultHandler(absDist)

	srv := &http.Server{
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		httpServer: srv,
		listener:   ln,
		Host:       opts.Host,
		Port:       boundPort,
		DistDir:    absDist,
	}, nil
}

// Start begins serving HTTP requests asynchronously.
func (s *Server) Start() error {
	if s.listener == nil {
		return errors.New("server listener is nil")
	}
	err := s.httpServer.Serve(s.listener)
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Stop gracefully shuts down the server.
func (s *Server) Stop(ctx context.Context) error {
	if s.httpServer == nil {
		return nil
	}
	return s.httpServer.Shutdown(ctx)
}

// URL returns the standard access URL for the server.
func (s *Server) URL() string {
	host := s.Host
	if host == "0.0.0.0" || host == "127.0.0.1" {
		host = "localhost"
	}
	return fmt.Sprintf("http://%s:%d", host, s.Port)
}

// NewVaultHandler constructs the HTTP handler for static assets with
// RFC 7233 byte-range support, cache-control headers, and unbuilt-vault detection.
func NewVaultHandler(distDir string) http.Handler {
	fileServer := http.FileServer(http.Dir(distDir))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent caching during local preview
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Accept-Ranges", "bytes")

		// Check if vault dist directory and index.html exist
		indexPath := filepath.Join(distDir, "index.html")
		if _, err := os.Stat(indexPath); err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`<!DOCTYPE html>
<html>
<head><title>Vault Unbuilt</title><meta charset="utf-8"></head>
<body style="font-family: system-ui, sans-serif; padding: 2rem; max-width: 600px; margin: auto;">
  <h2>Vault Preview Unavailable</h2>
  <p>The static site has not been generated yet or is currently building.</p>
  <p>Run <code>kykloi build</code> in your terminal to compile the vault.</p>
</body>
</html>`))
			return
		}

		// Clean URL support: if path doesn't have an extension and isn't root,
		// check if a corresponding .html file exists
		cleanPath := filepath.Clean(r.URL.Path)
		if cleanPath != "/" && filepath.Ext(cleanPath) == "" {
			htmlCandidate := filepath.Join(distDir, filepath.FromSlash(strings.TrimPrefix(cleanPath, "/"))+".html")
			if info, err := os.Stat(htmlCandidate); err == nil && !info.IsDir() {
				http.ServeFile(w, r, htmlCandidate)
				return
			}
		}

		// Delegate to standard library file server (native RFC 7233 range requests)
		fileServer.ServeHTTP(w, r)
	})
}

func listenWithFallback(host string, startPort, maxAttempts int) (net.Listener, int, error) {
	for port := startPort; port < startPort+maxAttempts; port++ {
		addr := fmt.Sprintf("%s:%d", host, port)
		ln, err := net.Listen("tcp", addr)
		if err == nil {
			return ln, port, nil
		}
	}
	return nil, 0, fmt.Errorf("unable to bind to any port in range [%d, %d)", startPort, startPort+maxAttempts)
}
