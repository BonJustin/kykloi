# Kykloi

## 1. Project Overview & Core Architecture

* **Archival Philosophy**: Offline-first, deterministic knowledge vault compiler transforming plain-text Markdown repositories into self-contained, client-side searchable static HTML distributions.
* **Zero External Dependencies**: Core engine operates exclusively on the Python standard library (no third-party `pip` dependencies; `dependencies = []`).
* **Document Compilation**: Uses Pandoc (>= 3.0) via Lua filters to compile CommonMark Markdown to semantic, accessible HTML.
* **Deterministic Ledger**: SQLite catalog (`vault-index.db`) indexes document metadata, cryptographic SHA-256 digests, citation keys, and relative link graphs.
* **Client-Side Search**: Compiles an offline SQLite FTS5 database (`search.db`) queried in the browser via SQLite WASM and Web Workers.
* **Selective Vault Encryption**: Content placed in `content/secure/` is compiled to AES-256-GCM encrypted payloads (`.enc`) and decrypted client-side via the browser Web Cryptography API (`window.crypto.subtle`).
* **Hardware Acceleration**: Automatic C-ABI crypto acceleration via native system libraries (macOS CommonCrypto, Windows CNG/BCrypt, POSIX OpenSSL `libcrypto`) with a pure-Python fallback.
* **Portable Appliance**: Portable toolchain bootstrapping enables running entirely off air-gapped removable media (flash drives) across Linux, macOS, and Windows without host installation.

---

## 2. Workspace & Filesystem Layout

```text
kykloi/
├── content/                    # Source archival vault (Markdown notes and media)
│   └── secure/                 # Encrypted subtree (compiled to client-side encrypted blobs)
├── dist/                       # Compiled static site distribution (web root)
├── backups/                    # Default destination for deterministic vault zip archives
├── logs/                       # Rotating application telemetry and test reports
├── test-content/               # Test fixtures and reference integration content
├── tests/                      # Modular unit and integration test suites
├── launch.sh                   # POSIX launcher wrapper (Linux & macOS)
├── launch.bat                  # Windows batch launcher wrapper
├── pyproject.toml              # Standard Python packaging metadata
└── src/kykloi/                 # Core engine package
    ├── __main__.py             # Executable module entry point (`python -m kykloi`)
    ├── backup.py               # Archival backup generator (hardened ZIP + SHA-256 sidecar)
    ├── paths.py                # Centralized workspace path resolution
    ├── config.json             # Vault identity configuration (title, brand, tab prefix)
    ├── about.md                # Default vault about/colophon content
    ├── test_runner.py          # Field test harness and environment diagnostic suite
    ├── cli/                    # Unified command-line interface & server
    │   ├── __main__.py         # CLI module entry point (`python -m kykloi.cli`)
    │   ├── main.py             # CLI parser and unified subcommand router
    │   ├── server.py           # Threaded HTTP preview server and range handler
    │   └── tui.py              # Interactive console control plane (TUI)
    ├── core/                   # Shared foundational utilities
    │   ├── citations.py        # Leaf AST citation extraction
    │   ├── config.py           # Vault configuration loader
    │   ├── frontmatter.py      # Frontmatter parser and serializer
    │   ├── logger.py           # Centralized rotating file and console telemetry
    │   ├── markdown.py         # Code-block masking and link parsing
    │   └── slugify.py          # Deterministic stem slugification routines
    ├── crypto/                 # AES-256-GCM encryption & hardware acceleration
    │   ├── c_abi.py            # OpenSSL / CommonCrypto / CNG C-ABI accelerator
    │   ├── envelope.py         # Encrypted container serialization
    │   ├── kat.py              # Known Answer Test cryptographic validation
    │   ├── pure.py             # Pure-Python AES-GCM fallback
    │   └── resolver.py         # Hardware acceleration capability probe
    ├── normalize/              # Vault ledger, sanitization, and link healing
    │   ├── cli.py              # Normalized CLI entry point and audit runner
    │   ├── engine.py           # Diff and rename computation engine
    │   ├── graph.py            # Link extraction, validation, and healing graph
    │   ├── citations.py        # Vault-level citation reconciliation
    │   └── vault-index.db      # SQLite ledger index file
    ├── pipelines/              # Extensible publishing pipeline subsystem
    │   ├── base.py             # BasePipeline abstract interface & PipelineResult
    │   └── html_ssg/           # High-performance HTML static site generator
    │       ├── compiler.py     # Pandoc worker compilation runner
    │       ├── pipeline.py     # HtmlSSGPipeline implementation
    │       ├── search.py       # Offline SQLite FTS5 search index builder
    │       ├── html-config.yaml # Pandoc metadata configuration
    │       ├── translate-links.lua # AST link translation filter (maps .md -> .html)
    │       ├── templates/      # Pandoc HTML templates
    │       ├── root/           # Static site root assets (manifest, favicons)
    │       └── assets/         # CSS (Pico), JS (SQLite WASM), fonts, KaTeX
    ├── storage/                # Canonical storage abstractions
    │   ├── db.py               # VaultDB SQLite ledger interface
    │   └── scanner.py          # Vault filesystem scanner and SHA-256 digest
    └── tools/                  # Offline runtime management
        ├── fetch_tools.py      # Portable toolchain fetcher and hash verification
        ├── verify_manifest.py  # Checksum integrity auditor for downloaded archives
        ├── pandoc.py           # Pandoc binary discovery and execution wrapper
        ├── tools-manifest.json # Cryptographic manifest of portable Python & Pandoc archives
        └── archives/           # Local staging cache for pre-packaged toolchain tarballs
```

---

## 3. Vault Invariants & Conventions

* **Low-Mutation Archival Standard**: Kykloi never modifies the internal text of user Markdown files with the sole exception of internal link healing to prevent broken references when renaming notes.
* **Deterministic File Stem Slugs**: `YYYYMMDDHHMMSS-kebab-case-title.ext`
  * Leading 14-digit UTC/local timestamp prefix.
  * Hyphen-separated lowercase alphanumeric stem.
  * Preserved extension (`.md`, `.png`, `.jpg`, `.pdf`, etc.).
* **Standard Frontmatter**: Canonical YAML block at file origin:

  ```yaml
  ---
  title: "Document Title"
  date_edtf: "YYYY-MM-DD"
  keywords: ["tag1", "tag2"]
  ---
  ```

* **Relative Link Architecture**:
  * **Explicitly Disallowed**: Proprietary wikilinks (`[[target]]`) are deliberately unsupported to ensure total repository legibility without an active indexer or proprietary application.
  * **Standard Markdown Links**: `[Label](path/to/20261116170353-target-note.md)`
  * **Media Embeds**: `![Alt Text](media/diagram.png)`
  * **Pandoc Citations**: `[@citation_key]`
  * **Link Translation**: The compiler translates relative `.md` and `.markdown` paths to `.html` in distribution artifacts while leaving source documents intact.
* **Citations & Bibliography**:
  * **Syntax**: Standard Pandoc citations (`[@citekey]` or `@citekey`).
  * **Vault Library**: Auto-discovers any `references.bib`, `library.bib`, or `bibliography.bib` placed anywhere inside `content/`.
  * **Document Overrides**: Notes can define local frontmatter overrides (`bibliography: custom.bib`, `csl: style.csl`, or embedded `references: [...]`).
  * **Selective Scoping**: Compiled HTML only includes references cited in that specific document.
* **Security Boundaries**:
  * Root boundary: Relative paths escaping `content/` (`../`) trigger critical boundary errors.
  * Context boundary: Public documents embedding `/secure/` media (or vice-versa) trigger isolation boundary violations.
* **Junk Path Filtering**: Automatic exclusion of OS/editor artifacts:
  * `.DS_Store`, `Thumbs.db`, `desktop.ini`
  * Version control directories (`.git/`, `.svn/`, `.hg/`)
  * Editor swap and backup files (`*~`, `.*.swp`, `.#*`)

---

## 4. Prerequisites & Runtime Hydration Model

### 4.1 System Requirements

1. **Python**: Version `>= 3.10` (tested through `3.14`).
2. **Pandoc**: Version `>= 3.1.11` (compiled against pandoc AST v1.23+).

### 4.2 Runtime Resolution Hierarchy

When launched via `launch.sh` or `launch.bat`:

1. **Host Probing**: Probes system `$PATH` and standard system trees (`/opt/homebrew`, `/usr/local`, `%LOCALAPPDATA%`, `py -3`). If a compatible Python is found, it is executed directly.
2. **Portable Fallback**: If no compatible host runtime exists (or `--force-fallback` is passed), the launcher extracts a pre-packaged portable standalone Python archive from `src/kykloi/tools/archives/` into an executable runtime cache.
3. **Execution Partition Resolution**: Probes target directories in order to bypass `noexec` mounts:
   * `$KYKLOI_RUNTIME_DIR` (explicit user override)
   * `${XDG_CACHE_HOME:-~/.cache}/kykloi` (POSIX) or `%TEMP%\kykloi_runtime_*` (Windows)
   * `/var/tmp/kykloi`
   * `/tmp/kykloi`
   * *Aborts with diagnostic guidance if all available partitions reject execution.*
4. **Integrity Verification**: Portable archives are verified against `src/kykloi/tools/tools-manifest.json` via SHA-256 before extraction.

---

## 5. Interactive Control Plane (CLI / TUI)

Invoking `./launch.sh`, `launch.bat`, `kykloi`, or `python3 -m kykloi` in an interactive terminal (TTY) without a subcommand starts the background preview HTTP server and displays the interactive control plane:

```text
============================== KYKLOI - MAIN ==============================
  Status:     Vault: Ready (http://127.0.0.1:8000/)
  Passphrase: [Set]
  Ledger:     [Indexed (X notes, Y assets)]
  Crypto:     [OpenSSL (C-ABI libcrypto.so.3)]
===========================================================================
  [1] Vault & Content Management
  [2] Vault Backups & Storage
  [3] Security & Cryptography
  [4] Toolchain & Diagnostics
  [5] Static Website Generation
  [0] Exit
===========================================================================
```

### Menu Structure & Recipe Breakdown

#### 1. Vault & Content Management (`KYKLOI > VAULT & CONTENT MANAGEMENT`)

* `[1] New Markdown Document`: Interactive wizard generating a new note with slugified stem, valid EDTF date, and standard YAML frontmatter.
* `[2] Audit Vault Health (Read-Only)`: Non-destructive, read-only analysis of filenames, directory structure, dead relative links, unanchored citations, and security boundary violations; writes `logs/broken-links.log`.
* `[3] Normalize Filenames & Heal Internal Links`: Interactively calculates and applies on-disk physical renames (`YYYYMMDDHHMMSS-slug`), heals markdown links in-place, synchronizes SQLite catalog, and prunes empty directories.
* `[4] Vault Status Summary`: Detailed scorecard of cataloged notes, media assets, citations, frontmatter records, and build artifacts from `vault-index.db`.
* `[0] Back to Main Menu`

#### 2. Vault Backups & Storage (`KYKLOI > VAULT BACKUPS & STORAGE`)

* `[1] Backup Vault to ZIP`: Compresses `content/` into a timestamped zip archive with a companion SHA-256 verification sidecar in `backups/`, prompting to prune older archives.
* `[2] Purge Caches & Temp Files`: Clears ephemeral caches, `.norm_case_tmp_*` remnants, Python bytecode caches, and temporary build sandboxes without touching user content.
* `[0] Back to Main Menu`

#### 3. Security & Cryptography (`KYKLOI > SECURITY & CRYPTOGRAPHY`)

* `[1] Set / Update Secure Passphrase`: Prompts for passphrase held strictly in volatile memory (never persisted to disk) for `/secure/` client-side encryption.
* `[2] Clear Passphrase`: Purges the active encryption key from session memory and environment.
* `[3] Cryptography Acceleration Status`: Displays active AES-GCM engine, C-ABI bindings, hardware instruction set acceleration status (AES-NI / NEON), and KAT validation.
* `[0] Back to Main Menu`

#### 4. Toolchain & Diagnostics (`KYKLOI > TOOLCHAIN & DIAGNOSTICS`)

* `[1] Verify Toolchain Integrity`: Audits staged offline archives in `src/kykloi/tools/archives/` against `tools-manifest.json` cryptographic hashes.
* `[2] Download Multi-Platform Toolchain`: Downloads offline Python and Pandoc archives for all target platforms (~330 MB) to stage Kykloi as an offline USB appliance.
* `[3] Run Field Test Suite`: Executes operational lifecycle verification, crypto roundtrips, and server protocol diagnostics, recording reports in `logs/`.
* `[4] Run Modular Unit & Integration Tests`: Executes in-memory unit and integration test suites.
* `[0] Back to Main Menu`

#### 5. Static Website Generation (`KYKLOI > STATIC WEBSITE GENERATION`)

* `[1] Set Identity (Banner & Titles)`: Interactive wizard to update `vault_title`, `brand_text`, and browser `title_prefix` in `src/kykloi/config.json`.
* `[2] Build Site (Incremental)`: Runs vault audit, prompts for unresolved normalizations or broken links, prompts for `/secure/` passphrase if encrypted content exists, and compiles modified files.
* `[3] Purge & Rebuild Site (Complete)`: Purges `dist/` and build manifests, rebuilding all assets and documents from scratch.
* `[4] Dry Run Build Site`: Simulates site compilation without writing files or mutating the database.
* `[5] Open in Default Browser`: Verifies distribution readiness (offers compilation if unbuilt) and opens the bound preview URL in default browser.
* `[0] Back to Main Menu`

---

## 6. Command-Line Invocation Reference

Kykloi exposes a unified CLI architecture accessible directly via the `kykloi` executable command, `python3 -m kykloi`, `python3 -m kykloi.cli`, or through root shell wrappers (`./launch.sh`, `launch.bat`).

### 6.1 Root Launchers (`launch.sh` / `launch.bat`)

Shell wrappers performing host probing, fallback hydration, and process delegation:

```sh
# POSIX (Linux / macOS)
./launch.sh [LAUNCHER_FLAGS] [PASSTHROUGH_ARGS...]

# Windows
launch.bat [LAUNCHER_FLAGS] [PASSTHROUGH_ARGS...]
```

* **Launcher Flags**:
  * `--force-fallback`: Bypasses host system Python probing; forces hydration and execution of bundled portable standalone Python runtime.
* **Passthrough**: Any additional arguments, subcommands, or flags are forwarded directly to `kykloi`.

---

### 6.2 Top-Level Flags & Interactive Mode

When invoked without a subcommand:

```sh
kykloi [OPTIONS]
```

* **Interactive TTY Mode**: If connected to an interactive terminal, launches the background static preview server and enters the interactive TUI menu loop. Supports `--host`, `--port`, `--password`, `--src`, `--dst`, `--db-path`, `--log-file`, `--verbose`, and `--pipeline`.
* **Non-Interactive Mode**: If run non-interactively (e.g., scripted or redirected stdin without a subcommand), prints usage help and exits with status `0`.
* **Top-Level Discovery & Action Flags**:
  * `--list-pipelines`: Lists all discovered and registered publishing pipelines (e.g., `html`) and exits.
  * `--fetch-host`: Downloads offline toolchain archives (Python + Pandoc) for the host architecture and exits.
  * `--fetch-all`: Downloads the complete multi-platform offline toolchain archives (~330 MB) and exits.
  * `--fetch-force`: Forces re-download of toolchain archives even if checksums match.
  * `--pipeline STR`: Target publishing pipeline slug or `all` (default: `html`).

---

### 6.3 Canonical Subcommands

Kykloi follows the standard subcommand pattern: `kykloi <command> [OPTIONS]`.

#### 1. `kykloi build`

Compiles static site distributions through publishing pipelines.

```sh
kykloi build [OPTIONS]
```

* `--pipeline STR`: Target publishing pipeline slug or `all` (default: `html`).
* `--clean`: Purges output directory and build manifests before recompiling from scratch.
* `--dry-run`: Simulates compilation without writing files or updating the ledger.
* `--password STR`: Passphrase for AES-256-GCM encrypted notes in `/secure/` (defaults to `$KYKLOI_ENCRYPT_KEY`).
* `--src PATH`: Overrides source content directory path (default: `content/`).
* `--dst PATH`: Overrides distribution output directory path (default: `dist/`).
* `--db-path PATH`: Overrides SQLite ledger path (default: `src/kykloi/normalize/vault-index.db`).
* `--config-path PATH`: Overrides JSON site identity configuration path (default: `src/kykloi/config.json`).
* `--workers INT`: Worker thread pool size for parallel compilation (default: system CPU count).
* `--verbose`: Enables granular debug telemetry.
* `--log-file PATH`: Destination path for persistent diagnostic logs.

#### 2. `kykloi serve`

Runs the local HTTP preview server daemon with RFC 7233 byte-range support in the foreground.

```sh
kykloi serve [OPTIONS]
```

* `--host STR`: Bind interface address (default: `127.0.0.1`).
* `--port INT`: Starting base TCP port (default: `8000`). Automatically increments if occupied (up to 15 attempts, through `8014`).
* `--dist PATH` / `--dst PATH`: Distribution output directory to serve (default: `dist/`).
* `--verbose`: Enables granular debug telemetry.
* `--log-file PATH`: Destination path for persistent diagnostic logs.

#### 3. `kykloi audit`

Performs non-destructive health analysis of filenames, directory structure, dead relative links, unanchored citations, and security boundaries.

```sh
kykloi audit [OPTIONS]
```

* `--src PATH`: Source content vault directory (default: `content/`).
* `--db-path PATH`: Target SQLite ledger path (default: `src/kykloi/normalize/vault-index.db`).
* Returns exit code `0` on clean vault, `1` when un-normalized filenames, broken links, or boundary issues are detected.

#### 4. `kykloi normalize`

Calculates and applies deterministic filename stem normalizations (`YYYYMMDDHHMMSS-slug`) and updates link graphs in-place.

```sh
kykloi normalize [OPTIONS]
```

* `--auto`: Automatically applies calculated disk renames without interactive confirmation prompts.
* `--src PATH`: Source content vault directory (default: `content/`).
* `--db-path PATH`: Target SQLite ledger path (default: `src/kykloi/normalize/vault-index.db`).

#### 5. `kykloi test`

Executes test suites across unit, integration, and field operational diagnostics.

```sh
kykloi test [TARGET] [OPTIONS]
```

* `TARGET`: Optional test scope positional argument: `unit` (default), `integration`, `all`, or `field`.
* `--unit`: Runs modular in-memory unit tests.
* `--integration`: Runs subsystem integration tests.
* `--field`: Runs end-to-end operational field test diagnostics suite in an isolated sandbox.
* `--all`: Runs all modular test suites (unit + integration).
* `--clean`: Automatically cleans ephemeral test sandboxes when running field tests.
* `-k PATTERN` / `--pattern PATTERN`: Test file pattern to match for modular tests (default: `test*.py`).
* `-q` / `--quiet`: Minimal test output.
* `-v` / `--verbose`: Verbose test output.

#### 6. `kykloi backup`

Creates a deterministic, hardened ZIP archive of `content/` with a companion SHA-256 checksum sidecar.

```sh
kykloi backup [OPTIONS]
```

* `--dest PATH`: Target destination directory for backup archive (default: `backups/`).
* `--name STR`: Explicit filename for archive (default: `kykloi-backup-content-YYYYMMDDTHHMMSSZ.zip`).
* `--prune-old`: Purges older backup archives and sidecars in target destination after creating new backup.
* `--src PATH`: Overrides source content directory (default: `content/`).

#### 7. `kykloi purge`

Cleans extracted portable runtime caches and ephemeral sandbox artifacts from system cache/temp directories.

```sh
kykloi purge
```

#### 8. `kykloi info`

Displays active cryptographic acceleration engine (OpenSSL, CommonCrypto, CNG, or Pure-Python), execution mode, and active interpreter diagnostics.

```sh
kykloi info
```

#### 9. `kykloi config`

Inspects or updates vault identity metadata in `config.json`.

```sh
kykloi config [OPTIONS]
```

* Calling with no arguments displays the active identity configuration (`Title`, `Brand`, `Title Prefix`).
* `--title STR`: Updates `vault_title` in configuration.
* `--brand STR`: Updates `brand_text` (monogram/header label) in configuration.
* `--prefix STR`: Updates `title_prefix` for browser document tabs in configuration.
* `--config-path PATH`: Overrides JSON configuration path (default: `src/kykloi/config.json`).

#### 10. `kykloi new`

Interactive wizard to scaffold a new archival note with slugified stem, valid EDTF date, and standard frontmatter.

```sh
kykloi new [OPTIONS]
```

* `--src PATH`: Source content vault directory (default: `content/`).

---

### 6.4 Offline Toolchain Utilities

Toolchain management tools are accessible via top-level CLI flags or direct module execution:

```sh
# Fetch toolchain archives for current host OS/architecture:
kykloi --fetch-host
# or:
python3 -m kykloi.tools.fetch_tools --host-only

# Fetch full multi-platform offline toolchain archives (~330 MB):
kykloi --fetch-all
# or:
python3 -m kykloi.tools.fetch_tools

# Force re-download even if checksums match:
kykloi --fetch-all --fetch-force
# or:
python3 -m kykloi.tools.fetch_tools --force

# Verify checksums of physical archives against manifest:
python3 -m kykloi.tools.verify_manifest [--manifest PATH] [--archives PATH] [--update]
```

---

## 7. Environment Variables Reference

| Variable | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `KYKLOI_WORKSPACE` | Path | Explicit workspace root directory override (evaluated before searching for `pyproject.toml` or `content/`). | Auto-detected |
| `KYKLOI_ENCRYPT_KEY` | String | Passphrase for encrypting and decrypting `/secure/` vault notes. | `None` |
| `KYKLOI_FORCE_FALLBACK` | `1` / `0` | If `1`, bypasses host Python/Pandoc probing and forces portable runtime extraction. | `0` |
| `KYKLOI_RUNTIME_DIR` | Path | Explicit directory for extracting portable toolchain runtimes (bypasses `noexec` mounts). | OS cache / temp |
| `KYKLOI_LIBC` | `gnu` / `musl` | Overrides Linux libc auto-detection for portable toolchain selection in `launch.sh`. | Auto-detected |
| `KYKLOI_CRYPTO_ENGINE` | `pure` | If set to `pure`, forces pure-Python AES-GCM engine, bypassing hardware C-ABI libraries. | Auto-selected |
| `KYKLOI_LOG_MAX_BYTES` | Integer | Maximum byte threshold before rotating log files. | `5242880` (5 MB) |
| `REQ_MAJ` | Integer | Minimum required Python major version evaluated by launcher scripts. | `3` |
| `REQ_MIN` | Integer | Minimum required Python minor version evaluated by launcher scripts. | `10` |

*Note: Directory overrides for content vault, distribution output, database ledger, and configuration are passed via CLI flags (`--src`, `--dst`, `--db-path`, `--config-path`).*

---

## 8. Cryptography & Security Model

* **Cipher Suite**: AES-256-GCM (Authenticated Encryption with Associated Data).
* **Key Derivation (KDF)**: PBKDF2-HMAC-SHA256:
  * 100,000 iterations.
  * 16-byte random salt generated per-file via `os.urandom()`.
  * 256-bit derived key.
* **Payload Structure (`.enc`)**:
  * Bytes 0–15: Salt (16 bytes)
  * Bytes 16–27: Initialization Vector / Nonce (12 bytes)
  * Bytes 28 to `N-16`: Ciphertext
  * Last 16 bytes: GCM Authentication Tag (16 bytes)
* **Client-Side Decryption**: Handled via browser `window.crypto.subtle` (`decrypt.js`). Passphrases are never written to disk or included in static distribution artifacts.
* **Metadata vs. Content Boundary**:
  * Unencrypted: Note title, slug, EDTF date, keyword tags (indexed in `search.db` to allow full discoverability).
  * Encrypted: Document body HTML, embedded code blocks, and sensitive binary media located inside `/secure/`.
* **Hardware Acceleration Priority**:
  1. macOS: `CommonCrypto` via `ctypes` (`kCCAlgorithmAES`, `kCCModeGCM`).
  2. Windows: Windows Cryptography API: Next Generation (`bcrypt.dll` CNG) via `ctypes`.
  3. POSIX: OpenSSL C-ABI via `ctypes` (`libcrypto.so.3` / `libcrypto.so.1.1`).
  4. Fallback: Pure-Python AES-GCM baseline (~1 MB/s throughput; emits warning).
* **Threat Model Limitations**: Protects confidentiality of static distribution artifacts at rest. Does not protect against side-channel/cache-timing attacks or nation-state adversaries.

---

## 9. Embedded HTTP Server Specifications

* **Daemon Implementation**: Threaded HTTP server based on `http.server.BaseHTTPRequestHandler` and `socketserver.ThreadingMixIn`.
* **Default Socket Binding**: `127.0.0.1:8000` (iterates up to 15 ports on collision, through `8014`).
* **RFC 7233 Byte-Range Compliance**: Supports `Range: bytes=start-end` requests for streaming media and partial chunk fetching of `search.db` and WebAssembly binaries.
* **MIME Mapping**:
  * `.wasm` -> `application/wasm`
  * `.woff2` -> `font/woff2`
  * `.webmanifest` -> `application/manifest+json`
  * `.enc` -> `application/octet-stream`
  * `.svg` -> `image/svg+xml`
  * `.css` -> `text/css`
  * `.js` -> `application/javascript`
* **Compilation Lock Concurrency**: Emits HTTP `503 Service Unavailable` with `Retry-After: 1` if a client requests assets while a compilation process is active.

---

## 10. Automated Field Testing & Diagnostics

Kykloi includes an end-to-end field testing suite exercising all components in an isolated temporary sandbox:

```sh
# Run field test suite:
kykloi test field
# or:
kykloi test --field

# Run field test suite and clean ephemeral artifacts:
kykloi test field --clean
# or:
kykloi test --field --clean

# Run modular unit tests:
kykloi test unit
# or:
kykloi test --unit

# Run subsystem integration tests:
kykloi test integration
# or:
kykloi test --integration

# Run all modular test suites (unit + integration):
kykloi test all
# or:
kykloi test --all
```

### Test Pipeline Execution Steps

1. **Isolated Sandbox Initialization**: Establishes sandboxed directory partitions.
2. **Empty Vault Handling**: Confirms graceful normalization and indexing on empty trees.
3. **Fixture Hydration**: Populates sandbox from `test-content/`.
4. **Vault Normalization**: Validates filename sanitization and SQLite ledger population.
5. **Citation Health Audit**: Validates library resolution and detects unanchored citation keys.
6. **Full Site Compilation**: Tests Pandoc compilation, asset bundling, scoped citation generation, and SQLite FTS5 database creation.
7. **Stat-Cache Verification**: Confirms incremental compilation skips unmodified files.
8. **Graph Healing & Mutation**: Modifies file stems and verifies link repair graph updates.
9. **Static HTTP & Byte-Range Testing**: Tests daemon header dispatch and RFC 7233 range requests.
10. **Archival Backup Verification**: Validates deterministic ZIP creation and SHA-256 sidecar checksums.
