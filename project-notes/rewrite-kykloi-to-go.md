## User

[@previous-project-readme.md](file:///Users/bonju/dev/wyrdgewin/previous-project-readme.md) describes a previous python based project which i am now attempting to rewrite in go. my objective is to strip the project of tui, greatly simplify, streamline and reduce the cli complexity, and maintain equivalent archival and portability capacity as the old version. i have copied assets to `assets/`, but they are disorganized and not attached to anything in the go project yet. the go project consists of a meager outline and this morning i worked to create `aesgcm.go` but have not reviewed it yet.

i am interested in your current insight into what i have done so far, whether anything should be logically reorganized, and where my first investments in development time should be placed.

**Tool Call: 50 matches**
Status: Completed

file:///Users/bonju/dev/wyrdgewin

file:///Users/bonju/dev/wyrdgewin/.gitignore

file:///Users/bonju/dev/wyrdgewin/assets

file:///Users/bonju/dev/wyrdgewin/assets/css

file:///Users/bonju/dev/wyrdgewin/assets/css/pico.css

file:///Users/bonju/dev/wyrdgewin/assets/css/style.css

file:///Users/bonju/dev/wyrdgewin/assets/embed.go

file:///Users/bonju/dev/wyrdgewin/assets/fonts

file:///Users/bonju/dev/wyrdgewin/assets/fonts/jetbrainsmono-variablefont_wght-webfont.woff2

file:///Users/bonju/dev/wyrdgewin/assets/fonts/libertinusserif-bold-webfont.woff2

file:///Users/bonju/dev/wyrdgewin/assets/fonts/libertinusserif-bolditalic-webfont.woff2

file:///Users/bonju/dev/wyrdgewin/assets/fonts/libertinusserif-italic-webfont.woff2

file:///Users/bonju/dev/wyrdgewin/assets/fonts/libertinusserif-regular-webfont.woff2

file:///Users/bonju/dev/wyrdgewin/assets/js

file:///Users/bonju/dev/wyrdgewin/assets/js/decrypt.js

file:///Users/bonju/dev/wyrdgewin/assets/js/search_worker.js

file:///Users/bonju/dev/wyrdgewin/assets/js/sqlite3.js

file:///Users/bonju/dev/wyrdgewin/assets/js/sqlite3.wasm

file:///Users/bonju/dev/wyrdgewin/assets/js/wasm-search.js

file:///Users/bonju/dev/wyrdgewin/assets/katex

file:///Users/bonju/dev/wyrdgewin/assets/katex/README.md

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/auto-render.js

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/auto-render.min.js

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/auto-render.mjs

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/copy-tex.js

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/copy-tex.min.js

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/copy-tex.mjs

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/mathtex-script-type.js

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/mathtex-script-type.min.js

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/mathtex-script-type.mjs

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/mhchem.js

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/mhchem.min.js

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/mhchem.mjs

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/render-a11y-string.js

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/render-a11y-string.min.js

file:///Users/bonju/dev/wyrdgewin/assets/katex/contrib/render-a11y-string.mjs

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_AMS-Regular.ttf

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_AMS-Regular.woff

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_AMS-Regular.woff2

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_Caligraphic-Bold.ttf

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_Caligraphic-Bold.woff

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_Caligraphic-Bold.woff2

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_Caligraphic-Regular.ttf

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_Caligraphic-Regular.woff

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_Caligraphic-Regular.woff2

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_Fraktur-Bold.ttf

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_Fraktur-Bold.woff

file:///Users/bonju/dev/wyrdgewin/assets/katex/fonts/KaTeX_Fraktur-Bold.woff2

**Tool Call: 4 matches**
Status: Completed

file:///Users/bonju/dev/wyrdgewin/assets/embed.go

file:///Users/bonju/dev/wyrdgewin/cmd/wyrdgewin/main.go

file:///Users/bonju/dev/wyrdgewin/internal/crypto/aesgcm.go

file:///Users/bonju/dev/wyrdgewin/internal/crypto/aesgcm_test.go

**Tool Call: List the `wyrdgewin` directory's contents**
Status: Completed

# Folders:
wyrdgewin/assets
wyrdgewin/cmd
wyrdgewin/internal

# Files:
wyrdgewin/.gitignore
wyrdgewin/go.mod
wyrdgewin/initial notes.md
wyrdgewin/previous-project-readme.md
wyrdgewin/system-instructions.md


**Tool Call: Read file `initial notes.md`**
Status: Completed

````wyrdgewin/initial notes.md
     1	# Initial Go Investigation
     2	
     3	*I am looking in to learning Go as an alternative to Python. For learning, I thought it would be interesting to work on a Go version of Kykloi, because I already have extremely clear requirements and restraints defined, and know what the end structure should accomplish.*
     4	
     5	## Go Project Layout
     6	
     7	In `~/dev/wyrdgewin`. This is an initial concept of the eventual structure, as I have been reading about how packages and modules work in Go.
     8	
     9	```text
    10	kykloi/
    11	├── cmd/
    12	│   └── kykloi/
    13	│       └── main.go          # CLI router (build, serve, normalize, audit, backup)
    14	│
    15	├── internal/                # Core domain packages
    16	│   ├── vault/               # Vault discovery, frontmatter parsing, slugification
    17	│   │   ├── scan.go          # Walking directory, ignoring junk/symlinks
    18	│   │   ├── slug.go          # Timestamped slug generation and validation
    19	│   │   └── note.go          # Frontmatter extraction & metadata types
    20	│   │
    21	│   ├── graph/               # Link extraction, audit, and healing
    22	│   │   ├── graph.go         # Map of markdown targets & broken link detection
    23	│   │   └── heal.go          # In-place markdown link rewriter
    24	│   │
    25	│   ├── ledger/              # Vault database management
    26	│   │   └── db.go            # SQLite ledger (state tracking, content hashes)
    27	│   │
    28	│   ├── crypto/              # Security envelope
    29	│   │   └── aesgcm.go        # AES-256-GCM + PBKDF2 (stdlib crypto)
    30	│   │
    31	│   ├── pipeline/            # Static site generator orchestration
    32	│   │   ├── compiler.go      # Pandoc process invocation & workers
    33	│   │   └── search.go        # Compiles the client-side search.db (FTS5)
    34	│   │
    35	│   ├── server/              # Preview daemon
    36	│   │   └── server.go        # net/http file server (native byte-range support)
    37	│   │
    38	│   └── backup/              # Archival backups
    39	│       └── zip.go           # Hardened, deterministic ZIP + SHA256 sidecar
    40	│
    41	├── assets/                  # Web and compilation assets (EMBEDDED into binary)
    42	│   ├── embed.go             # //go:embed * - exposes assets to the pipeline
    43	│   ├── templates/           # Pandoc HTML base templates
    44	│   ├── filters/             # Lua filters (e.g., translate-links.lua)
    45	│   └── web/                 # Static web runtime (CSS, SQLite WASM, search worker)
    46	│
    47	├── go.mod
    48	├── go.sum
    49	└── Makefile
    50	```
    51	
    52	## User Vault Layout
    53	
    54	In a Go version, the vault would be completely seperate than the program.
    55	
    56	```text
    57	my-vault/
    58	├── kykloi.yaml              # Vault identity (Title, brand, custom settings)
    59	│
    60	├── content/                 # User notes and source assets
    61	│   ├── 20261116170353-welcome.md
    62	│   ├── media/
    63	│   │   └── diagram.png
    64	│   └── secure/              # Files here get AES-GCM encrypted
    65	│       └── 20261201090000-private-note.md
    66	│
    67	├── dist/                    # Compiled static website (generated)
    68	│   ├── index.html
    69	│   ├── search.db            # Client-side SQLite FTS5 search index
    70	│   └── secure/              # .enc payloads & encrypted media
    71	│
    72	├── backups/                 # Generated ZIP archives + SHA-256 sidecars
    73	│
    74	└── .kykloi/                 # Internal engine metadata (safe to gitignore)
    75	    ├── ledger.db            # State tracking, hashes, build cache
    76	    └── logs/                # Audit reports, broken-links.log
    77	```
    78	
    79	## Host Cache Layout
    80	
    81	This is where Pandoc or sandboxing would be. Go has a great feature of natively knowing where to find the host systems cache irrespective of OS with `os.UserCacheDir()`.
    82	
    83	```text
    84	~/.cache/kykloi/
    85	├── pandoc/                  # Pandoc binary / sandbox staging (if applicable)
    86	└── temp/                    # Temporary build artifacts during compilation
    87	```
    88	
    89	## Notes
    90	
    91	* Go uses project directory structure to define package or module scope and access. The main application entry point is in `projectname/cmd/projectname/main.go`. In `projectname/internal` each subdirectory is an internal package, available only internally to the Go program.
    92	
    93	* Go has built in standard library AES-GCM cryptography, no more discovery or Python fallback is necessary. Use the standard library `crypto/aes` and `crypto/cipher` packages.
    94	
    95	* HTTP byte range requests and MIME types are handled automatically using Go's standard library server functionality.
    96	
    97	* Static assets can be bundled directly into the compiled Go binaries (web fonts, pandoc config/templates, sqlite wasm, decrypt.js, etc.) However, this is not a viable way to manage Pandoc.
    98	
    99	* Pandoc versions should be pinned to my own GitHub repo as my Python version did for best reliability. I can always distribute and use via flash drive, as I have all the needed binaries stored locally, but this is primarily for catastrophe or air-gapped environments.
   100	
   101	* Allow a manual override flag or env var so that I can bypass the Pandoc download and point at a local binary for an airgapped environment.
   102	
   103	## Questions
   104	
   105	* Where should unit testing be stored, and how does it work in Go?
   106	
   107	* How will I ensure a static Pandoc version appropriate to the host system is available in the host cache?
   108	
   109	* Does Go handle SQLite with it's standard library? If not, how can I ensure the package used is a permanent resource for archival durability?

````


**Tool Call: Read file `system-instructions.md`**
Status: Completed

```wyrdgewin/system-instructions.md
     1	# Context and Principles
     2	
     3	* I am building a personal knowlege management system from a previous iteration in Python as a Go program.
     4	
     5	* The project relies on Pandoc (3.1.11 to 3.14). The specific Pandoc version binaries for all platforms available will be stored in my personal GitHub 
     6	
     7	* Project ideals are archival durability, backwards compatibility, platform independence and functionality from portable storage, academic typography and citations, zero-dependency (as possible), determinism.
     8	
     9	* The user content will be in a vault containing Markdown documents and database ledgers, distribution artifacts (static website), and configuration/personalization.
    10	
    11	* I am shooting for initial CLI interface with minimal/simple entrypoints. The eventual project name will be `kykloi` and this should be the main command line invokation (i.e. `kykloi ssg`, etc.) I want as little complexity as possible initially. I do not want to build a central TUI initially, just easy to use and read CLI inputs/outputs and user prompts.
    12	
    13	* The program will treat user Markdown content and assets as the ultimate archival grade independant, human legible plaintext. All filenames within the vault, regardless of directory depth, will be unique. Links between documents or between documents and media will be entirely relative pathing, so they remain human legible and resolvable if the program ceases to function for any reason in the future. YAML frontmatter will contain metadata describing the content, never the formatting. Full Pandoc bibliography management via YAML frontmatter or global `bibliography.yml` and `.csl` files.

```


**Tool Call: Read file `go.mod`**
Status: Completed

```wyrdgewin/go.mod
     1	module github.com/BonJustin/wyrdgewin
     2	
     3	go 1.27.5

```


**Tool Call: Read file `cmd/wyrdgewin/main.go`**
Status: Completed

```wyrdgewin/cmd/wyrdgewin/main.go
     1	package main
     2	
     3	import (
     4		"fmt"
     5	)
     6	
     7	const version = "0.1.0"
     8	
     9	func main() {
    10		fmt.Printf("wyrdgewin v%s\n", version)
    11	}

```


**Tool Call: Read file `internal/crypto/aesgcm.go`**
Status: Completed

```wyrdgewin/internal/crypto/aesgcm.go
     1	// Package crypto provides AES-GCM encryption and key derivation utilities.
     2	package crypto
     3	
     4	import (
     5		"crypto/aes"
     6		"crypto/cipher"
     7		"crypto/hmac"
     8		"crypto/rand"
     9		"crypto/sha256"
    10		"encoding/base64"
    11		"encoding/binary"
    12		"errors"
    13		"fmt"
    14		"io"
    15		"os"
    16		"path/filepath"
    17	)
    18	
    19	const (
    20		SaltSize        = 16
    21		NonceSize       = 12
    22		KeySize         = 32     // AES-256
    23		PBKDF2Rounds    = 100000 // Kykloi standard
    24		TagSize         = 16     // GCM standard tag size
    25		FingerprintSalt = "kykloi:key_rotation_fingerprint:v1"
    26	)
    27	
    28	var (
    29		ErrEnvelopeTooShort = errors.New("crypto: envelope too short")
    30		ErrDecryptionFailed = errors.New("crypto: authentication failed (incorrect passphrase or corrupted data)")
    31	)
    32	
    33	// DeriveKey implements PBKDF2-HMAC-SHA256 (RFC 2898 / RFC 8018)
    34	// using only Go standard library primitives.
    35	// Fully interoperable with browser WebCrypto window.crypto.subtle.deriveKey().
    36	func DeriveKey(password string, salt []byte, iter int, keyLen int) []byte {
    37		prf := hmac.New(sha256.New, []byte(password))
    38		hashLen := prf.Size()
    39		numBlocks := (keyLen + hashLen - 1) / hashLen
    40	
    41		var (
    42			blockBuf [4]byte
    43			dk       = make([]byte, 0, numBlocks*hashLen)
    44			u        = make([]byte, hashLen)
    45			t        = make([]byte, hashLen)
    46		)
    47	
    48		for block := 1; block <= numBlocks; block++ {
    49			// U_1 = PRF(password, salt || INT_32_BE(block))
    50			prf.Reset()
    51			prf.Write(salt)
    52			binary.BigEndian.PutUint32(blockBuf[:], uint32(block))
    53			prf.Write(blockBuf[:])
    54			u = prf.Sum(u[:0])
    55			copy(t, u)
    56	
    57			// U_2 ... U_iter
    58			for i := 1; i < iter; i++ {
    59				prf.Reset()
    60				prf.Write(u)
    61				u = prf.Sum(u[:0])
    62				for k := 0; k < hashLen; k++ {
    63					t[k] ^= u[k]
    64				}
    65			}
    66			dk = append(dk, t...)
    67		}
    68	
    69		return dk[:keyLen]
    70	}
    71	
    72	// ComputePassphraseFingerprint creates a deterministic SHA-256 fingerprint of the passphrase.
    73	func ComputePassphraseFingerprint(passphrase string) string {
    74		h := sha256.New()
    75		h.Write([]byte(FingerprintSalt))
    76		h.Write([]byte(passphrase))
    77		return fmt.Sprintf("%x", h.Sum(nil))
    78	}
    79	
    80	// Encrypt packages plaintext into Kykloi's envelope:
    81	// salt(16) + iv(12) + ciphertext(N) + tag(16)
    82	func Encrypt(plaintext []byte, passphrase string) ([]byte, error) {
    83		salt := make([]byte, SaltSize)
    84		if _, err := io.ReadFull(rand.Reader, salt); err != nil {
    85			return nil, fmt.Errorf("failed to generate salt: %w", err)
    86		}
    87	
    88		iv := make([]byte, NonceSize)
    89		if _, err := io.ReadFull(rand.Reader, iv); err != nil {
    90			return nil, fmt.Errorf("failed to generate iv: %w", err)
    91		}
    92	
    93		key := DeriveKey(passphrase, salt, PBKDF2Rounds, KeySize)
    94	
    95		block, err := aes.NewCipher(key)
    96		if err != nil {
    97			return nil, fmt.Errorf("failed to create cipher: %w", err)
    98		}
    99	
   100		gcm, err := cipher.NewGCM(block)
   101		if err != nil {
   102			return nil, fmt.Errorf("failed to create GCM: %w", err)
   103		}
   104	
   105		// Output buffer: Salt + IV + Ciphertext + Tag
   106		envelope := make([]byte, 0, SaltSize+NonceSize+len(plaintext)+gcm.Overhead())
   107		envelope = append(envelope, salt...)
   108		envelope = append(envelope, iv...)
   109	
   110		// gcm.Seal appends the ciphertext and 16-byte tag
   111		envelope = gcm.Seal(envelope, iv, plaintext, nil)
   112	
   113		return envelope, nil
   114	}
   115	
   116	// Decrypt opens and authenticates a Kykloi envelope.
   117	func Decrypt(envelope []byte, passphrase string) ([]byte, error) {
   118		minLen := SaltSize + NonceSize + TagSize
   119		if len(envelope) < minLen {
   120			return nil, ErrEnvelopeTooShort
   121		}
   122	
   123		salt := envelope[:SaltSize]
   124		iv := envelope[SaltSize : SaltSize+NonceSize]
   125		ciphertextAndTag := envelope[SaltSize+NonceSize:]
   126	
   127		key := DeriveKey(passphrase, salt, PBKDF2Rounds, KeySize)
   128	
   129		block, err := aes.NewCipher(key)
   130		if err != nil {
   131			return nil, fmt.Errorf("failed to create cipher: %w", err)
   132		}
   133	
   134		gcm, err := cipher.NewGCM(block)
   135		if err != nil {
   136			return nil, fmt.Errorf("failed to create GCM: %w", err)
   137		}
   138	
   139		plaintext, err := gcm.Open(nil, iv, ciphertextAndTag, nil)
   140		if err != nil {
   141			return nil, ErrDecryptionFailed
   142		}
   143	
   144		return plaintext, nil
   145	}
   146	
   147	// EncryptPayload encrypts UTF-8 content and formats as Base64 (for HTML payload embeds).
   148	func EncryptPayload(content, passphrase string) (string, error) {
   149		envelope, err := Encrypt([]byte(content), passphrase)
   150		if err != nil {
   151			return "", err
   152		}
   153		return base64.StdEncoding.EncodeToString(envelope), nil
   154	}
   155	
   156	// DecryptPayload decodes a Base64 string and decrypts the content (for CLI inspection).
   157	func DecryptPayload(base64Payload, passphrase string) (string, error) {
   158		envelope, err := base64.StdEncoding.DecodeString(base64Payload)
   159		if err != nil {
   160			return "", fmt.Errorf("invalid base64 payload: %w", err)
   161		}
   162		plaintext, err := Decrypt(envelope, passphrase)
   163		if err != nil {
   164			return "", err
   165		}
   166		return string(plaintext), nil
   167	}
   168	
   169	// EncryptBinaryFile encrypts a file atomically to dstPath.
   170	func EncryptBinaryFile(srcPath, dstPath, passphrase string) error {
   171		plaintext, err := os.ReadFile(srcPath)
   172		if err != nil {
   173			return fmt.Errorf("failed to read source file: %w", err)
   174		}
   175	
   176		envelope, err := Encrypt(plaintext, passphrase)
   177		if err != nil {
   178			return fmt.Errorf("failed to encrypt file: %w", err)
   179		}
   180	
   181		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
   182			return fmt.Errorf("failed to create destination dir: %w", err)
   183		}
   184	
   185		tmpFile := dstPath + ".tmp"
   186		if err := os.WriteFile(tmpFile, envelope, 0644); err != nil {
   187			return fmt.Errorf("failed to write tmp file: %w", err)
   188		}
   189	
   190		if err := os.Rename(tmpFile, dstPath); err != nil {
   191			_ = os.Remove(tmpFile)
   192			return fmt.Errorf("failed to commit encrypted file: %w", err)
   193		}
   194	
   195		return nil
   196	}
   197	
   198	// DecryptBinaryFile decrypts an on-disk .enc file directly to dstPath.
   199	func DecryptBinaryFile(srcPath, dstPath, passphrase string) error {
   200		envelope, err := os.ReadFile(srcPath)
   201		if err != nil {
   202			return fmt.Errorf("failed to read encrypted file: %w", err)
   203		}
   204	
   205		plaintext, err := Decrypt(envelope, passphrase)
   206		if err != nil {
   207			return fmt.Errorf("failed to decrypt file: %w", err)
   208		}
   209	
   210		if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
   211			return fmt.Errorf("failed to create destination dir: %w", err)
   212		}
   213	
   214		return os.WriteFile(dstPath, plaintext, 0644)
   215	}

```


**Tool Call: Read file `internal/crypto/aesgcm_test.go`**
Status: Completed

```wyrdgewin/internal/crypto/aesgcm_test.go
     1	package crypto
     2	
     3	import "testing"
     4	
     5	func TestEncryptDecryptRoundTrip(t *testing.T) {
     6		pass := "secret-test-passphrase"
     7		original := "Hello, Wyrdgewin!"
     8	
     9		encrypted, err := EncryptPayload(original, pass)
    10		if err != nil {
    11			t.Fatalf("unexpected encrypt error: %v", err)
    12		}
    13	
    14		decrypted, err := DecryptPayload(encrypted, pass)
    15		if err != nil {
    16			t.Fatalf("unexpected decrypt error: %v", err)
    17		}
    18	
    19		if decrypted != original {
    20			t.Fatalf("expected %q, got %q", original, decrypted)
    21		}
    22	}

```


**Tool Call: Read file `assets/embed.go`**
Status: Completed

```wyrdgewin/assets/embed.go

```


**Tool Call: List the `wyrdgewin/assets` directory's contents**
Status: Completed

# Folders:
wyrdgewin/assets/css
wyrdgewin/assets/fonts
wyrdgewin/assets/js
wyrdgewin/assets/katex
wyrdgewin/assets/lua
wyrdgewin/assets/ssg-assets
wyrdgewin/assets/templates

# Files:
wyrdgewin/assets/embed.go


**Tool Call: List the `wyrdgewin/assets/lua` directory's contents**
Status: Completed


# Files:
wyrdgewin/assets/lua/translate-links.lua


**Tool Call: List the `wyrdgewin/assets/ssg-assets` directory's contents**
Status: Completed


# Files:
wyrdgewin/assets/ssg-assets/apple-touch-icon.png
wyrdgewin/assets/ssg-assets/favicon-96x96.png
wyrdgewin/assets/ssg-assets/favicon.ico
wyrdgewin/assets/ssg-assets/favicon.svg
wyrdgewin/assets/ssg-assets/index.html
wyrdgewin/assets/ssg-assets/site.webmanifest
wyrdgewin/assets/ssg-assets/web-app-manifest-192x192.png
wyrdgewin/assets/ssg-assets/web-app-manifest-512x512.png


**Tool Call: List the `wyrdgewin/assets/templates` directory's contents**
Status: Completed


# Files:
wyrdgewin/assets/templates/about.md
wyrdgewin/assets/templates/html-config.yaml
wyrdgewin/assets/templates/pandoc-template.html


**Tool Call: List the `wyrdgewin/assets/js` directory's contents**
Status: Completed


# Files:
wyrdgewin/assets/js/decrypt.js
wyrdgewin/assets/js/search_worker.js
wyrdgewin/assets/js/sqlite3.js
wyrdgewin/assets/js/sqlite3.wasm
wyrdgewin/assets/js/wasm-search.js


**Tool Call: List the `wyrdgewin/assets/css` directory's contents**
Status: Completed


# Files:
wyrdgewin/assets/css/pico.css
wyrdgewin/assets/css/style.css


**Tool Call: List the `wyrdgewin/assets/fonts` directory's contents**
Status: Completed


# Files:
wyrdgewin/assets/fonts/jetbrainsmono-variablefont_wght-webfont.woff2
wyrdgewin/assets/fonts/libertinusserif-bold-webfont.woff2
wyrdgewin/assets/fonts/libertinusserif-bolditalic-webfont.woff2
wyrdgewin/assets/fonts/libertinusserif-italic-webfont.woff2
wyrdgewin/assets/fonts/libertinusserif-regular-webfont.woff2


**Tool Call: Check project diagnostics**
Status: Completed

Diagnostics successfully refreshed.

/Users/bonju/dev/wyrdgewin/assets/embed.go: 1 error(s), 0 warning(s)


**Tool Call: Check diagnostics for `wyrdgewin/assets/embed.go`**
Status: Completed

Diagnostics successfully refreshed.

error at line 1: expected ';', found 'EOF'


**Tool Call: Read file `previous-project-readme.md` (lines 1-150)**
Status: Completed

````wyrdgewin/previous-project-readme.md
     1	# Kykloi (Previous Python Implementation) README
     2	
     3	## 1. Project Overview & Core Architecture
     4	
     5	* **Archival Philosophy**: Offline-first, deterministic knowledge vault compiler transforming plain-text Markdown repositories into self-contained, client-side searchable static HTML distributions.
     6	* **Zero External Dependencies**: Core engine operates exclusively on the Python standard library (no third-party `pip` dependencies; `dependencies = []`).
     7	* **Document Compilation**: Uses Pandoc (>= 3.0) via Lua filters to compile CommonMark Markdown to semantic, accessible HTML.
     8	* **Deterministic Ledger**: SQLite catalog (`vault-index.db`) indexes document metadata, cryptographic SHA-256 digests, citation keys, and relative link graphs.
     9	* **Client-Side Search**: Compiles an offline SQLite FTS5 database (`search.db`) queried in the browser via SQLite WASM and Web Workers.
    10	* **Selective Vault Encryption**: Content placed in `content/secure/` is compiled to AES-256-GCM encrypted payloads (`.enc`) and decrypted client-side via the browser Web Cryptography API (`window.crypto.subtle`).
    11	* **Hardware Acceleration**: Automatic C-ABI crypto acceleration via native system libraries (macOS CommonCrypto, Windows CNG/BCrypt, POSIX OpenSSL `libcrypto`) with a pure-Python fallback.
    12	* **Portable Appliance**: Portable toolchain bootstrapping enables running entirely off air-gapped removable media (flash drives) across Linux, macOS, and Windows without host installation.
    13	
    14	---
    15	
    16	## 2. Workspace & Filesystem Layout
    17	
    18	```text
    19	kykloi/
    20	├── content/                    # Source archival vault (Markdown notes and media)
    21	│   └── secure/                 # Optional encrypted subtree (compiled to client-side encrypted blobs)
    22	├── dist/                       # Compiled static site distribution (web root)
    23	├── backups/                    # Default destination for deterministic vault zip archives
    24	├── logs/                       # Application telemetry, broken link reports, and test logs
    25	├── test-content/               # Test fixtures and reference integration content
    26	│   └── secure/                 # Encrypted subtree test fixtures
    27	├── tests/                      # Modular unit and integration test suites
    28	│   ├── conftest.py             # Shared pytest fixtures and test configuration
    29	│   ├── integration/            # Subsystem lifecycle integration tests
    30	│   └── unit/                   # Modular unit tests (by subsystem)
    31	├── launch.sh                   # POSIX launcher wrapper (Linux & macOS)
    32	├── launch.bat                  # Windows batch launcher wrapper
    33	├── pyproject.toml              # Standard Python packaging metadata
    34	├── uv.lock                     # Deterministic dependency lockfile
    35	└── src/kykloi/                 # Core engine package
    36	    ├── __init__.py             # Package root and top-level public API exports
    37	    ├── __main__.py             # Executable module entry point (`python -m kykloi`)
    38	    ├── backup.py               # Archival backup generator (hardened ZIP + SHA-256 sidecar)
    39	    ├── paths.py                # Centralized workspace path resolution
    40	    ├── config.json             # Vault identity configuration (title, brand, tab prefix)
    41	    ├── about.md                # Default vault about/colophon content
    42	    ├── test_runner.py          # Field test harness and environment diagnostic suite
    43	    ├── cli/                    # Unified command-line interface & server
    44	    │   ├── __main__.py         # CLI module entry point (`python -m kykloi.cli`)
    45	    │   ├── main.py             # CLI parser and unified subcommand router
    46	    │   ├── server.py           # Threaded HTTP preview server and range handler
    47	    │   └── tui.py              # Interactive console control plane (TUI)
    48	    ├── core/                   # Shared foundational utilities
    49	    │   ├── citations.py        # BibTeX key extraction and citation scanners
    50	    │   ├── config.py           # Vault configuration loader
    51	    │   ├── frontmatter.py      # Frontmatter parser and metadata extraction
    52	    │   ├── logger.py           # Centralized FIFO-pruned telemetry and console logging
    53	    │   ├── markdown.py         # Code-block and delimiter masking primitives
    54	    │   └── slugify.py          # Deterministic stem slugification routines
    55	    ├── crypto/                 # AES-256-GCM encryption & hardware acceleration
    56	    │   ├── c_abi.py            # OpenSSL / CommonCrypto / CNG C-ABI accelerator
    57	    │   ├── envelope.py         # Encrypted container serialization
    58	    │   ├── kat.py              # Known Answer Test cryptographic validation
    59	    │   ├── pure.py             # Pure-Python AES-GCM fallback
    60	    │   └── resolver.py         # Hardware acceleration capability probe
    61	    ├── normalize/              # Vault ledger, sanitization, and link healing
    62	    │   ├── cli.py              # Normalized CLI entry point and audit runner
    63	    │   ├── engine.py           # Diff and rename computation engine
    64	    │   ├── graph.py            # Link extraction, validation, and healing graph
    65	    │   ├── citations.py        # Vault-level citation reconciliation and auditing
    66	    │   └── vault-index.db      # SQLite ledger index file
    67	    ├── pipelines/              # Extensible publishing pipeline subsystem
    68	    │   ├── base.py             # BasePipeline abstract interface & PipelineResult
    69	    │   └── html_ssg/           # High-performance HTML static site generator
    70	    │       ├── compiler.py     # Pandoc worker compilation runner
    71	    │       ├── pipeline.py     # HtmlSSGPipeline implementation
    72	    │       ├── search.py       # Offline SQLite FTS5 search index builder
    73	    │       ├── html-config.yaml # Pandoc metadata configuration
    74	    │       ├── translate-links.lua # AST link translation filter (maps .md -> .html)
    75	    │       ├── templates/      # Pandoc HTML templates (pandoc-template.html)
    76	    │       ├── root/           # Static site root assets (landing page index.html, manifest, favicons)
    77	    │       └── assets/         # CSS (Pico), JS (SQLite WASM), fonts, KaTeX
    78	    ├── storage/                # Canonical storage abstractions
    79	    │   ├── db.py               # VaultDB SQLite ledger interface & build cache
    80	    │   └── scanner.py          # Vault filesystem scanner and SHA-256 digest
    81	    └── tools/                  # Offline runtime management
    82	        ├── fetch_tools.py      # Portable toolchain fetcher and hash verification
    83	        ├── verify_manifest.py  # Checksum integrity auditor for downloaded archives
    84	        ├── pandoc.py           # Pandoc binary discovery and execution wrapper
    85	        ├── tools-manifest.json # Cryptographic manifest of portable Python & Pandoc archives
    86	        └── archives/           # Local staging cache for pre-packaged toolchain tarballs
    87	```
    88	
    89	---
    90	
    91	## 3. Vault Invariants & Conventions
    92	
    93	* **Low-Mutation Archival Standard**: Kykloi never modifies the internal text of user Markdown files with the sole exception of internal link healing to prevent broken references when renaming notes.
    94	* **Deterministic File Stem Slugs**: `[YYYYMMDDHHMMSS-]kebab-case-title.ext`
    95	  * Leading 14-digit timestamp prefix (`YYYYMMDDHHMMSS-`) is the canonical UID format generated by `kykloi new` and standard for archival notes; 8-, 12-, and 14-digit prefixes are recognized during title extraction.
    96	  * Valid stems match `^[a-z0-9][a-z0-9\-_]*$` (lowercase alphanumeric, hyphens, and underscores). Reserved stems (such as `index`) are disallowed.
    97	  * Preserved lowercase extension (`.md`, `.png`, `.jpg`, `.pdf`, etc.).
    98	* **Standard Frontmatter**: Canonical YAML block at file origin:
    99	
   100	  ```yaml
   101	  ---
   102	  title: "Document Title"
   103	  date_edtf: "YYYY-MM-DD"
   104	  keywords: ["tag1", "tag2"]
   105	  ---
   106	  ```
   107	
   108	  * `title`: Document title (inferred automatically from the filename stem if omitted).
   109	  * `date_edtf`: EDTF / ISO-8601 date string (accepts `date` as a fallback key).
   110	  * `keywords`: Tag list (`["tag1", "tag2"]`) or space-delimited string (indexed in `search.db`).
   111	  * Document overrides: Notes can declare `bibliography: custom.bib`, `csl: style.csl`, or embedded `references: [...]`.
   112	* **Relative Link Architecture**:
   113	  * **Explicitly Disallowed**: Proprietary wikilinks (`[[target]]`) are deliberately unsupported to ensure total repository legibility without an active indexer or proprietary application.
   114	  * **Standard Markdown Links**: `[Label](path/to/20261116170353-target-note.md)`
   115	  * **Media Embeds**: `![Alt Text](media/diagram.png)`
   116	  * **Pandoc Citations**: `[@citation_key]` or `@citation_key`
   117	  * **Destination Paths**: Supports angle brackets for spaced paths (`<path with spaces/note.md>`) and preserves URL fragment/query suffixes (`#heading`, `?query`) during healing.
   118	  * **Link & Media Translation**: The compiler translates relative `.md` and `.markdown` paths to `.html` in distribution artifacts. In secure builds, media references inside `/secure/` contexts are translated to `.enc` payloads with `data-encrypted-media="true"`.
   119	* **Citations & Bibliography**:
   120	  * **Syntax**: Standard Pandoc citations (`[@citekey]` or `@citekey`).
   121	  * **Vault Library**: Auto-discovers any `references.bib`, `library.bib`, or `bibliography.bib` placed anywhere inside `content/`.
   122	  * **Document Overrides**: Notes can define local frontmatter overrides (`bibliography: custom.bib`, `csl: style.csl`, or embedded `references: [...]`).
   123	  * **Selective Scoping**: Pandoc `--citeproc` is engaged only when citations or bibliographies are present, scoping generated references to each document.
   124	  * **Diagnostic Audit**: `kykloi audit` validates all in-text citation keys against discovered libraries and frontmatter references, flagging unanchored citations.
   125	* **Security Boundaries**:
   126	  * Root boundary: Relative paths escaping `content/` (`../`) trigger critical `ContentBoundaryError` violations.
   127	  * Context boundary: Public documents embedding `/secure/` media (or vice-versa) trigger isolation boundary violations and are quarantined from automated link healing.
   128	* **Junk Path & Symlink Filtering**: Automatic exclusion of OS/editor artifacts and external links:
   129	  * Hidden dotfiles and dot-directories (`.*`) are filtered across the entire content tree.
   130	  * PKM, IDE, and VCS directories (`.obsidian/`, `.logseq/`, `logseq/`, `.zettlr/`, `.trash/`, `.git/`, `.vscode/`, `.idea/`).
   131	  * OS metadata and editor artifacts (`.DS_Store`, `Thumbs.db`, `desktop.ini`, `.ztr-directory`).
   132	  * Symlink suppression: Both file and directory symlinks are strictly bypassed to prevent directory escapes and circular traversal loops.
   133	
   134	---
   135	
   136	## 4. Prerequisites & Runtime Hydration Model
   137	
   138	### 4.1 System Requirements
   139	
   140	1. **Python**: Version `>= 3.10` (tested through `3.14`). Pure standard-library implementation with zero external package dependencies (`dependencies = []`).
   141	2. **Pandoc**: Version `>= 3.11` (tested through `3.14`, compiled against pandoc AST v1.23+).
   142	
   143	### 4.2 Runtime Resolution Hierarchy
   144	
   145	Kykloi employs a dual-stage, zero-install hydration model for both **Python** (bootstrapped by `launch.sh` / `launch.bat`) and **Pandoc** (orchestrated by `kykloi.tools.pandoc`):
   146	
   147	1. **Host Probing**:
   148	   * **Python**: Probes system `$PATH`, versioned binaries (`python3.10`–`python3.14`), Homebrew (`/opt/homebrew`), MacPorts (`/opt/local`), POSIX trees (`/usr/local`), Windows `py -3`, and `%LOCALAPPDATA%`.
   149	   * **Pandoc**: Probes system `$PATH`, Homebrew, MacPorts, `/usr/local/bin`, and Windows `Program Files\Pandoc`. Binary version is checked against `MIN_PANDOC_VERSION` (`>= 3.11`).
   150	   * If a compliant host executable is discovered, it is used directly.

````


**Tool Call: Read file `previous-project-readme.md` (lines 230-320)**
Status: Completed

````wyrdgewin/previous-project-readme.md
   230	## 6. Command-Line Invocation Reference
   231	
   232	Kykloi exposes a unified CLI architecture accessible directly via the `kykloi` executable command, `python3 -m kykloi`, `python3 -m kykloi.cli`, or through root shell wrappers (`./launch.sh`, `launch.bat`).
   233	
   234	### 6.1 Root Launchers (`launch.sh` / `launch.bat`)
   235	
   236	Shell wrappers performing host probing, fallback hydration, and process delegation:
   237	
   238	```sh
   239	# POSIX (Linux / macOS)
   240	./launch.sh [LAUNCHER_FLAGS] [PASSTHROUGH_ARGS...]
   241	
   242	# Windows
   243	launch.bat [LAUNCHER_FLAGS] [PASSTHROUGH_ARGS...]
   244	```
   245	
   246	* **Launcher Flags**:
   247	  * `--force-fallback`: Bypasses host system Python probing; forces hydration and execution of bundled portable standalone Python runtime.
   248	* **Passthrough**: Any additional arguments, subcommands, or flags are forwarded directly to `kykloi`.
   249	
   250	---
   251	
   252	### 6.2 Top-Level Flags & Interactive Mode
   253	
   254	When invoked without a subcommand:
   255	
   256	```sh
   257	kykloi [OPTIONS]
   258	```
   259	
   260	* **Interactive TTY Mode**: When connected to an interactive terminal, launches a background static preview server (automatically hunting for an open port across 15 candidate ports starting at `--port`), recovers any uncommitted mutation journals, and enters the interactive TUI menu loop.
   261	* **Non-Interactive Mode**: When executed non-interactively (e.g., scripted or redirected stdin without a subcommand), prints usage help and exits with status `0`.
   262	* **Top-Level Discovery & Action Flags**:
   263	  * `--list-pipelines`: Lists all discovered and registered publishing pipelines (e.g., `html`) and exits.
   264	  * `--fetch-host`: Downloads offline toolchain archives (Python + Pandoc) for the host architecture and exits.
   265	  * `--fetch-all`: Downloads the complete multi-platform offline toolchain archives (~330 MB) and exits.
   266	  * `--fetch-force`: Forces re-download of toolchain archives even if checksums match (can be combined with `--fetch-host` or `--fetch-all`).
   267	  * `--pipeline STR`: Target publishing pipeline slug or `all` (default: `html`).
   268	* **Server & Vault Configuration Flags**:
   269	  * `--host STR`: Bind interface address for HTTP preview server (default: `127.0.0.1`).
   270	  * `--port INT`: Base HTTP port for preview server (default: `8000`). In interactive mode, auto-increments if occupied (up to 15 attempts, through `8014`).
   271	  * `--password STR`: Passphrase for `/secure/` encrypted notes (defaults to `$KYKLOI_ENCRYPT_KEY`).
   272	  * `--src PATH`: Overrides source content directory path (default: `content/`).
   273	  * `--dst PATH`: Overrides distribution output directory path (default: `dist/`).
   274	  * `--db-path PATH`: Overrides SQLite ledger path (default: `src/kykloi/normalize/vault-index.db`).
   275	  * `--config-path PATH`: Overrides JSON site identity configuration path (default: `src/kykloi/config.json`).
   276	  * `--log-file PATH`: Destination path for persistent diagnostic logs.
   277	  * `--verbose`: Enables granular debug telemetry in console output.
   278	
   279	---
   280	
   281	### 6.3 Canonical Subcommands
   282	
   283	Kykloi follows the standard subcommand pattern: `kykloi <command> [OPTIONS]`.
   284	
   285	#### 1. `kykloi build`
   286	
   287	Compiles static site distributions through publishing pipelines. Pre-stages host Pandoc runtime if needed and verifies cryptographic prerequisites before compiling.
   288	
   289	```sh
   290	kykloi build [OPTIONS]
   291	```
   292	
   293	* `--pipeline STR`: Target publishing pipeline slug or `all` (default: `html`).
   294	* `--clean`: Purges output directory and build manifests before recompiling from scratch.
   295	* `--dry-run`: Simulates compilation without writing files or updating the ledger.
   296	* `--password STR`: Passphrase for AES-256-GCM encrypted notes in `/secure/` (defaults to `$KYKLOI_ENCRYPT_KEY`).
   297	* `--src PATH`: Overrides source content directory path (default: `content/`).
   298	* `--dst PATH`: Overrides distribution output directory path (default: `dist/`).
   299	* `--db-path PATH`: Overrides SQLite ledger path (default: `src/kykloi/normalize/vault-index.db`).
   300	* `--config-path PATH`: Overrides JSON site identity configuration path (default: `src/kykloi/config.json`).
   301	* `--workers INT`: Worker process pool size for parallel compilation (default: system CPU count).
   302	* `--verbose`: Enables granular debug telemetry.
   303	* `--log-file PATH`: Destination path for persistent diagnostic logs.
   304	
   305	#### 2. `kykloi serve`
   306	
   307	Runs the local HTTP preview server daemon with RFC 7233 byte-range support in the foreground until interrupted (Ctrl+C).
   308	
   309	```sh
   310	kykloi serve [OPTIONS]
   311	```
   312	
   313	* `--host STR`: Bind interface address (default: `127.0.0.1`).
   314	* `--port INT`: TCP port to bind (default: `8000`). Binds directly to this port in the foreground.
   315	* `--dist PATH` / `--dst PATH`: Distribution output directory to serve (default: `dist/`).
   316	* `--verbose`: Enables granular debug telemetry.
   317	* `--log-file PATH`: Destination path for persistent diagnostic logs.
   318	
   319	#### 3. `kykloi audit`
   320	

````


**Tool Call: Read file `previous-project-readme.md` (lines 320-415)**
Status: Completed

````wyrdgewin/previous-project-readme.md
   320	
   321	Performs non-destructive health analysis of filenames, directory structure, dead relative links, unanchored citations, and security boundaries. Writes full diagnostics to `logs/broken-links.log`.
   322	
   323	```sh
   324	kykloi audit [OPTIONS]
   325	```
   326	
   327	* `--src PATH`: Source content vault directory (default: `content/`).
   328	* `--db-path PATH`: Target SQLite ledger path (default: `src/kykloi/normalize/vault-index.db`).
   329	* **Exit Codes**:
   330	  * `0`: Clean vault (no issues or anomalies detected).
   331	  * `1`: Critical issues detected (security boundary violations, stem collisions, or un-normalized filenames requiring normalization).
   332	  * `2`: Non-critical references requiring author attention detected (broken references/dead links or unanchored citations).
   333	
   334	#### 4. `kykloi normalize`
   335	
   336	Calculates and applies deterministic filename stem normalizations (`YYYYMMDDHHMMSS-slug`), performs in-place link healing across referencing notes, and synchronizes the SQLite ledger.
   337	
   338	```sh
   339	kykloi normalize [OPTIONS]
   340	```
   341	
   342	* `--auto`: Automatically applies calculated disk renames without interactive confirmation prompts. Required in non-interactive/scripted execution environments.
   343	* `--src PATH`: Source content vault directory (default: `content/`).
   344	* `--db-path PATH`: Target SQLite ledger path (default: `src/kykloi/normalize/vault-index.db`).
   345	
   346	#### 5. `kykloi test`
   347	
   348	Executes test suites across unit, integration, and field operational diagnostics.
   349	
   350	```sh
   351	kykloi test [TARGET] [OPTIONS]
   352	```
   353	
   354	* `TARGET`: Optional test scope positional argument: `unit` (default), `integration`, `all`, or `field`.
   355	* `--unit`: Runs modular in-memory unit tests under `tests/unit/`.
   356	* `--integration`: Runs subsystem integration tests under `tests/integration/`.
   357	* `--field`: Runs end-to-end operational field test diagnostics suite in an isolated sandbox, writing reports to `logs/test_YYYYMMDD_HHMMSS_<host>_<platform>.log`.
   358	* `--all`: Runs all modular test suites (unit + integration under `tests/`).
   359	* `--clean`: Automatically cleans ephemeral test sandboxes and runtime caches when running field tests.
   360	* `-k PATTERN` / `--pattern PATTERN`: Test file pattern to match for modular tests (default: `test*.py`).
   361	* `-q` / `--quiet`: Minimal test output (verbosity level 1).
   362	* `-v` / `--verbose`: Verbose test output.
   363	
   364	#### 6. `kykloi backup`
   365	
   366	Creates a deterministic, hardened ZIP archive of `content/` with a companion SHA-256 checksum sidecar.
   367	
   368	```sh
   369	kykloi backup [OPTIONS]
   370	```
   371	
   372	* `--dest PATH`: Target destination directory for automated backup archive. When omitted, launches the interactive backup wizard prompting for destination path (defaulting to `backups/`) and prune preference.
   373	* `--name STR`: Optional explicit filename for archive (default: `kykloi-backup-content-YYYYMMDDTHHMMSSZ.zip`).
   374	* `--prune-old`: Purges older backup archives and sidecars in target destination after creating new backup.
   375	* `--src PATH`: Overrides source content directory (default: `content/`).
   376	
   377	#### 7. `kykloi purge`
   378	
   379	Cleans extracted portable runtime caches and ephemeral sandbox artifacts from system cache/temp directories (`$TEMP/kykloi*` on Windows; `$XDG_CACHE_HOME/kykloi`, `/var/tmp/kykloi`, `/tmp/kykloi` on POSIX).
   380	
   381	```sh
   382	kykloi purge
   383	```
   384	
   385	#### 8. `kykloi info`
   386	
   387	Displays active cryptographic acceleration engine (OpenSSL, CommonCrypto, Windows CNG, or Pure-Python baseline fallback), hardware acceleration execution mode, and active interpreter diagnostics.
   388	
   389	```sh
   390	kykloi info
   391	```
   392	
   393	#### 9. `kykloi config`
   394	
   395	Inspects or updates vault identity metadata in `config.json`.
   396	
   397	```sh
   398	kykloi config [OPTIONS]
   399	```
   400	
   401	* Calling with no arguments displays the active identity configuration (`Title`, `Brand`, `Title Prefix`).
   402	* `--title STR`: Updates `vault_title` in configuration.
   403	* `--brand STR`: Updates `brand_text` (monogram/header label) in configuration.
   404	* `--prefix STR`: Updates `title_prefix` for browser document tabs in configuration.
   405	* `--config-path PATH`: Overrides JSON configuration path (default: `src/kykloi/config.json`).
   406	
   407	#### 10. `kykloi new`
   408	
   409	Interactive wizard to scaffold a new archival note with slugified stem, valid EDTF date (`date_edtf`), duplicate stem collision verification, and standard frontmatter.
   410	
   411	```sh
   412	kykloi new [OPTIONS]
   413	```
   414	
   415	* `--src PATH`: Source content vault directory (default: `content/`).

````


**Tool Call: Read file `previous-project-readme.md` (lines 465-505)**
Status: Completed

```wyrdgewin/previous-project-readme.md
   465	
   466	---
   467	
   468	## 8. Cryptography & Security Model
   469	
   470	* **Cipher Suite**: AES-256-GCM (Authenticated Encryption with Associated Data).
   471	* **Key Derivation (KDF)**: PBKDF2-HMAC-SHA256:
   472	  * 100,000 iterations.
   473	  * 16-byte random salt generated per-file via `os.urandom(16)`.
   474	  * 256-bit (32-byte) derived key.
   475	* **Payload Structures**:
   476	  * **Text & HTML Notes**: `salt(16) + iv(12) + ciphertext(N) + tag(16)` encoded to Base64 and embedded within an inline `<script id="kykloi-encrypted-payload" type="application/json">` block.
   477	  * **Binary Media Files (`.enc`)**: Raw binary envelope layout `salt(16) + iv(12) + ciphertext(N) + tag(16)` written directly to disk.
   478	* **Client-Side Decryption (`decrypt.js`)**:
   479	  * Handled entirely client-side via the browser WebCrypto API (`window.crypto.subtle`). Passphrases are never written to disk, cached in `localStorage`, or transmitted to any server.
   480	  * Encrypted binary media (`<img>` elements with `.enc` extensions or `data-encrypted-media="true"`) are fetched asynchronously, decrypted into memory blobs, and hydrated via `URL.createObjectURL()`.
   481	  * Formula rendering: Automatically re-triggers KaTeX typesetting (`renderDecryptedMath`) across decrypted document nodes.
   482	* **Metadata vs. Content Boundary**:
   483	  * Unencrypted: Note title, slug, EDTF date, and keyword tags (indexed in client-side SQLite `search.db` to maintain full instant searchability).
   484	  * Encrypted: Document body HTML, embedded code blocks, and sensitive binary media assets located within `/secure/`.
   485	* **Hardware Acceleration Cascade (3 Tiers)**:
   486	  * **Tier 1 (Native OS C-ABI via `ctypes`)**:
   487	    1. macOS: Apple `CommonCrypto` (`libSystem.dylib` / NEON / AES-NI); falls back to Safe OpenSSL EVP (Homebrew / MacPorts / `sys.prefix`).
   488	    2. Windows: Windows Cryptography API: Next Generation (`bcrypt.dll` CNG / AES-NI).
   489	    3. POSIX (Linux): System OpenSSL EVP (`libcrypto.so.3` / `libcrypto.so.1.1` / AES-NI / NEON).
   490	  * **Tier 2 (Compiled Site Packages)**:
   491	    4. Python `cryptography` (OpenSSL C-extension).
   492	    5. Python `pycryptodome` (Hardware-accelerated C-extensions).
   493	  * **Tier 3 (Zero-Dependency Fallback Baseline)**:
   494	    6. Pure-Python AES-GCM engine (~1 MB/s throughput; emits warning).
   495	  * *Verification*: Every engine is dynamically verified at startup against official NIST Known Answer Tests (KAT) vectors before being activated.
   496	* **Threat Model Limitations**: Protects confidentiality of static distribution artifacts at rest. Does not protect against side-channel/cache-timing attacks, compromised client endpoints, or nation-state adversaries.
   497	
   498	---
   499	
   500	## 9. Embedded HTTP Server Specifications
   501	
   502	* **Daemon Implementation**: Multi-threaded HTTP daemon (`socketserver.ThreadingMixIn`, `http.server.BaseHTTPRequestHandler`) with address reuse enabled (`allow_reuse_address = True`). Protocol version: `HTTP/1.1`; server identity: `KykloiServer/0.7.0`.
   503	* **Socket Binding**:
   504	  * `kykloi serve`: Binds directly in the foreground to `--host` and `--port` (default: `127.0.0.1:8000`).
   505	  * Interactive TTY Mode (`start_background_server`): Starting at `--port`, sequentially probes up to 15 candidate ports (`8000` through `8014`) if occupied.

```


**Tool Call: Read file `assets/js/decrypt.js` (lines 1-60)**
Status: Completed

```wyrdgewin/assets/js/decrypt.js
     1	document.addEventListener("DOMContentLoaded", () => {
     2	  const form = document.getElementById("kykloi-decrypt-form");
     3	  if (!form) return;
     4	
     5	  const passwordInput = document.getElementById("kykloi-password");
     6	  const submitButton = form.querySelector('button[type="submit"]');
     7	  const errorMsg = document.getElementById("kykloi-decrypt-error");
     8	  const lockContainer = document.getElementById("kykloi-lock-container");
     9	  const contentContainer = document.getElementById("kykloi-decrypted-content");
    10	  const payloadEl = document.getElementById("kykloi-encrypted-payload");
    11	
    12	  if (!payloadEl) return;
    13	
    14	  if (
    15	    typeof window.crypto === "undefined" ||
    16	    typeof window.crypto.subtle === "undefined"
    17	  ) {
    18	    console.error(
    19	      "[Kykloi] WebCrypto API is unavailable in this browsing context."
    20	    );
    21	    if (errorMsg) {
    22	      errorMsg.textContent =
    23	        "Decryption unavailable: WebCrypto is disabled by your browser in this context.";
    24	      errorMsg.style.display = "block";
    25	    }
    26	    if (passwordInput) passwordInput.disabled = true;
    27	    if (submitButton) submitButton.disabled = true;
    28	    return;
    29	  }
    30	
    31	  function renderDecryptedMath(container) {
    32	    if (typeof window.katex === "undefined") {
    33	      return;
    34	    }
    35	
    36	    const mathElements = container.querySelectorAll(".math");
    37	    for (let i = 0; i < mathElements.length; i++) {
    38	      const el = mathElements[i];
    39	      let tex = el.textContent.trim();
    40	
    41	      if (tex.startsWith("\\(") && tex.endsWith("\\)")) {
    42	        tex = tex.slice(2, -2).trim();
    43	      } else if (tex.startsWith("\\[") && tex.endsWith("\\]")) {
    44	        tex = tex.slice(2, -2).trim();
    45	      } else if (tex.startsWith("$$") && tex.endsWith("$$")) {
    46	        tex = tex.slice(2, -2).trim();
    47	      } else if (tex.startsWith("$") && tex.endsWith("$")) {
    48	        tex = tex.slice(1, -1).trim();
    49	      }
    50	
    51	      const isDisplay =
    52	        el.classList.contains("display") ||
    53	        el.classList.contains("math-display") ||
    54	        el.tagName === "DIV";
    55	
    56	      try {
    57	        window.katex.render(tex, el, {
    58	          displayMode: isDisplay,
    59	          throwOnError: false,
    60	          fleqn: false,

```


**Tool Call: Read file `assets/js/decrypt.js` (lines 61-120)**
Status: Completed

```wyrdgewin/assets/js/decrypt.js
    61	        });
    62	      } catch (kErr) {
    63	        console.error("[Kykloi KaTeX Error]:", kErr);
    64	      }
    65	    }
    66	  }
    67	
    68	  function base64ToUint8Array(b64) {
    69	    const binaryString = atob(b64);
    70	    const len = binaryString.length;
    71	    const bytes = new Uint8Array(len);
    72	
    73	    for (let i = 0; i < len; i++) {
    74	      bytes[i] = binaryString.charCodeAt(i);
    75	    }
    76	    return bytes;
    77	  }
    78	
    79	  async function deriveAesKey(password, salt) {
    80	    const encoder = new TextEncoder();
    81	    const keyMaterial = await window.crypto.subtle.importKey(
    82	      "raw",
    83	      encoder.encode(password),
    84	      { name: "PBKDF2" },
    85	      false,
    86	      ["deriveKey"]
    87	    );
    88	
    89	    return await window.crypto.subtle.deriveKey(
    90	      {
    91	        name: "PBKDF2",
    92	        salt: salt,
    93	        iterations: 100000,
    94	        hash: "SHA-256",
    95	      },
    96	      keyMaterial,
    97	      { name: "AES-GCM", length: 256 },
    98	      false,
    99	      ["decrypt"]
   100	    );
   101	  }
   102	
   103	  async function decryptEnvelope(password, rawText) {
   104	    let base64Payload = rawText.trim();
   105	    if (base64Payload.startsWith('"') && base64Payload.endsWith('"')) {
   106	      try {
   107	        base64Payload = JSON.parse(base64Payload);
   108	      } catch (e) {
   109	        console.warn("[Kykloi] JSON parse fallback used:", e);
   110	      }
   111	    }
   112	
   113	    const bytes = base64ToUint8Array(base64Payload);
   114	    if (bytes.length < 28) {
   115	      throw new Error("Payload too short to contain Salt + IV headers.");
   116	    }
   117	
   118	    const salt = bytes.subarray(0, 16);
   119	    const iv = bytes.subarray(16, 28);
   120	    const ciphertext = bytes.subarray(28);

```


**Tool Call: Search files for regex `fingerprint`**
Status: Completed

No matches found

**Tool Call: Search files for regex `passphrase`**
Status: Completed

file:///Users/bonju/dev/wyrdgewin/previous-project-readme.md#L173:183

```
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
```


file:///Users/bonju/dev/wyrdgewin/previous-project-readme.md#L206:208

```
* `[1] Set / Update Secure Passphrase`: Prompts for passphrase held strictly in volatile session memory (and `$KYKLOI_ENCRYPT_KEY`, never persisted to disk) for `/secure/` client-side encryption.
* `[2] Clear Passphrase`: Purges the active encryption key from session memory and environment.
* `[3] Cryptography Acceleration Status`: Displays active AES-GCM engine, execution mode (hardware accelerated vs. baseline fallback), C-ABI bindings, active interpreter, and hardware acceleration status (AES-NI / NEON).
```


file:///Users/bonju/dev/wyrdgewin/previous-project-readme.md#L222:223

```
* `[2] Build Site (Incremental)`: Auto-applies normalization and link healing, runs vault audit, prompts if broken links remain, prompts for `/secure/` passphrase if encrypted content exists, and compiles modified files while managing server backpressure (503 while compiling).
* `[3] Purge & Rebuild Site (Complete)`: Purges `dist/` and build manifests, rebuilding all assets and documents from scratch.
```


file:///Users/bonju/dev/wyrdgewin/previous-project-readme.md#L269:279

```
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
```


file:///Users/bonju/dev/wyrdgewin/previous-project-readme.md#L296:297

```
* `--password STR`: Passphrase for AES-256-GCM encrypted notes in `/secure/` (defaults to `$KYKLOI_ENCRYPT_KEY`).
* `--src PATH`: Overrides source content directory path (default: `content/`).
```


file:///Users/bonju/dev/wyrdgewin/previous-project-readme.md#L451:461

```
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
```


file:///Users/bonju/dev/wyrdgewin/previous-project-readme.md#L478:482

```
* **Client-Side Decryption (`decrypt.js`)**:
  * Handled entirely client-side via the browser WebCrypto API (`window.crypto.subtle`). Passphrases are never written to disk, cached in `localStorage`, or transmitted to any server.
  * Encrypted binary media (`<img>` elements with `.enc` extensions or `data-encrypted-media="true"`) are fetched asynchronously, decrypted into memory blobs, and hydrated via `URL.createObjectURL()`.
  * Formula rendering: Automatically re-triggers KaTeX typesetting (`renderDecryptedMath`) across decrypted document nodes.
* **Metadata vs. Content Boundary**:
```


**Tool Call: Read file `assets/templates/pandoc-template.html` (lines 1-50)**
Status: Completed

```wyrdgewin/assets/templates/pandoc-template.html
     1	<!doctype html>
     2	<html
     3	    data-theme="light"
     4	    xmlns="http://www.w3.org/1999/xhtml"
     5	    $if(lang)$
     6	    lang="$lang$"
     7	    xml:lang="$lang$"
     8	    $endif$$if(dir)$
     9	    dir="$dir$"
    10	    $endif$
    11	>
    12	    <head>
    13	        <meta charset="utf-8" />
    14	        <meta name="generator" content="pandoc" />
    15	        <meta
    16	            name="viewport"
    17	            content="width=device-width, initial-scale=1.0, user-scalable=yes"
    18	        />
    19	
    20	        $for(author-meta)$
    21	        <meta name="author" content="$author-meta$" />
    22	        $endfor$ $if(date-meta)$
    23	        <meta name="dcterms.date" content="$date-meta$" />
    24	        $endif$ $if(keywords)$
    25	        <meta
    26	            name="keywords"
    27	            content="$for(keywords)$$keywords$$sep$, $endfor$"
    28	        />
    29	        $endif$ $if(description-meta)$
    30	        <meta name="description" content="$description-meta$" />
    31	        $endif$
    32	
    33	        <title>$if(title-prefix)$$title-prefix$ – $endif$$pagetitle$</title>
    34	
    35	        <link
    36	            rel="icon"
    37	            type="image/x-icon"
    38	            href="$relative_root$favicon.ico"
    39	        />
    40	        <link
    41	            rel="icon"
    42	            type="image/svg+xml"
    43	            href="$relative_root$favicon.svg"
    44	        />
    45	        <link
    46	            rel="icon"
    47	            type="image/png"
    48	            sizes="96x96"
    49	            href="$relative_root$favicon-96x96.png"
    50	        />

```


**Tool Call: Read file `assets/templates/pandoc-template.html` (lines 51-120)**
Status: Completed

```wyrdgewin/assets/templates/pandoc-template.html
    51	        <link
    52	            rel="apple-touch-icon"
    53	            href="$relative_root$apple-touch-icon.png"
    54	        />
    55	        <link rel="manifest" href="$relative_root$site.webmanifest" />
    56	
    57	        $for(css)$
    58	        <link rel="stylesheet" href="$css$" />
    59	        $endfor$
    60	
    61	        $if(encrypted)$
    62	        <script src="$relative_root$assets/js/decrypt.js" defer></script>
    63	        $endif$
    64	
    65	        $for(header-includes)$ $header-includes$ $endfor$
    66	        $if(math)$
    67	        $math$
    68	        <script defer src="$relative_root$assets/katex/contrib/mhchem.min.js"></script>
    69	        $endif$
    70	    </head>
    71	
    72	    <body data-relative-root="$relative_root$">
    73	        <header class="container site_header">
    74	            <nav>
    75	                <ul>
    76	                    <li>
    77	                        <span class="brand_text">
    78	                            <a
    79	                                href="$relative_root$index.html"
    80	                                style="text-decoration: none"
    81	                                >$if(brand_text)$$brand_text$$else$Kykloi$endif$</a
    82	                            >
    83	                        </span>
    84	                    </li>
    85	                </ul>
    86	                <ul>
    87	                    <!--
    88	                    <li>
    89	                        <a href="$relative_root$index.html" data-tooltip="Home">
    90	                            <svg
    91	                                xmlns="http://www.w3.org/2000/svg"
    92	                                width="24"
    93	                                height="24"
    94	                                viewBox="0 0 24 24"
    95	                                fill="none"
    96	                                stroke="currentColor"
    97	                                stroke-width="2"
    98	                                stroke-linecap="round"
    99	                                stroke-linejoin="round"
   100	                                class="lucide lucide-house-icon lucide-house"
   101	                            >
   102	                                <path
   103	                                    d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8"
   104	                                />
   105	                                <path
   106	                                    d="M3 10a2 2 0 0 1 .709-1.528l7-6a2 2 0 0 1 2.582 0l7 6A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"
   107	                                />
   108	                            </svg>
   109	                        </a>
   110	                    </li>
   111	                    -->
   112	                    <li>
   113	                        <a
   114	                            href="$relative_root$index.html?focus=1"
   115	                            data-tooltip="Search Notes"
   116	                        >
   117	                            <svg
   118	                                xmlns="http://www.w3.org/2000/svg"
   119	                                width="24"
   120	                                height="24"

```


**Tool Call: Read file `assets/templates/pandoc-template.html` (lines 121-170)**
Status: Completed

```wyrdgewin/assets/templates/pandoc-template.html
   121	                                viewBox="0 0 24 24"
   122	                                fill="none"
   123	                                stroke="currentColor"
   124	                                stroke-width="2"
   125	                                stroke-linecap="round"
   126	                                stroke-linejoin="round"
   127	                                class="lucide lucide-search-icon lucide-search"
   128	                            >
   129	                                <path d="m21 21-4.34-4.34" />
   130	                                <circle cx="11" cy="11" r="8" />
   131	                            </svg>
   132	                        </a>
   133	                    </li>
   134	                </ul>
   135	            </nav>
   136	            <hr />
   137	
   138	            $for(include-before)$ $include-before$ $endfor$
   139	        </header>
   140	
   141	        <main>
   142	            <div class="container">
   143	                $if(encrypted)$
   144	                <div id="kykloi-decrypted-content" style="display: none;"></div>
   145	
   146	                <div id="kykloi-lock-container">
   147	                    <article>
   148	                        <header><strong>Protected Payload</strong></header>
   149	                        <p style="color: var(--pico-muted-color); font-size: 0.9rem;">
   150	                            The contents of this document are encrypted. Enter the passphrase to decrypt.
   151	                        </p>
   152	                        <form id="kykloi-decrypt-form" autocomplete="off" onsubmit="return false;">
   153	                            <fieldset role="group">
   154	                                <input
   155	                                    type="password"
   156	                                    id="kykloi-password"
   157	                                    name="kykloi_passphrase"
   158	                                    placeholder="Enter passphrase..."
   159	                                    autocomplete="one-time-code"
   160	                                    autocorrect="off"
   161	                                    autocapitalize="off"
   162	                                    spellcheck="false"
   163	                                    data-1p-ignore="true"
   164	                                    data-bwignore="true"
   165	                                    data-lpignore="true"
   166	                                    required
   167	                                    autofocus
   168	                                />
   169	                                <button type="submit">Unlock</button>
   170	                            </fieldset>

```


**Tool Call: Read file `assets/lua/translate-links.lua` (lines 1-50)**
Status: Completed

```wyrdgewin/assets/lua/translate-links.lua
     1	local is_secure = os.getenv("KYKLOI_SECURE_BUILD") == "1"
     2	
     3	local function is_external(url)
     4	  return url:match("^%a+://") ~= nil or url:match("^//") ~= nil or url:match("^mailto:") ~= nil
     5	end
     6	
     7	function Link(el)
     8	  -- Bypass external protocols and pure in-page anchors immediately
     9	  if is_external(el.target) or el.target:sub(1, 1) == "#" or el.target:sub(1, 1) == "?" then
    10	    return el
    11	  end
    12	
    13	  local path, separator, suffix = el.target:match("^([^#?]+)([#?])(.*)$")
    14	  if not path then
    15	    path = el.target
    16	    separator = ""
    17	    suffix = ""
    18	  end
    19	
    20	  -- If path component is empty, it is an in-page query or fragment
    21	  if path == "" then
    22	    return el
    23	  end
    24	
    25	  local ext = path:match("%.([a-zA-Z0-9]+)$")
    26	  if ext then
    27	    local lower_ext = ext:lower()
    28	    if lower_ext == "md" or lower_ext == "markdown" then
    29	      path = path:sub(1, -#ext - 2) .. ".html"
    30	      el.target = path .. separator .. suffix
    31	    end
    32	  end
    33	
    34	  return el
    35	end
    36	
    37	function Image(el)
    38	  if not is_secure or is_external(el.src) or el.src:match("^data:") then
    39	    return el
    40	  end
    41	
    42	  local path, separator, suffix = el.src:match("^([^#?]+)([#?])(.*)$")
    43	  if not path then
    44	    path = el.src
    45	    separator = ""
    46	    suffix = ""
    47	  end
    48	
    49	  if not path:match("%.enc$") then
    50	    path = path .. ".enc"

```


## Assistant

### 1. Review of What You Have Done So Far

#### A. Cryptography (`internal/crypto/aesgcm.go`)
Your implementation in `aesgcm.go` is remarkably clean and strategically well-aligned with your stated goals:
* **Zero External Dependencies**: By implementing PBKDF2-HMAC-SHA256 directly on top of Go's `crypto/hmac` and `crypto/sha256`, you have eliminated the need for `golang.org/x/crypto/pbkdf2` as well as Python’s sprawling 3-tier cascade (CommonCrypto / CNG / OpenSSL C-ABI / pure-Python fallback).
* **Hardware Acceleration by Default**: Go’s standard library `crypto/aes` and `crypto/cipher` automatically use AES-NI on x86-64 and ARMv8 Cryptography Extensions (NEON) on ARM64 under the hood with zero configuration or dynamic linking.
* **WebCrypto Compatibility**: The envelope structure:
  $$\text{salt (16 bytes)} + \text{IV (12 bytes)} + \text{ciphertext} + \text{tag (16 bytes)}$$
  and the Base64 encoding for payloads match `assets/js/decrypt.js` line-for-line (`bytes.subarray(0, 16)`, `bytes.subarray(16, 28)`, and `bytes.subarray(28)`).
* **Atomic File Writes**: `EncryptBinaryFile` using a temporary file and atomic `os.Rename` prevents partial writes or corrupted files if interrupted.

**Recommendations for `aesgcm.go`:**
1. **PBKDF2 Conformance Vector**: In `aesgcm_test.go`, add a Known Answer Test (KAT) against RFC 6070 / NIST vectors for PBKDF2-HMAC-SHA256 to ensure that any future refactoring cannot accidentally drift from RFC 8018 / WebCrypto standards.
2. **Negative Tests**: Add tests verifying authentication failure on tampered payloads, truncated envelopes, and wrong passwords.

---

### 2. Immediate Reorganization: Assets & Embedding

Currently, `assets/embed.go` is an empty file (which produces a compiler diagnostic: `expected ';', found 'EOF'`), and the files in `assets/` are dumped flatly across several top-level directories:
```text
assets/
  ├── css/
  ├── fonts/
  ├── js/
  ├── katex/
  ├── lua/
  ├── ssg-assets/
  ├── templates/
  └── embed.go  <-- (currently empty)
```

In the static site generator, you have three distinct categories of assets:
1. **Templates**: Pandoc HTML templates and metadata configs (`pandoc-template.html`, `html-config.yaml`).
2. **Filters**: Pandoc Lua filters (`translate-links.lua`).
3. **Web Runtime**: Assets that need to be copied into the compiled static site (`dist/`):
   * Root files: `index.html` (the client search landing page), `favicon.ico`, `site.webmanifest`, app icons.
   * Static assets: `css/`, `js/` (`decrypt.js`, `sqlite3.wasm`, `search_worker.js`), `fonts/`, and `katex/`.

#### Recommended Asset Layout
```text
assets/
├── embed.go
├── templates/
│   ├── pandoc-template.html
│   ├── html-config.yaml
│   └── about.md
├── filters/
│   └── translate-links.lua          (renamed from lua/)
└── web/
    ├── root/                        (renamed from ssg-assets/)
    │   ├── index.html
    │   ├── favicon.ico
    │   ├── favicon.svg
    │   └── site.webmanifest
    └── static/
        ├── css/
        ├── fonts/
        ├── js/
        └── katex/
```

#### Fixing `assets/embed.go`
With this layout, Go's standard library `embed` package makes exposing all assets trivial and type-safe:

```go
package assets

import (
	"embed"
	"io/fs"
)

//go:embed templates/* filters/* web/*
var Content embed.FS

// WebRoot returns the filesystem subtree for dist root files (index.html, favicons).
func WebRoot() (fs.FS, error) {
	return fs.Sub(Content, "web/root")
}

// WebStatic returns the filesystem subtree for /assets/ (css, js, katex, fonts).
func WebStatic() (fs.FS, error) {
	return fs.Sub(Content, "web/static")
}
```

---

### 3. Answers to Your Questions in `initial notes.md`

#### Q1: Where should unit testing be stored, and how does it work in Go?
* **Location**: In Go, unit tests live **directly alongside the source code** they test. For example, `internal/crypto/aesgcm_test.go` sits right next to `internal/crypto/aesgcm.go`. Integration tests spanning multiple packages can live under a top-level `tests/` directory if needed, but 90%+ of Go testing is package-internal unit tests.
* **Workflow**: Run `go test ./...` from the repository root. No test frameworks (like pytest) or virtual environments are needed.
* **Idiom**: Go standard practice uses **table-driven tests** with standard `t.Run()`:
  ```go
  func TestDeriveKey(t *testing.T) {
      tests := []struct {
          name     string
          password string
          salt     []byte
          iter     int
          wantHex  string
      }{ ... }
      for _, tt := range tests {
          t.Run(tt.name, func(t *testing.T) { ... })
      }
  }
  ```

#### Q2: How will I ensure a static Pandoc version is available in the host cache?
* **Lookup Sequence**:
  1. Check CLI flag `--pandoc-path` or environment variable `KYKLOI_PANDOC_PATH`.
  2. Check `os.UserCacheDir()` + `/kykloi/bin/pandoc` (or equivalent).
  3. Check system `$PATH` via `exec.LookPath("pandoc")`.
  4. Run `pandoc --version`, parse semver, and verify it meets `3.1.11`–`3.14`.
* If missing and a network connection is available, a small downloader (`internal/toolchain`) can download the pre-compiled platform binary from your pinned GitHub release tarball into the cache directory. If air-gapped, the override flag/env var points directly to the flash drive.

#### Q3: Does Go handle SQLite in its standard library? How to ensure archival durability?
* **Standard Library**: Go’s `database/sql` provides only the generic interface; it does not include an SQLite driver engine.
* **Archival & Cross-Compilation Solution**: Avoid `mattn/go-sqlite3` (which requires CGo and a local C compiler like gcc/clang, complicating cross-compilation). Instead, use:
  ```text
  modernc.org/sqlite
  ```
  This is a 100% pure Go SQLite implementation (transpiled from official SQLite C source with full FTS5 support). It compiles on any OS/architecture without CGo.
* **Permanent Archival Durability (Zero Internet Dependency)**:
  Run:
  ```sh
  go mod vendor
  ```
  This creates a `vendor/` directory containing the exact source code of every third-party dependency. With vendoring, your repository can be compiled completely offline decades in the future using only a standard Go compiler (`go build -mod=vendor`).

---

### 4. CLI Simplification Strategy (Dropping the TUI)

The old Python application had an interactive TUI control plane, background port scanners, journal recovery loops, and dozens of flags. 

For the Go rewrite, you can reduce the CLI interface to **6 focused subcommands**:

| Subcommand | Purpose | Key Responsibilities |
| :--- | :--- | :--- |
| `kykloi build` | Site generation | Scans vault, updates ledger, runs Pandoc, builds client `search.db` (FTS5), encrypts `/secure/`, outputs `dist/`. |
| `kykloi serve` | Preview server | Native `net/http` file server serving `dist/` with auto-port fallback and range requests. |
| `kykloi audit` | Health & integrity | Checks broken relative links, dead media references, unanchored citations, stem format. |
| `kykloi normalize` | File sanitization | Renames files to `YYYYMMDDHHMMSS-slug.ext` and heals relative links in-place. |
| `kykloi backup` | Cold archival storage | Deterministic ZIP archive of `content/` with SHA-256 sidecar. |
| `kykloi new` | Note scaffolding | Generates new note with timestamp UID, slug, and YAML frontmatter. |

---

### 5. Recommended Investment Roadmap

To build momentum logically without circular dependencies:

```mermaid
flowchart TD
    A[Phase 1: internal/vault] --> B[Phase 2: internal/graph & audit]
    B --> C[Phase 3: internal/normalize]
    A --> D[Phase 4: internal/pipeline SSG]
    D --> E[Phase 5: internal/server & backup]
```

1. **Phase 1: `internal/vault` (Vault Discovery & Parsing)**
   * **Why first**: Everything depends on understanding notes.
   * Directory walker filtering junk files (`.DS_Store`, `.git`, `.obsidian`, symlinks).
   * YAML frontmatter parser (extracting `title`, `date_edtf`, `keywords`, `bibliography`).
   * Slug generation and validation (`YYYYMMDDHHMMSS-title.md`).

2. **Phase 2: `internal/graph` and `kykloi audit`**
   * Extract relative Markdown links, media references (`![](...)`), and citations (`[@key]`).
   * Check for broken targets and cross-boundary leaks (public notes linking directly to private `/secure/` media).
   * Gives you a working CLI command (`kykloi audit`) early in development.

3. **Phase 3: `internal/normalize` (Link Healing)**
   * In-place Markdown rewriter when a target note stem changes.

4. **Phase 4: `internal/pipeline` (Pandoc SSG & `search.db`)**
   * Pandoc execution using embedded Lua filters and HTML templates.
   * Build the SQLite FTS5 `search.db` from note metadata and content for the WASM search worker.
   * Wire in `internal/crypto` to encrypt `/secure/*.md` into JSON script tags and `/secure/media/*` into `.enc` files.

5. **Phase 5: `internal/server` & `internal/backup`**
   * Native standard-library HTTP server with range support (`http.FileServer(http.Dir("dist"))`).
   * Deterministic ZIP creator via `archive/zip` and `crypto/sha256`.

---

### Summary of First Concrete Steps

1. **Clean up `assets/embed.go`** so the package compiles cleanly.
2. **Reorganize `assets/`** into `templates/`, `filters/`, and `web/` (`root/` + `static/`).
3. **Begin work in `internal/vault/`** (scanner and frontmatter parser), where the domain logic begins.

<thinking>

</thinking>
