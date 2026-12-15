# Kykloi (Previous Python Implementation) README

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
│   └── secure/                 # Optional encrypted subtree (compiled to client-side encrypted blobs)
├── dist/                       # Compiled static site distribution (web root)
├── backups/                    # Default destination for deterministic vault zip archives
├── logs/                       # Application telemetry, broken link reports, and test logs
├── test-content/               # Test fixtures and reference integration content
│   └── secure/                 # Encrypted subtree test fixtures
├── tests/                      # Modular unit and integration test suites
│   ├── conftest.py             # Shared pytest fixtures and test configuration
│   ├── integration/            # Subsystem lifecycle integration tests
│   └── unit/                   # Modular unit tests (by subsystem)
├── launch.sh                   # POSIX launcher wrapper (Linux & macOS)
├── launch.bat                  # Windows batch launcher wrapper
├── pyproject.toml              # Standard Python packaging metadata
├── uv.lock                     # Deterministic dependency lockfile
└── src/kykloi/                 # Core engine package
    ├── __init__.py             # Package root and top-level public API exports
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
    │   ├── citations.py        # BibTeX key extraction and citation scanners
    │   ├── config.py           # Vault configuration loader
    │   ├── frontmatter.py      # Frontmatter parser and metadata extraction
    │   ├── logger.py           # Centralized FIFO-pruned telemetry and console logging
    │   ├── markdown.py         # Code-block and delimiter masking primitives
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
    │   ├── citations.py        # Vault-level citation reconciliation and auditing
    │   └── vault-index.db      # SQLite ledger index file
    ├── pipelines/              # Extensible publishing pipeline subsystem
    │   ├── base.py             # BasePipeline abstract interface & PipelineResult
    │   └── html_ssg/           # High-performance HTML static site generator
    │       ├── compiler.py     # Pandoc worker compilation runner
    │       ├── pipeline.py     # HtmlSSGPipeline implementation
    │       ├── search.py       # Offline SQLite FTS5 search index builder
    │       ├── html-config.yaml # Pandoc metadata configuration
    │       ├── translate-links.lua # AST link translation filter (maps .md -> .html)
    │       ├── templates/      # Pandoc HTML templates (pandoc-template.html)
    │       ├── root/           # Static site root assets (landing page index.html, manifest, favicons)
    │       └── assets/         # CSS (Pico), JS (SQLite WASM), fonts, KaTeX
    ├── storage/                # Canonical storage abstractions
    │   ├── db.py               # VaultDB SQLite ledger interface & build cache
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
* **Deterministic File Stem Slugs**: `[YYYYMMDDHHMMSS-]kebab-case-title.ext`
  * Leading 14-digit timestamp prefix (`YYYYMMDDHHMMSS-`) is the canonical UID format generated by `kykloi new` and standard for archival notes; 8-, 12-, and 14-digit prefixes are recognized during title extraction.
  * Valid stems match `^[a-z0-9][a-z0-9\-_]*$` (lowercase alphanumeric, hyphens, and underscores). Reserved stems (such as `index`) are disallowed.
  * Preserved lowercase extension (`.md`, `.png`, `.jpg`, `.pdf`, etc.).
* **Standard Frontmatter**: Canonical YAML block at file origin:

  ```yaml
  ---
  title: "Document Title"
  date_edtf: "YYYY-MM-DD"
  keywords: ["tag1", "tag2"]
  ---
  ```

  * `title`: Document title (inferred automatically from the filename stem if omitted).
  * `date_edtf`: EDTF / ISO-8601 date string (accepts `date` as a fallback key).
  * `keywords`: Tag list (`["tag1", "tag2"]`) or space-delimited string (indexed in `search.db`).
  * Document overrides: Notes can declare `bibliography: custom.bib`, `csl: style.csl`, or embedded `references: [...]`.
* **Relative Link Architecture**:
  * **Explicitly Disallowed**: Proprietary wikilinks (`[[target]]`) are deliberately unsupported to ensure total repository legibility without an active indexer or proprietary application.
  * **Standard Markdown Links**: `[Label](path/to/20261116170353-target-note.md)`
  * **Media Embeds**: `![Alt Text](media/diagram.png)`
  * **Pandoc Citations**: `[@citation_key]` or `@citation_key`
  * **Destination Paths**: Supports angle brackets for spaced paths (`<path with spaces/note.md>`) and preserves URL fragment/query suffixes (`#heading`, `?query`) during healing.
  * **Link & Media Translation**: The compiler translates relative `.md` and `.markdown` paths to `.html` in distribution artifacts. In secure builds, media references inside `/secure/` contexts are translated to `.enc` payloads with `data-encrypted-media="true"`.
* **Citations & Bibliography**:
  * **Syntax**: Standard Pandoc citations (`[@citekey]` or `@citekey`).
  * **Vault Library**: Auto-discovers any `references.bib`, `library.bib`, or `bibliography.bib` placed anywhere inside `content/`.
  * **Document Overrides**: Notes can define local frontmatter overrides (`bibliography: custom.bib`, `csl: style.csl`, or embedded `references: [...]`).
  * **Selective Scoping**: Pandoc `--citeproc` is engaged only when citations or bibliographies are present, scoping generated references to each document.
  * **Diagnostic Audit**: `kykloi audit` validates all in-text citation keys against discovered libraries and frontmatter references, flagging unanchored citations.
* **Security Boundaries**:
  * Root boundary: Relative paths escaping `content/` (`../`) trigger critical `ContentBoundaryError` violations.
  * Context boundary: Public documents embedding `/secure/` media (or vice-versa) trigger isolation boundary violations and are quarantined from automated link healing.
* **Junk Path & Symlink Filtering**: Automatic exclusion of OS/editor artifacts and external links:
  * Hidden dotfiles and dot-directories (`.*`) are filtered across the entire content tree.
  * PKM, IDE, and VCS directories (`.obsidian/`, `.logseq/`, `logseq/`, `.zettlr/`, `.trash/`, `.git/`, `.vscode/`, `.idea/`).
  * OS metadata and editor artifacts (`.DS_Store`, `Thumbs.db`, `desktop.ini`, `.ztr-directory`).
  * Symlink suppression: Both file and directory symlinks are strictly bypassed to prevent directory escapes and circular traversal loops.

---

## 4. Prerequisites & Runtime Hydration Model

### 4.1 System Requirements

1. **Python**: Version `>= 3.10` (tested through `3.14`). Pure standard-library implementation with zero external package dependencies (`dependencies = []`).
2. **Pandoc**: Version `>= 3.11` (tested through `3.14`, compiled against pandoc AST v1.23+).

### 4.2 Runtime Resolution Hierarchy

Kykloi employs a dual-stage, zero-install hydration model for both **Python** (bootstrapped by `launch.sh` / `launch.bat`) and **Pandoc** (orchestrated by `kykloi.tools.pandoc`):

1. **Host Probing**:
   * **Python**: Probes system `$PATH`, versioned binaries (`python3.10`–`python3.14`), Homebrew (`/opt/homebrew`), MacPorts (`/opt/local`), POSIX trees (`/usr/local`), Windows `py -3`, and `%LOCALAPPDATA%`.
   * **Pandoc**: Probes system `$PATH`, Homebrew, MacPorts, `/usr/local/bin`, and Windows `Program Files\Pandoc`. Binary version is checked against `MIN_PANDOC_VERSION` (`>= 3.11`).
   * If a compliant host executable is discovered, it is used directly.
2. **Portable Fallback**:
   * If no compliant runtime exists on the host (or if `--force-fallback` / `KYKLOI_FORCE_FALLBACK=1` is passed), Kykloi falls back to pre-packaged standalone archives in `src/kykloi/tools/archives/`.
   * **Automatic Mirror Retrieval**: If the target archive is not pre-staged locally, the launcher/fetcher downloads it directly from the cryptographically pinned release mirror defined in `src/kykloi/tools/tools-manifest.json` (using `curl`, `wget`, or PowerShell).
3. **Execution Partition Resolution (`noexec` Bypass)**:
   * Probes destination directories using an ephemeral executable probe script to bypass `noexec` mounts:
     * `$KYKLOI_RUNTIME_DIR` (explicit user override)
     * `${XDG_CACHE_HOME:-~/.cache}/kykloi` (POSIX) or `%TEMP%\kykloi_runtime_*` / `%LOCALAPPDATA%` (Windows)
     * `/var/tmp/kykloi`
     * `/tmp/kykloi`
   * If all candidate partitions reject execution, Kykloi halts with diagnostic guidance to mount an authorized executable partition or install host packages.
4. **Integrity Verification & Extraction**:
   * The archive's SHA-256 digest is strictly verified against `tools-manifest.json` prior to decompression.
   * Extracted into the resolved partition with an atomic `.verified_sha256` stamp to bypass redundant extractions on subsequent invocations.
   * On Linux, the launcher auto-detects GNU vs. musl libc (`KYKLOI_LIBC`). On macOS, Gatekeeper quarantine flags (`com.apple.quarantine`) are stripped automatically.

---

## 5. Interactive Control Plane (CLI / TUI)

Invoking `./launch.sh`, `launch.bat`, `kykloi`, or `python3 -m kykloi` in an interactive terminal (TTY) without a subcommand starts the background preview HTTP server and displays the interactive control plane:

```text
============================= KYKLOI - MAIN ==============================
  Status:     Vault: Ready (http://127.0.0.1:8000/)
  Passphrase: [Set]
  Ledger:     [Indexed (X notes, Y assets)]
  Crypto:     [OpenSSL (C-ABI libcrypto.so.3)]
==========================================================================
  [1] Vault & Content Management
  [2] Vault Backups & Storage
  [3] Security & Cryptography
  [4] Toolchain & Diagnostics
  [5] Static Website Generation
  [0] Exit
==========================================================================
```

### Menu Structure & Recipe Breakdown

#### 1. Vault & Content Management (`KYKLOI > VAULT & CONTENT MANAGEMENT`)

* `[1] New Markdown Document`: Interactive wizard generating a new note with slugified stem, optional `YYYYMMDDHHMMSS-` timestamp prefix, valid EDTF date, and standard YAML frontmatter.
* `[2] Audit Vault Health (Read-Only)`: Non-destructive, read-only analysis of filenames, directory structure, dead relative links, unanchored citations, and security boundary violations; writes `logs/broken-links.log`.
* `[3] Normalize Filenames & Heal Internal Links`: Interactively calculates and applies on-disk physical renames (`slugify_stem`), heals markdown links in-place, synchronizes SQLite catalog, and prunes empty directories.
* `[4] Vault Status Summary`: Detailed scorecard of cataloged notes, media assets, citations, frontmatter records, and build artifacts from `vault-index.db`.
* `[0] Back to Main Menu`

#### 2. Vault Backups & Storage (`KYKLOI > VAULT BACKUPS & STORAGE`)

* `[1] Backup Vault to ZIP`: Compresses `content/` into a timestamped zip archive with a companion SHA-256 verification sidecar in `backups/`, prompting to prune older archives.
* `[2] Purge Caches & Temp Files`: Clears extracted portable runtime caches, temporary probe directories, and ephemeral execution caches (`paths.purge_ephemeral_runtimes()`) without touching user content.
* `[0] Back to Main Menu`

#### 3. Security & Cryptography (`KYKLOI > SECURITY & CRYPTOGRAPHY`)

* `[1] Set / Update Secure Passphrase`: Prompts for passphrase held strictly in volatile session memory (and `$KYKLOI_ENCRYPT_KEY`, never persisted to disk) for `/secure/` client-side encryption.
* `[2] Clear Passphrase`: Purges the active encryption key from session memory and environment.
* `[3] Cryptography Acceleration Status`: Displays active AES-GCM engine, execution mode (hardware accelerated vs. baseline fallback), C-ABI bindings, active interpreter, and hardware acceleration status (AES-NI / NEON).
* `[0] Back to Main Menu`

#### 4. Toolchain & Diagnostics (`KYKLOI > TOOLCHAIN & DIAGNOSTICS`)

* `[1] Verify Toolchain Integrity`: Audits staged offline archives in `src/kykloi/tools/archives/` against `tools-manifest.json` cryptographic hashes.
* `[2] Download Multi-Platform Toolchain`: Downloads offline Python and Pandoc archives for all target platforms (~330 MB) to stage Kykloi as an offline USB appliance.
* `[3] Run Field Test Suite`: Executes operational lifecycle verification, crypto roundtrips, and server protocol diagnostics, recording reports in `logs/`.
* `[4] Run Modular Unit & Integration Tests`: Executes in-memory unit and integration test suites.
* `[0] Back to Main Menu`

#### 5. Static Website Generation (`KYKLOI > STATIC WEBSITE GENERATION`)

* `[1] Set Identity (Banner & Titles)`: Interactive wizard to update `vault_title`, `brand_text`, and browser `title_prefix` in `src/kykloi/config.json`.
* `[2] Build Site (Incremental)`: Auto-applies normalization and link healing, runs vault audit, prompts if broken links remain, prompts for `/secure/` passphrase if encrypted content exists, and compiles modified files while managing server backpressure (503 while compiling).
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

* **Interactive TTY Mode**: When connected to an interactive terminal, launches a background static preview server (automatically hunting for an open port across 15 candidate ports starting at `--port`), recovers any uncommitted mutation journals, and enters the interactive TUI menu loop.
* **Non-Interactive Mode**: When executed non-interactively (e.g., scripted or redirected stdin without a subcommand), prints usage help and exits with status `0`.
* **Top-Level Discovery & Action Flags**:
  * `--list-pipelines`: Lists all discovered and registered publishing pipelines (e.g., `html`) and exits.
  * `--fetch-host`: Downloads offline toolchain archives (Python + Pandoc) for the host architecture and exits.
  * `--fetch-all`: Downloads the complete multi-platform offline toolchain archives (~330 MB) and exits.
  * `--fetch-force`: Forces re-download of toolchain archives even if checksums match (can be combined with `--fetch-host` or `--fetch-all`).
  * `--pipeline STR`: Target publishing pipeline slug or `all` (default: `html`).
* **Server & Vault Configuration Flags**:
  * `--host STR`: Bind interface address for HTTP preview server (default: `127.0.0.1`).
  * `--port INT`: Base HTTP port for preview server (default: `8000`). In interactive mode, auto-increments if occupied (up to 15 attempts, through `8014`).
  * `--password STR`: Passphrase for `/secure/` encrypted notes (defaults to `$KYKLOI_ENCRYPT_KEY`).
  * `--src PATH`: Overrides source content directory path (default: `content/`).
  * `--dst PATH`: Overrides distribution output directory path (default: `dist/`).
  * `--db-path PATH`: Overrides SQLite ledger path (default: `src/kykloi/normalize/vault-index.db`).
  * `--config-path PATH`: Overrides JSON site identity configuration path (default: `src/kykloi/config.json`).
  * `--log-file PATH`: Destination path for persistent diagnostic logs.
  * `--verbose`: Enables granular debug telemetry in console output.

---

### 6.3 Canonical Subcommands

Kykloi follows the standard subcommand pattern: `kykloi <command> [OPTIONS]`.

#### 1. `kykloi build`

Compiles static site distributions through publishing pipelines. Pre-stages host Pandoc runtime if needed and verifies cryptographic prerequisites before compiling.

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
* `--workers INT`: Worker process pool size for parallel compilation (default: system CPU count).
* `--verbose`: Enables granular debug telemetry.
* `--log-file PATH`: Destination path for persistent diagnostic logs.

#### 2. `kykloi serve`

Runs the local HTTP preview server daemon with RFC 7233 byte-range support in the foreground until interrupted (Ctrl+C).

```sh
kykloi serve [OPTIONS]
```

* `--host STR`: Bind interface address (default: `127.0.0.1`).
* `--port INT`: TCP port to bind (default: `8000`). Binds directly to this port in the foreground.
* `--dist PATH` / `--dst PATH`: Distribution output directory to serve (default: `dist/`).
* `--verbose`: Enables granular debug telemetry.
* `--log-file PATH`: Destination path for persistent diagnostic logs.

#### 3. `kykloi audit`

Performs non-destructive health analysis of filenames, directory structure, dead relative links, unanchored citations, and security boundaries. Writes full diagnostics to `logs/broken-links.log`.

```sh
kykloi audit [OPTIONS]
```

* `--src PATH`: Source content vault directory (default: `content/`).
* `--db-path PATH`: Target SQLite ledger path (default: `src/kykloi/normalize/vault-index.db`).
* **Exit Codes**:
  * `0`: Clean vault (no issues or anomalies detected).
  * `1`: Critical issues detected (security boundary violations, stem collisions, or un-normalized filenames requiring normalization).
  * `2`: Non-critical references requiring author attention detected (broken references/dead links or unanchored citations).

#### 4. `kykloi normalize`

Calculates and applies deterministic filename stem normalizations (`YYYYMMDDHHMMSS-slug`), performs in-place link healing across referencing notes, and synchronizes the SQLite ledger.

```sh
kykloi normalize [OPTIONS]
```

* `--auto`: Automatically applies calculated disk renames without interactive confirmation prompts. Required in non-interactive/scripted execution environments.
* `--src PATH`: Source content vault directory (default: `content/`).
* `--db-path PATH`: Target SQLite ledger path (default: `src/kykloi/normalize/vault-index.db`).

#### 5. `kykloi test`

Executes test suites across unit, integration, and field operational diagnostics.

```sh
kykloi test [TARGET] [OPTIONS]
```

* `TARGET`: Optional test scope positional argument: `unit` (default), `integration`, `all`, or `field`.
* `--unit`: Runs modular in-memory unit tests under `tests/unit/`.
* `--integration`: Runs subsystem integration tests under `tests/integration/`.
* `--field`: Runs end-to-end operational field test diagnostics suite in an isolated sandbox, writing reports to `logs/test_YYYYMMDD_HHMMSS_<host>_<platform>.log`.
* `--all`: Runs all modular test suites (unit + integration under `tests/`).
* `--clean`: Automatically cleans ephemeral test sandboxes and runtime caches when running field tests.
* `-k PATTERN` / `--pattern PATTERN`: Test file pattern to match for modular tests (default: `test*.py`).
* `-q` / `--quiet`: Minimal test output (verbosity level 1).
* `-v` / `--verbose`: Verbose test output.

#### 6. `kykloi backup`

Creates a deterministic, hardened ZIP archive of `content/` with a companion SHA-256 checksum sidecar.

```sh
kykloi backup [OPTIONS]
```

* `--dest PATH`: Target destination directory for automated backup archive. When omitted, launches the interactive backup wizard prompting for destination path (defaulting to `backups/`) and prune preference.
* `--name STR`: Optional explicit filename for archive (default: `kykloi-backup-content-YYYYMMDDTHHMMSSZ.zip`).
* `--prune-old`: Purges older backup archives and sidecars in target destination after creating new backup.
* `--src PATH`: Overrides source content directory (default: `content/`).

#### 7. `kykloi purge`

Cleans extracted portable runtime caches and ephemeral sandbox artifacts from system cache/temp directories (`$TEMP/kykloi*` on Windows; `$XDG_CACHE_HOME/kykloi`, `/var/tmp/kykloi`, `/tmp/kykloi` on POSIX).

```sh
kykloi purge
```

#### 8. `kykloi info`

Displays active cryptographic acceleration engine (OpenSSL, CommonCrypto, Windows CNG, or Pure-Python baseline fallback), hardware acceleration execution mode, and active interpreter diagnostics.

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

Interactive wizard to scaffold a new archival note with slugified stem, valid EDTF date (`date_edtf`), duplicate stem collision verification, and standard frontmatter.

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
kykloi --fetch-host --fetch-force
# or:
python3 -m kykloi.tools.fetch_tools --force
# or:
python3 -m kykloi.tools.fetch_tools --host-only --force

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
| `KYKLOI_LOG_MAX_BYTES` | Integer | Maximum byte threshold before half-pruning log file (retains newest 50% in-place). | `5242880` (5 MB) |
| `KYKLOI_SECURE_BUILD` | `1` / `0` | Internal compiler IPC flag set during `/secure/` note compilation for Pandoc Lua filter link sanitization. | `0` |
| `REQ_MAJ` | Integer | Minimum required Python major version evaluated by launcher scripts. | `3` |
| `REQ_MIN` | Integer | Minimum required Python minor version evaluated by launcher scripts. | `10` |

*Note: Directory overrides for content vault, distribution output, database ledger, and configuration are passed via CLI flags (`--src`, `--dst`, `--db-path`, `--config-path`).*

---

## 8. Cryptography & Security Model

* **Cipher Suite**: AES-256-GCM (Authenticated Encryption with Associated Data).
* **Key Derivation (KDF)**: PBKDF2-HMAC-SHA256:
  * 100,000 iterations.
  * 16-byte random salt generated per-file via `os.urandom(16)`.
  * 256-bit (32-byte) derived key.
* **Payload Structures**:
  * **Text & HTML Notes**: `salt(16) + iv(12) + ciphertext(N) + tag(16)` encoded to Base64 and embedded within an inline `<script id="kykloi-encrypted-payload" type="application/json">` block.
  * **Binary Media Files (`.enc`)**: Raw binary envelope layout `salt(16) + iv(12) + ciphertext(N) + tag(16)` written directly to disk.
* **Client-Side Decryption (`decrypt.js`)**:
  * Handled entirely client-side via the browser WebCrypto API (`window.crypto.subtle`). Passphrases are never written to disk, cached in `localStorage`, or transmitted to any server.
  * Encrypted binary media (`<img>` elements with `.enc` extensions or `data-encrypted-media="true"`) are fetched asynchronously, decrypted into memory blobs, and hydrated via `URL.createObjectURL()`.
  * Formula rendering: Automatically re-triggers KaTeX typesetting (`renderDecryptedMath`) across decrypted document nodes.
* **Metadata vs. Content Boundary**:
  * Unencrypted: Note title, slug, EDTF date, and keyword tags (indexed in client-side SQLite `search.db` to maintain full instant searchability).
  * Encrypted: Document body HTML, embedded code blocks, and sensitive binary media assets located within `/secure/`.
* **Hardware Acceleration Cascade (3 Tiers)**:
  * **Tier 1 (Native OS C-ABI via `ctypes`)**:
    1. macOS: Apple `CommonCrypto` (`libSystem.dylib` / NEON / AES-NI); falls back to Safe OpenSSL EVP (Homebrew / MacPorts / `sys.prefix`).
    2. Windows: Windows Cryptography API: Next Generation (`bcrypt.dll` CNG / AES-NI).
    3. POSIX (Linux): System OpenSSL EVP (`libcrypto.so.3` / `libcrypto.so.1.1` / AES-NI / NEON).
  * **Tier 2 (Compiled Site Packages)**:
    4. Python `cryptography` (OpenSSL C-extension).
    5. Python `pycryptodome` (Hardware-accelerated C-extensions).
  * **Tier 3 (Zero-Dependency Fallback Baseline)**:
    6. Pure-Python AES-GCM engine (~1 MB/s throughput; emits warning).
  * *Verification*: Every engine is dynamically verified at startup against official NIST Known Answer Tests (KAT) vectors before being activated.
* **Threat Model Limitations**: Protects confidentiality of static distribution artifacts at rest. Does not protect against side-channel/cache-timing attacks, compromised client endpoints, or nation-state adversaries.

---

## 9. Embedded HTTP Server Specifications

* **Daemon Implementation**: Multi-threaded HTTP daemon (`socketserver.ThreadingMixIn`, `http.server.BaseHTTPRequestHandler`) with address reuse enabled (`allow_reuse_address = True`). Protocol version: `HTTP/1.1`; server identity: `KykloiServer/0.7.0`.
* **Socket Binding**:
  * `kykloi serve`: Binds directly in the foreground to `--host` and `--port` (default: `127.0.0.1:8000`).
  * Interactive TTY Mode (`start_background_server`): Starting at `--port`, sequentially probes up to 15 candidate ports (`8000` through `8014`) if occupied.
* **RFC 7233 Byte-Range Compliance**: Supports `Range: bytes=start-end`, `bytes=start-`, and `bytes=-suffix` headers. Dispatches `206 Partial Content` with `Content-Range: bytes start-end/total`, `Accept-Ranges: bytes`, and `Cache-Control: no-cache` (or `416 Range Not Satisfiable` when out of bounds) for streaming media and partial chunk fetching of `search.db` and WebAssembly binaries.
* **MIME Mapping**:
  * `.wasm` -> `application/wasm`
  * `.woff2` -> `font/woff2`
  * `.webmanifest` -> `application/manifest+json`
  * `.enc` -> `application/octet-stream`
  * `.svg` -> `image/svg+xml`
  * `.css` -> `text/css`
  * `.js` -> `application/javascript`
  * Defaults to system `mimetypes.guess_type` with fallback to `application/octet-stream`.
* **Compilation Lock Concurrency**: Emits HTTP `503 Service Unavailable` with `Retry-After: 1` if a client requests assets while a compilation process is active (`IS_COMPILING = True`), or if the vault distribution has not yet been built.

---

## 10. Automated Field Testing & Diagnostics

Kykloi includes an end-to-end field testing suite exercising all components in an isolated temporary sandbox, as well as standard unittest discovery:

```sh
# Run operational field test diagnostics suite:
kykloi test field
# or:
kykloi test --field
# or direct module execution:
python3 -m kykloi.test_runner

# Run field test suite and clean ephemeral runtime caches/sandboxes:
kykloi test field --clean
# or:
kykloi test --field --clean
# or:
python3 -m kykloi.test_runner --clean

# Run modular unit tests:
kykloi test unit
# or:
kykloi test --unit
# or:
python3 -m kykloi.test_runner --unit

# Run subsystem integration tests:
kykloi test integration
# or:
kykloi test --integration
# or:
python3 -m kykloi.test_runner --integration

# Run all modular test suites (unit + integration):
kykloi test all
# or:
kykloi test --all
# or:
python3 -m kykloi.test_runner --all

# Filter modular tests by filename pattern:
kykloi test unit -k "test_crypto*.py"
```

### Test Pipeline Execution Steps

The operational field test suite (`execute_field_test_suite()`) runs an automated 11-step lifecycle pipeline, logging detailed telemetry and a scorecard to `logs/test_YYYYMMDD_HHMMSS_<host>_<platform>.log`:

1. **Initialize Isolated Sandbox**: Establishes temporary sandbox directories (`content/`, `dist/`, `vault-index.db`).
2. **Empty Vault Normalization**: Validates graceful normalization and ledger synchronization on empty vault trees.
3. **Fixture Hydration**: Copies archival test fixtures from `test-content/` into the sandbox.
4. **Vault Normalization & Sanitization**: Validates ISO/EDTF filename stem sanitization and SQLite ledger recording.
5. **Citation Health & Library Audit**: Validates `.bib` resolution, detects unanchored citation keys, and verifies injection detection.
6. **Full Site Compilation & Cryptographic Packaging**: Tests Pandoc compilation, asset bundling, scoped citation generation, AES-256-GCM `/secure/` note encryption, and SQLite FTS5 database creation.
7. **Stat-Cache 100% Hit Verification**: Asserts zero rebuilt artifacts on an unchanged vault (stat-cache hit verification).
8. **Dynamic Mutation & Automatic Link Repair**: Mutates fixture file stems and verifies automatic in-place link healing across referencing notes.
9. **Crash Recovery & Interrupted Journal Roll-Forward**: Simulates an interrupted crash state with an uncommitted SQLite mutation journal and verifies automatic roll-forward recovery.
10. **Static HTTP Server & RFC 7233 Byte-Range Testing**: Spawns an isolated test daemon and verifies header dispatch, `503` backpressure, and RFC 7233 partial byte-range responses.
11. **Archival Backup Verification**: Validates deterministic ZIP creation, SHA-256 sidecar checksum computation, and automated backup pruning.
