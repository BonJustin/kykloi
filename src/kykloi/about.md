## Kykloi Introduction

**Kykloi** is a portable, archival personal knowlege management tool that accepts CommonMark Markdown and produces a portable static website using Pandoc and Python. Kykloi is **not** an editor. It is intended to be used with professional text editors (IDEs) such as Zed, VS Code, or Sublime Text. Kykloi is not easy to use, and has a rather steep learning curve. There are much easier-to-use knowlege management tools, such as Zettlr or Obsidian. Be sure to compare and decide what to use based on your individual or organizational needs.

For some personal autobigraphical background and philosophy regarding Kykloi, search for **"Kykloi Relevant Autobiographical"** above.

## So, Why Kykloi?

Kykloi is designed for archival durability, academic typography, portability, and data sovereignity. It can be run from a portable drive and used on Linux one day, MacOS the next, and Windows a week later. Kykloi avoids all vendor/ecosystem lock-in. Your Markdown is treated as a pure archival source, and Kykloi only manages filename normalization and relative link updating. Kykloi tracks and manages files and links using SQLite databases, but uses them to update the Markdown rather than storing the relationships between files internally. Kykloi allows you to produce academic grade static website publishing without plugins, scripting, or customization. It produces a static website interface that includes file-level encryption capacity and title or keyword search in-browser, which can be viewed without an internet connection. The resulting website can be hosted on most free or paid servers (GitHub Pages, Netlify, Cloudflare, or personal server) very easily. Encrypted files are encrypted at rest, and are not digestible to any casual automation process (bots, service providers, etc.). *Kykloi's encryption **only** applies to the static website artifact, not the Mardown content or program itself. This requires drive level encryption if desired.* If you use CommonMark Markdown, your files are as close to immortal as is possible in the digital era, to the best of my knowlege. The static website view of these files produced by Kykloi is also as durable as is I understand websites to be. The programming layer of Kykloi uses **only** Python 3.10+ standard library and Pandoc, and has no package dependencies. I have included capacity to install portable binaries for every platform and architecture that I suspect can support it.

If I cease to work on this project for any reason, your Markdown is completely safe, your website should run for at least a decade or two, and you can find or build another solution with very little friction, as the Markdown is entirely self-reliant.

## Editors

Kykloi **requires** an external editor. I recommend an IDE *(Integrated Development Environement)*, and my preferences is [Zed](https://zed.dev/download). VS Code, Sublime Text, or Neovim should work just as well if you prefer.

Although technically you can use any plaintext editor to edit Markdown documents, (i.e. Notepad, Pages, even MS Word maybe?) I would **highly** recommend an IDE. If you don't have an IDE or can't grab one for any reason, any computer I've ever touched has some way of editing plaintext files. You can usually edit directly from the shell in most cases, though I don't recommend it unless this is your jam.

## Host Computer Requirements

*The only requirements to run Kykloi are **Python** and **Pandoc**.*

Kykloi comes with Pandoc and Python portable binaries available for easy download and use on computers without either, hosted on my GitHub in case the **real** repository paths are changed or deprecated. This will allow Kykloi to run, and will do so automatically via the provided shell scripts (`launch.bat` or `launch.sh`) but Kykloi will not install Python or Pandoc on the host computer. This is easy to do if you want or need, just look it up.
