# Kykloi (Κύκλοι)

**Kykloi** is an archival note-taking engine and static site publishing pipeline for plain-text Markdown vaults. It combines deterministic archiving, atomic filename normalization, automated link healing, client-side encrypted notes, KaTeX math typesetting, and in-browser full-text search powered by SQLite3 WASM FTS5.

The engine binary remains completely decoupled from user vault data: run it against any directory containing your notes without polluting the content.

---

## Features

- **Decoupled Vaults:** Operates against any local directory (`--vault <path>` or `KYKLOI_VAULT` env var).
- **Archival UID Convention:** Enforces clean, canonical filename slugs and timestamp UIDs (`YYYYMMDDHHMMSS-<slug>.md`).
- **Atomic Normalization & Link Healing:** Normalizes non-conforming filenames and heals broken markdown links in-place using a crash-safe write-ahead journal in SQLite.
- **Vault Auditing:** Detects broken internal links, unanchored citations, invalid stems, and security boundary violations before publishing.
- **Fast Static Site Generation:** Compiles Markdown notes into responsive, lightweight HTML with [Pico.css](https://picocss.com/) styling and [KaTeX](https://katex.org/) math rendering.
- **Client-Side Full-Text Search:** Automatically builds an optimized SQLite FTS5 database queried in-browser with SQLite3 WASM.
- **Zero-Knowledge Encrypted Notes:** Files in `/secure/` are encrypted with standard AES-256-GCM and decrypted on-demand in the browser via Web Crypto.
- **Deterministic Backups:** Creates deterministic ZIP archives of your vault accompanied by SHA-256 checksum sidecars.
- **Zero-Dependency CLI:** Embeds all templates, styles, fonts, and Lua filters directly into a single binary. No CGO required.

---

## Requirements

| Command | Requirements |
| :--- | :--- |
| `kykloi new`, `audit`, `normalize`, `backup`, `serve` | None (standalone binary) |
| `kykloi build` | [Pandoc](https://pandoc.org/) $\ge$ 3.0 installed in `$PATH` |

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
│   └── ledger.db                # Mutation journal and cache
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
