package main

import (
	"context"
	"flag"
	"fmt"
	"time"

	"github.com/BonJustin/wyrdgewin/internal/pipeline"
	"github.com/BonJustin/wyrdgewin/internal/vault"
)

func runServe(ctx context.Context, vaultRoot string, args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	port := fs.Int("port", 8000, "Preview server port")
	fs.IntVar(port, "p", 8000, "Preview server port (shorthand)")
	host := fs.String("host", "127.0.0.1", "Host interface to bind")

	if err := fs.Parse(args); err != nil {
		return err
	}

	v, err := vault.Open(vaultRoot)
	if err != nil {
		return fmt.Errorf("resolving vault: %w", err)
	}

	srv, err := pipeline.NewServer(pipeline.ServerOptions{
		Host:    *host,
		Port:    *port,
		DistDir: v.DistDir(),
	})
	if err != nil {
		return fmt.Errorf("starting server: %w", err)
	}

	go func() {
		_ = srv.Start()
	}()

	fmt.Printf("Kykloi preview server running at %s\n", srv.URL())
	fmt.Printf("Serving: %s\n", v.DistDir())
	fmt.Println("Press Ctrl+C to stop.")

	// Wait for interrupt or context cancellation
	<-ctx.Done()

	fmt.Println("\nShutting down preview server...")
	stopCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return srv.Stop(stopCtx)
}
