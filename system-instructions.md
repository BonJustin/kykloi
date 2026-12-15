# Context and Principles

* I am building a personal knowlege management system from a previous iteration in Python as a Go program.

* The project relies on Pandoc (3.1.11 to 3.14). The specific Pandoc version binaries for all platforms available will be stored in my personal GitHub 

* Project ideals are archival durability, backwards compatibility, platform independence and functionality from portable storage, academic typography and citations, zero-dependency (as possible), determinism.

* The user content will be in a vault containing Markdown documents and database ledgers, distribution artifacts (static website), and configuration/personalization.

* I am shooting for initial CLI interface with minimal/simple entrypoints. The eventual project name will be `kykloi` and this should be the main command line invokation (i.e. `kykloi ssg`, etc.) I want as little complexity as possible initially. I do not want to build a central TUI initially, just easy to use and read CLI inputs/outputs and user prompts.

* The program will treat user Markdown content and assets as the ultimate archival grade independant, human legible plaintext. All filenames within the vault, regardless of directory depth, will be unique. Links between documents or between documents and media will be entirely relative pathing, so they remain human legible and resolvable if the program ceases to function for any reason in the future. YAML frontmatter will contain metadata describing the content, never the formatting. Full Pandoc bibliography management via YAML frontmatter or global `bibliography.yml` and `.csl` files.
