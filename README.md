# Kykloi (Κύκλοι)

**Kykloi** is an archival note-taking engine and static site publishing pipeline for plain-text Markdown vaults. It combines deterministic archiving, atomic filename normalization, automated link healing, client-side encrypted notes, KaTeX math typesetting, and in-browser full-text search powered by SQLite3 WASM FTS5.

The engine binary remains completely decoupled from user vault data: run it against any directory containing your notes without polluting the content.

---

## Features

- **Decoupled Vaults:** Operates against any local directory (`--vault <path>` or `KYKLOI_VAULT` env var).
- **Archival UID Convention:** Enforces clean, canonical filename slugs and timestamp UIDs (`YYYYMMDDHHMMSS-<slug>.md`).
- **Atomic Normalization & Link Healing:** Normalizes non-conforming filenames and heals broken markdown links in-place using a crash-safe write-ahead journal in SQLite.
- **Vault Auditing:** Detects broken internal links, unanchored citations, invalid stems, and security boundary violations before publishing.
- **Deterministic Toolchain & Pinned Pandoc 3.15:** Automatically provisions and cryptographically verifies pinned Pandoc 3.15 (with SHA-256 verification and automatic provisioning) into an isolated cache, while gracefully supporting existing system Pandoc $\ge$ 3.0 or `KYKLOI_PANDOC` overrides.
- **Zero-Trace Vault Scoping:** Runtime templates, Lua filters, and compiler staging are completely self-contained inside `.kykloi/`, leaving user notes, media assets, and vault roots untouched.
- **Cross-Platform Portable Drive Staging:** Packages multi-platform binaries and launcher scripts onto external USB drives (`kykloi portable`), enabling turnkey note authoring and publishing on any machine with zero host installation.
- **Fast Static Site Generation:** Compiles Markdown notes into responsive, lightweight HTML with [Pico.css](https://picocss.com/) styling and [KaTeX](https://katex.org/) math rendering.
- **Client-Side Full-Text Search:** Automatically builds an optimized SQLite FTS5 database queried in-browser with SQLite3 WASM.
- **Zero-Knowledge Encrypted Notes:** Files in `/secure/` are encrypted with standard AES-256-GCM and decrypted on-demand in the browser via Web Crypto.
- **Deterministic Backups:** Creates deterministic ZIP archives of your vault accompanied by SHA-256 checksum sidecars.
- **Zero-Dependency CLI:** Embeds all templates, styles, fonts, and Lua filters directly into a single binary. No CGO required.

---

## Requirements

| Command | Requirements |
| :--- | :--- |
| `kykloi new`, `audit`, `normalize`, `backup`, `serve`, `vault`, `portable` | None (standalone binary) |
| `kykloi build` | None required upfront. Automatically provisions and cryptographically verifies pinned [Pandoc 3.15](https://pandoc.org/) into an isolated cache, while also gracefully supporting system Pandoc $\ge$ 3.0 in `$PATH` or custom binary paths via `KYKLOI_PANDOC`. |

---

## Installation

### 1. Download Pre-Compiled Binaries (Recommended)

Download the latest binary for your operating system and architecture from the [GitHub Releases](https://github.com/BonJustin/kykloi/releases) page.

Extract the archive and move `kykloi` into your `$PATH`:

```bash
tar -xzf kykloi_*_linux_amd64.tar.gz
sudo mv kykloi /usr/local/bin/
```

### 2. Via `go install`

If you have Go installed on your machine:

```bash
go install github.com/BonJustin/kykloi/cmd/kykloi@latest
```

### 3. Build from Source

```bash
git clone https://github.com/BonJustin/kykloi.git
cd kykloi
go build -o kykloi ./cmd/kykloi
```

---

## Quick Start: Creating a New Vault

A **Vault** is any directory containing your Markdown notes.

### 1. Initialize a new vault and create your first note

```bash
mkdir my-notes && cd my-notes
git init

# Scaffold directory structure and create the first note
kykloi new "Index Note"
```

This creates the standard vault layout:

```text
my-notes/
├── content/                     # User notes and media assets
│   ├── 20261219120000-index-note.md
│   └── references.bib           # (Optional) Central bibliography
├── .kykloi/                     # Engine state (SQLite ledger, logs, config)
│   ├── kykloi.yaml              # Vault configuration
│   ├── ledger.db                # Mutation journal and cache
│   └── staging/                 # Self-contained compiler templates & filters (generated)
├── about.md                     # (Optional) Shown in site "About" modal
├── dist/                        # Compiled static site (generated)
└── backups/                     # ZIP backup archives (generated)
```

### 2. Configure Vault Branding

Edit `.kykloi/kykloi.yaml`:

```yaml
vault_title: "My Digital Garden"
brand_text: "Notes"
title_prefix: "Garden :: "
```

### 3. Authoring Notes

Notes are standard Markdown with YAML frontmatter:

```markdown
---
title: "Project Architecture"
date_edtf: "2026-12-19"
keywords: ["engineering", "architecture"]
---

# Project Architecture

Links to other notes use standard relative syntax:
[System Design](20261219150000-system-design.md)

Citations automatically reference `content/references.bib`:
As described by [@knuth1984].
```

---

## CLI Reference

```text
Usage: kykloi [--vault <path>] <subcommand> [flags] [arguments]

Subcommands:
  new         Scaffold a new note with timestamp UID and YAML frontmatter
  audit       Inspect vault integrity: broken links, security boundaries, stems, and citations
  normalize   Sanitize filenames to canonical UIDs and heal relative links in-place
  build       Compile static website, assets, and client search index
  serve       Launch local preview server with byte-range support
  backup      Create a deterministic ZIP archive of vault with SHA-256 sidecar
  vault       Inspect or configure default vault settings (path, pin, unpin)
  portable    Stage cross-platform portable distribution with launchers and Pandoc toolchains

Global Flags:
  --vault, -v <path>   Override vault root directory (or use KYKLOI_VAULT env)
  --help, -h           Show help for kykloi or a subcommand
  --version            Show engine version
```

### `kykloi new`

Scaffolds a new note with YAML frontmatter and timestamp UID.

```bash
# Interactive creation (prompts for title, subdirectory, and secure status):
kykloi new

# Direct creation: content/YYYYMMDDHHMMSS-project-plan.md
kykloi new "Project Plan"

# Note without timestamp prefix: content/project-plan.md
kykloi new -t=false "Project Plan"

# Subdirectory note: content/guides/project-plan.md
kykloi new -d "guides" "Project Plan"

# Encrypted note: content/secure/project-plan.md
kykloi new -s "Confidential Note"
```

### `kykloi audit`

Inspects vault integrity: scans for broken relative links, invalid filename stems, unanchored citations, and boundary leaks (e.g. public notes pointing into `/secure/`).

```bash
kykloi audit
```

### `kykloi normalize`

Sanitizes filenames to canonical slugs and automatically heals relative links in-place across the vault using an atomic write-ahead journal.

```bash
# Preview changes without modifying files:
kykloi normalize --dry-run

# Apply mutations:
kykloi normalize
```

### `kykloi build`

Compiles static HTML, assets, and client-side SQLite FTS5 search index to `dist/`.

```bash
kykloi build

# If the vault contains encrypted notes in /secure/:
# 1. Interactive terminal: prompts securely with masked input
kykloi build

# 2. Automation & CI: set KYKLOI_PASSPHRASE
export KYKLOI_PASSPHRASE="my-passphrase"
kykloi build

# 3. Explicit command flag
kykloi build --password "my-passphrase"
```

### `kykloi serve`

Runs a local preview server with HTTP byte-range support serving `dist/`.

```bash
kykloi serve --port 8000
```

### `kykloi backup`

Creates a deterministic ZIP archive in `backups/` with a SHA-256 sidecar.

```bash
kykloi backup
kykloi backup --name "archive-2026.zip"
```

### `kykloi vault`

Inspects or configures the global default vault (`~/.config/kykloi/config.yaml`).

```bash
# Display the active vault root and resolution source:
kykloi vault

# Pin a default vault so you can run commands from any working directory:
kykloi vault pin /path/to/my-vault

# Unpin the default vault:
kykloi vault unpin
```

### `kykloi portable`

Stages a complete, self-contained multi-platform distribution onto an external USB drive or staging directory. The bundle packages universal launcher scripts alongside isolated binaries for Linux, macOS, and Windows, allowing you to carry your notes, compiler toolchain, and engine on a single flash drive and work on any host without installing dependencies.

```bash
# Stage to default directory (./portable):
kykloi portable

# Stage directly onto an external USB flash drive:
kykloi portable --out /media/user/USBDRIVE

# Stage only specific platforms (comma-separated):
kykloi portable --out /media/user/USBDRIVE --platforms linux-amd64,windows-amd64

# Use pre-built Kykloi binaries instead of compiling from source:
kykloi portable --out /media/user/USBDRIVE --bin-dir ./dist

# Clean previous portable staging before populating:
kykloi portable --out /media/user/USBDRIVE --clean

# Preview staging actions without copying or downloading files:
kykloi portable --out /media/user/USBDRIVE --dry-run
```

#### Flags

| Flag | Description |
| :--- | :--- |
| `--out`, `-o`, `--target`, `-t <path>` | Destination directory for the portable bundle (defaults to `portable` or first positional argument) |
| `--platforms <list>` | Comma-separated target platforms (default: `linux-amd64, linux-arm64, darwin-amd64, darwin-arm64, windows-amd64`) |
| `--bin-dir <path>` | Directory containing pre-built Kykloi binaries (avoids compiling from source) |
| `--skip-pandoc` | Skip downloading and staging Pandoc binaries |
| `--skip-kykloi` | Skip compiling and staging Kykloi binaries |
| `--clean`, `-c` | Remove existing `.tools/` and root launcher scripts before staging |
| `--dry-run`, `-n` | Preview staging actions without writing files |
| `--verbose`, `-v` | Display verbose staging progress |

#### Staged Drive Layout

```text
USBDRIVE/
├── kykloi                       # POSIX shell launcher (Linux & macOS)
├── kykloi.bat                   # Windows Command Prompt launcher
├── kykloi.ps1                   # Windows PowerShell launcher
├── .tools/                      # Platform-isolated binary toolchains
│   ├── linux-amd64/             # kykloi, pandoc
│   ├── linux-arm64/             # kykloi, pandoc
│   ├── darwin-amd64/            # kykloi, pandoc
│   ├── darwin-arm64/            # kykloi, pandoc
│   └── windows-amd64/           # kykloi.exe, pandoc.exe
├── content/                     # (Optional) User notes and media assets
└── .kykloi/                     # (Optional) Vault configuration and ledger
```

#### Running off the USB Drive

Insert the drive into any host machine and run commands directly through the root launcher script:

##### Linux & macOS (Terminal)

```bash
cd /media/user/USBDRIVE
./kykloi build
./kykloi new "Field Notes"
./kykloi serve
```

##### Windows (Command Prompt & PowerShell)

```cmd
cd D:\
kykloi.bat build
```

```powershell
cd D:\
.\kykloi.ps1 build
```

#### Smart Launcher Behaviors

- **Automatic Architecture & OS Resolution:** Detects the host operating system and CPU architecture (`amd64` / `arm64`) to dispatch the exact matching binary from `.tools/<platform>/`.
- **Seamless `noexec` Fallback:** If the external drive is mounted with `noexec` restrictions (disallowing direct execution from USB filesystems), the POSIX launcher automatically stages binaries into a temporary host directory (`$TMPDIR` or `/tmp`), sets execution permissions, establishes signal traps (`EXIT`, `INT`, `TERM`) for atomic cleanup upon completion, and runs transparently.
- **macOS Gatekeeper Handling:** Automatically clears quarantine flags (`com.apple.quarantine`) on Darwin hosts.
- **Bundled Toolchain Forwarding:** Exports `KYKLOI_PANDOC` to point directly to the matching platform's Pandoc binary.
- **Drive-Root Default Scoping:** Automatically defaults `KYKLOI_VAULT` to the USB drive root if not explicitly configured, enabling zero-configuration portable note management.

---

## Development & Automated Releases

### Testing

```bash
go test ./...
```

### Local Multi-Platform Build

```bash
goreleaser release --snapshot --clean
```

### Publishing Releases

When a semantic version tag is pushed to GitHub, GitHub Actions builds and publishes all assets automatically:

```bash
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```

---

## License

This project is licensed under the MIT License.
