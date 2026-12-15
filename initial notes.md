# Initial Go Investigation

*I am looking in to learning Go as an alternative to Python. For learning, I thought it would be interesting to work on a Go version of Kykloi, because I already have extremely clear requirements and restraints defined, and know what the end structure should accomplish.*

## Go Project Layout

In `~/dev/wyrdgewin`. This is an initial concept of the eventual structure, as I have been reading about how packages and modules work in Go.

```text
kykloi/
├── cmd/
│   └── kykloi/
│       └── main.go          # CLI router (build, serve, normalize, audit, backup)
│
├── internal/                # Core domain packages
│   ├── vault/               # Vault discovery, frontmatter parsing, slugification
│   │   ├── scan.go          # Walking directory, ignoring junk/symlinks
│   │   ├── slug.go          # Timestamped slug generation and validation
│   │   └── note.go          # Frontmatter extraction & metadata types
│   │
│   ├── graph/               # Link extraction, audit, and healing
│   │   ├── graph.go         # Map of markdown targets & broken link detection
│   │   └── heal.go          # In-place markdown link rewriter
│   │
│   ├── ledger/              # Vault database management
│   │   └── db.go            # SQLite ledger (state tracking, content hashes)
│   │
│   ├── crypto/              # Security envelope
│   │   └── aesgcm.go        # AES-256-GCM + PBKDF2 (stdlib crypto)
│   │
│   ├── pipeline/            # Static site generator orchestration
│   │   ├── compiler.go      # Pandoc process invocation & workers
│   │   └── search.go        # Compiles the client-side search.db (FTS5)
│   │
│   ├── server/              # Preview daemon
│   │   └── server.go        # net/http file server (native byte-range support)
│   │
│   └── backup/              # Archival backups
│       └── zip.go           # Hardened, deterministic ZIP + SHA256 sidecar
│
├── assets/                  # Web and compilation assets (EMBEDDED into binary)
│   ├── embed.go             # //go:embed * - exposes assets to the pipeline
│   ├── templates/           # Pandoc HTML base templates
│   ├── filters/             # Lua filters (e.g., translate-links.lua)
│   └── web/                 # Static web runtime (CSS, SQLite WASM, search worker)
│
├── go.mod
├── go.sum
└── Makefile
```

## User Vault Layout

In a Go version, the vault would be completely seperate than the program.

```text
my-vault/
├── kykloi.yaml              # Vault identity (Title, brand, custom settings)
│
├── content/                 # User notes and source assets
│   ├── 20261116170353-welcome.md
│   ├── media/
│   │   └── diagram.png
│   └── secure/              # Files here get AES-GCM encrypted
│       └── 20261201090000-private-note.md
│
├── dist/                    # Compiled static website (generated)
│   ├── index.html
│   ├── search.db            # Client-side SQLite FTS5 search index
│   └── secure/              # .enc payloads & encrypted media
│
├── backups/                 # Generated ZIP archives + SHA-256 sidecars
│
└── .kykloi/                 # Internal engine metadata (safe to gitignore)
    ├── ledger.db            # State tracking, hashes, build cache
    └── logs/                # Audit reports, broken-links.log
```

## Host Cache Layout

This is where Pandoc or sandboxing would be. Go has a great feature of natively knowing where to find the host systems cache irrespective of OS with `os.UserCacheDir()`.

```text
~/.cache/kykloi/
├── pandoc/                  # Pandoc binary / sandbox staging (if applicable)
└── temp/                    # Temporary build artifacts during compilation
```

## Notes

* Go uses project directory structure to define package or module scope and access. The main application entry point is in `projectname/cmd/projectname/main.go`. In `projectname/internal` each subdirectory is an internal package, available only internally to the Go program.

* Go has built in standard library AES-GCM cryptography, no more discovery or Python fallback is necessary. Use the standard library `crypto/aes` and `crypto/cipher` packages.

* HTTP byte range requests and MIME types are handled automatically using Go's standard library server functionality.

* Static assets can be bundled directly into the compiled Go binaries (web fonts, pandoc config/templates, sqlite wasm, decrypt.js, etc.) However, this is not a viable way to manage Pandoc.

* Pandoc versions should be pinned to my own GitHub repo as my Python version did for best reliability. I can always distribute and use via flash drive, as I have all the needed binaries stored locally, but this is primarily for catastrophe or air-gapped environments.

* Allow a manual override flag or env var so that I can bypass the Pandoc download and point at a local binary for an airgapped environment.

## Questions

* Where should unit testing be stored, and how does it work in Go?

* How will I ensure a static Pandoc version appropriate to the host system is available in the host cache?

* Does Go handle SQLite with it's standard library? If not, how can I ensure the package used is a permanent resource for archival durability?
