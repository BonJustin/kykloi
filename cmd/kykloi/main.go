// Package main provides the CLI entry point and subcommand router for Kykloi.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"
)

var (
	// Version of the Kykloi engine (can be overridden via -ldflags "-X main.Version=...").
	Version = "0.1.0"
)

func init() {
	// If installed via 'go install ...@vX.Y.Z', automatically adopt the tagged version
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		Version = strings.TrimPrefix(info.Main.Version, "v")
	}
}

const (
	// UsageSynopsis provides concise command reference.
	UsageSynopsis = `Usage: kykloi [--vault <path>] <subcommand> [flags] [arguments]

Subcommands:
  new         Scaffold a new note with timestamp UID and YAML frontmatter
  backup      Create a deterministic ZIP archive of vault content with SHA-256 sidecar
  audit       Inspect vault health: broken links, security boundaries, stems, and citations
  normalize   Sanitize filenames to canonical UIDs and heal relative links in-place
  build       Compile static website and client search index (under construction)
  serve       Launch local preview server with byte-range support (under construction)
  vault       Manage default vault configuration (path, pin, unpin)
  portable    Stage cross-platform portable distribution with launchers and Pandoc toolchains
  version     Display engine version information
  help        Display this help message

Global Flags:
  --vault, -v <path>   Override vault root directory (or use KYKLOI_VAULT env)
  --help, -h           Show help for kykloi or a subcommand
  --version            Show engine version
`
)

func main() {
	// Set up signal context for clean exit on SIGINT/SIGTERM (Unix exit 130 on SIGINT)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := runContext(ctx, os.Args[1:]); err != nil {
		if errors.Is(err, context.Canceled) {
			os.Exit(130)
		}
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
		}
		os.Exit(1)
	}
}

func run(args []string) error {
	return runContext(context.Background(), args)
}

func runContext(ctx context.Context, args []string) error {
	if len(args) == 0 {
		fmt.Print(UsageSynopsis)
		return nil
	}

	var vaultFlag string
	var filteredArgs []string

	// Extract global --vault / -v flag whether placed before or after subcommand
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--vault" || arg == "-v" {
			if i+1 < len(args) {
				vaultFlag = args[i+1]
				i++
				continue
			}
			return errors.New("flag --vault requires a directory argument")
		}
		if len(arg) > 8 && arg[:8] == "--vault=" {
			vaultFlag = arg[8:]
			continue
		}
		filteredArgs = append(filteredArgs, arg)
	}

	if len(filteredArgs) == 0 {
		fmt.Print(UsageSynopsis)
		return nil
	}

	subcmd := filteredArgs[0]
	subArgs := filteredArgs[1:]

	switch subcmd {
	case "version", "--version":
		fmt.Printf("kykloi v%s\n", Version)
		return nil

	case "help", "--help", "-h":
		fmt.Print(UsageSynopsis)
		return nil

	case "new":
		return runNew(vaultFlag, subArgs)

	case "backup":
		return runBackup(vaultFlag, subArgs)

	case "audit":
		return runAudit(vaultFlag, subArgs)

	case "normalize":
		return runNormalize(vaultFlag, subArgs)

	case "build":
		return runBuild(vaultFlag, subArgs)

	case "serve":
		return runServe(ctx, vaultFlag, subArgs)

	case "vault":
		return runVaultCmd(vaultFlag, subArgs)

	case "portable":
		return runPortable(subArgs)

	default:
		return fmt.Errorf("unknown subcommand %q (run 'kykloi help' for usage)", subcmd)
	}
}
