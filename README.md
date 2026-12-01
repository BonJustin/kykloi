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
    ├── launch.py               # Interactive CLI launcher and legacy entry point
    ├── backup.py               # Archival backup generator (hardened ZIP + SHA-256 sidecar)
    ├── paths.py                # Centralized workspace path resolution
    ├── config.json             # Vault identity configuration (title, brand, tab prefix)
    ├── about.md                # Default vault about/colophon content
    ├── test_runner.py          # Field test harness and environment diagnostic suite
    ├── cli/                    # Unified command-line interface & server
    │   ├── main.py             # CLI parser, subcommand router, and pre-parse normalizer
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

* **Low-Mutation Archival Standard**: Kykloi never modifies the internal text of user Markdown files with the sole exception of internal link healing to prevent maintenance nightmares when re-organizing personal repositories.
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

1. **Python**: Version `>= 3.10` (tested through `3.15`).
2. **Pandoc**: Version `>= 3.0` (compiled against pandoc AST v1.23+).

### 4.2 Runtime Resolution Hierarchy

When launched via `launch.sh` or `launch.bat`:

1. **Host Probing**: Probes system `$PATH` and standard system trees (`/opt/homebrew`, `/usr/local`, `%LOCALAPPDATA%`, `py -3`). If a compatible Python is found, it is executed directly.
2. **Portable Fallback**: If no compatible host runtime exists, the launcher extracts a pre-packaged portable standalone Python archive from `src/kykloi/tools/archives/` into an executable runtime cache.
3. **Execution Partition Resolution**: Probes target directories in order to bypass `noexec` mounts:
   * `$KYKLOI_RUNTIME_DIR` (explicit user override)
   * `${XDG_CACHE_HOME:-~/.cache}/kykloi` (POSIX) or `%TEMP%\kykloi_runtime_*` (Windows)
   * `/var/tmp/kykloi`
   * `/tmp/kykloi`
   * *Aborts with diagnostic guidance if all available partitions reject execution.*
4. **Integrity Verification**: Portable archives are verified against `src/kykloi/tools/tools-manifest.json` via SHA-256 before extraction.

---

## 5. Interactive Control Plane (CLI / TUI)

Invoking `./launch.sh`, `launch.bat`, `kykloi`, or `python3 -m kykloi` without action flags starts an embedded background HTTP server and displays the interactive control plane:

```text
==================== KYKLOI CONTROL PLANE ====================
  Status:     Vault: Ready (http://127.0.0.1:8000/) | Not Compiled
  Passphrase: [Set] | [Not Set]
  Ledger:     [Indexed (X notes, Y assets)] | [Uninitialized] | [Degraded]
  Crypto:     [OpenSSL (C-ABI libcrypto.so.3)] | [Pure-Python (SLOW)]
==============================================================
  [1] Compile Site (Incremental)
  [2] Rebuild Site (Clean Purge)
  [3] Audit Vault Health (Dead Links & Filename Check)
  [4] Normalize Vault Filenames (Renames On Disk)
  [5] Scaffold New Archival Note
  [6] Set / Update Secure Passphrase
  [7] Open Vault in Default Browser
  [8] Cryptographic Acceleration Diagnostics
  [9] Create Archival Vault Backup (.zip)
 [10] Configure Vault Identity (Title & Brand)
 [11] Pre-Package Portable Toolchain (Download Multi-Platform Archives)
  [0] Exit
==============================================================
```

### Menu Action Breakdown

* `[1] Compile Site (Incremental)`: Runs vault audit, prompts for unresolved normalizations or broken links, prompts for `/secure/` passphrase if encrypted content exists, and compiles modified files using stat caching.
* `[2] Rebuild Site (Clean Purge)`: Purges `dist/` and build manifests, rebuilding all assets and documents from scratch.
* `[3] Audit Vault Health`: Non-destructive, read-only analysis of filenames, directory structure, dead relative links, unanchored citations, and security boundary violations.
* `[4] Normalize Vault Filenames`: Interactively calculates and applies on-disk physical renames to align file stems with the `YYYYMMDDHHMMSS-slug` convention.
* `[5] Scaffold New Archival Note`: Interactive wizard generating a new note with slugified stem, valid EDTF date, and standard frontmatter.
* `[6] Set / Update Secure Passphrase`: Prompts for passphrase held strictly in volatile daemon memory (never persisted to disk) for `/secure/` compilation.
* `[7] Open Vault in Default Browser`: Triggers OS default browser to open the bound daemon URL (offers compilation if unbuilt).
* `[8] Cryptographic Acceleration Diagnostics`: Displays active AES-GCM engine, C-ABI bindings, and hardware instruction set acceleration status.
* `[9] Create Archival Vault Backup (.zip)`: Compresses `content/` into a timestamped zip archive with a companion SHA-256 verification sidecar.
* `[10] Configure Vault Identity`: Prompts to update `vault_title`, `brand_text`, and browser `title_prefix` in `src/kykloi/config.json`.
* `[11] Pre-Package Portable Toolchain`: Sub-menu to fetch offline Python and Pandoc archives for multi-platform USB deployment:
  * `[1] Download complete multi-platform toolchain` (All targets: Linux x86_64/arm64 gnu/musl, macOS x86_64/arm64, Windows x86_64/arm64; ~330 MB).
  * `[2] Download host toolchain only` (Current operating system/architecture only; ~50 MB).
* `[0] Exit`: Terminates background HTTP server daemon and exits cleanly.

---

## 6. Command-Line Invocation Reference

Kykloi exposes a unified CLI architecture accessible directly via the `kykloi` executable command, `python3 -m kykloi`, or through root shell wrappers (`./launch.sh`, `launch.bat`).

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

### 6.2 Canonical Unified CLI Commands

The primary CLI entry point uses the standard subcommand pattern: `kykloi <command> [OPTIONS]`.

#### 1. `kykloi build`

Compiles static site distributions through publication pipelines (e.g. `html`).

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
* `--port INT`: Starting base TCP port (default: `8000`). Automatically increments if occupied.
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
* Returns exit code `0` on clean vault, `1` when diagnostics or boundary issues are detected.

#### 4. `kykloi normalize`

Calculates and applies deterministic filename stem normalizations (`YYYYMMDDHHMMSS-slug`) and updates link graphs.

```sh
kykloi normalize [OPTIONS]
```

* `--auto` / `--auto-apply`: Automatically applies calculated disk renames without interactive confirmation prompts.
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
* `--clean`: Automatically cleans ephemeral test sandboxes after field testing.
* `-k PATTERN` / `--pattern PATTERN`: Test file pattern to match (default: `test*.py`).
* `-q` / `--quiet`: Minimal test output.
* `-v` / `--verbose`: Verbose test output.

#### 6. `kykloi backup`

Creates a deterministic, hardened ZIP archive of `content/` with a companion SHA-256 checksum sidecar.

```sh
kykloi backup [OPTIONS]
```

* `--dest DIR` / `--backup-dest DIR`: Target destination directory for backup archive (default: `backups/`).
* `--name STR` / `--backup-name STR`: Explicit filename for archive (default: `kykloi-backup-content-YYYYMMDDTHHMMSSZ.zip`).
* `--prune-old`: Purges older backup archives and sidecars in target destination after creating new backup.
* `--src PATH`: Overrides source content directory (default: `content/`).

#### 7. `kykloi purge`

Cleans extracted portable runtime caches and ephemeral sandbox artifacts from system cache/temp directories.

```sh
kykloi purge
```

#### 8. `kykloi info`

Displays active cryptographic acceleration engine (OpenSSL, CommonCrypto, CNG, or Pure-Python) and environment diagnostics.

```sh
kykloi info
```

#### 9. `kykloi config`

Inspects or updates vault identity metadata in `config.json`.

```sh
kykloi config [OPTIONS]
```

* `--title STR`: Updates `vault_title` in configuration.
* `--brand STR`: Updates `brand_text` (monogram/header label) in configuration.
* `--prefix STR`: Updates `title_prefix` for browser document tabs in configuration.
* `--config-path PATH`: Overrides JSON configuration path.

#### 10. `kykloi new`

Interactive wizard to scaffold a new archival note with slugified stem, valid EDTF date, and standard frontmatter.

```sh
kykloi new [OPTIONS]
```

* `--src PATH`: Source content vault directory (default: `content/`).

---

### 6.3 Backwards-Compatible Legacy Flags

For seamless backward compatibility with existing scripts and workflows, top-level flags are automatically normalized into canonical subcommands prior to parsing:

| Legacy Flag | Canonical Subcommand Equivalent | Description |
| :--- | :--- | :--- |
| `kykloi --build` | `kykloi build` | Compile static distribution |
| `kykloi --audit` | `kykloi audit` | Run vault health analysis |
| `kykloi --normalize` | `kykloi normalize` | Interactively normalize filenames |
| `kykloi --auto-normalize` | `kykloi normalize --auto` | Automatically apply filename renames |
| `kykloi --test` | `kykloi test --field` | Execute field test diagnostics suite |
| `kykloi --clean-test` | `kykloi test --field --clean` | Execute field tests and clean sandbox |
| `kykloi --unit-test` | `kykloi test --unit` | Execute modular unit tests |
| `kykloi --test-all` | `kykloi test --all` | Execute all test suites |
| `kykloi --backup` | `kykloi backup` | Create archival vault backup |
| `kykloi --purge-cache` | `kykloi purge` | Purge temporary runtime caches |
| `kykloi --crypto-info` | `kykloi info` | Display cryptographic engine status |
| `kykloi --new` | `kykloi new` | Scaffold a new note |
| `kykloi --set-title STR` | `kykloi config --title STR` | Update vault title |
| `kykloi --set-brand STR` | `kykloi config --brand STR` | Update vault brand |
| `kykloi --set-title-prefix STR` | `kykloi config --prefix STR` | Update tab title prefix |

---

### 6.4 Offline Toolchain Utilities

Toolchain management tools are accessible via top-level flags or direct module execution:

```sh
# Fetch toolchain archives for current host OS/architecture:
kykloi --fetch-host
# or:
python3 -m kykloi.tools.fetch_tools --host-only

# Fetch full multi-platform offline toolchain archives:
kykloi --fetch-all
# or:
python3 -m kykloi.tools.fetch_tools

# Force re-download even if checksums match:
kykloi --fetch-force

# Verify checksums of physical archives against manifest:
python3 -m kykloi.tools.verify_manifest [--manifest PATH] [--archives PATH] [--update]
```

---

### 6.5 Delegation Shims

For compatibility with legacy references, minimal delegation shims remain available:

* `src/kykloi/launch.py` -> delegates directly to `kykloi.cli.main.main()`
* `src/kykloi/build/build.py` -> delegates directly to `kykloi.pipelines.html_ssg.pipeline.HtmlSSGPipeline`
* `src/kykloi/normalize/cli.py` -> translates legacy flags and delegates to `kykloi.cli.main.main()`

---

## 7. Environment Variables Reference

| Variable | Type | Description | Default |
| :--- | :--- | :--- | :--- |
| `KYKLOI_ENCRYPT_KEY` | String | Passphrase for encrypting and decrypting `/secure/` vault notes. | `None` |
| `KYKLOI_FORCE_FALLBACK` | `1` / `0` | If `1`, bypasses host Python/Pandoc probing and forces portable runtime extraction. | `0` |
| `KYKLOI_RUNTIME_DIR` | Path | Explicit directory for extracting portable toolchain runtimes (bypasses `noexec` mounts). | OS cache / temp |
| `KYKLOI_LIBC` | `gnu` / `musl` | Overrides Linux libc auto-detection for portable toolchain selection. | Auto-detected |
| `KYKLOI_CRYPTO_ENGINE` | `pure` | If set to `pure`, forces pure-Python AES-GCM engine, bypassing hardware C-ABI libraries. | Auto-selected |
| `KYKLOI_CONTENT_DIR` | Path | Overrides source directory for notes and media. | `<repo>/content` |
| `KYKLOI_DIST_DIR` | Path | Overrides output directory for static site compilation. | `<repo>/dist` |
| `KYKLOI_DB_PATH` | Path | Overrides path to SQLite ledger database. | `<repo>/src/kykloi/normalize/vault-index.db` |
| `KYKLOI_CONFIG_PATH` | Path | Overrides path to vault identity configuration file. | `<repo>/src/kykloi/config.json` |
| `KYKLOI_LOG_MAX_BYTES` | Integer | Maximum byte threshold before rotating log files. | `5242880` (5 MB) |
| `REQ_MAJ` | Integer | Minimum required Python major version evaluated by launcher scripts. | `3` |
| `REQ_MIN` | Integer | Minimum required Python minor version evaluated by launcher scripts. | `10` |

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
* **Default Socket Binding**: `127.0.0.1:8000` (iterates up to port `8015` on collision).
* **RFC 7233 Byte-Range Compliance**: Supports `Range: bytes=start-end` requests for streaming media and partial chunk fetching of `search.db` and WebAssembly binaries.
* **MIME Mapping**:
  * `.wasm` -> `application/wasm`
  * `.woff2` -> `font/woff2`
  * `.webmanifest` -> `application/manifest+json`
  * `.enc` -> `application/octet-stream`
  * `.svg` -> `image/svg+xml`
* **Compilation Lock Concurrency**: Emits HTTP `503 Service Unavailable` with `Retry-After: 1` if a client requests assets while a compilation process is active.

---

## 10. Automated Field Testing & Diagnostics

Kykloi includes an end-to-end field testing suite exercising all components in an isolated temporary sandbox:

```sh
# Run field test suite:
kykloi test --field
# or legacy flag:
kykloi --test

# Run field test suite and clean ephemeral artifacts:
kykloi test --field --clean
# or legacy flag:
kykloi --clean-test

# Run modular unit tests:
kykloi test --unit

# Run all test suites:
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
