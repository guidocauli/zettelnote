# zettelnote

[🇮🇹 Italiano](README.it.md) | [🇬🇧 English](README.en.md)

Terminal Zettelkasten TUI — two-panel browser, markdown editor with syntax highlighting, navigable backlinks, instant search and glamour rendering.

---

## Features

- **Two panels** — note browser on the left, editor/preview on the right (IDE-style)
- **Wiki-links** `[[Note]]` and `[[Note|Text]]` automatically resolved with bidirectional backlinks
- **Backlink navigation** with `]` / `[` and jump to linked note with Enter
- **Viewport scrolling** in the right panel with percentage indicator and current line
- **Instant search** fzf-style with `/` — filter notes by title in real time
- **Syntax highlighting** in the editor panel: H1-H6 headings, **bold**, *italic*, `code`, ~~strikethrough~~, `#tags`, `[[wiki-links]]`, lists, blockquotes, code fences
- **Markdown rendering** with [glamour](https://github.com/charmbracelet/glamour) in the preview panel
- **Edit mode** with line numbers, text selection, copy/paste, visible cursor
- **Filesystem watcher** — detects external changes (even from other editors) and updates the index in real time
- **Catppuccin Mocha palette** for all interface styles
- **Render caching** — markdown is rendered once per note and width, zero scroll lag
- **Cross-platform** — Linux (amd64/arm64), macOS (amd64/arm64), Windows (amd64)
- **Flexible configuration** — CLI flags, environment variable, YAML config file

## Requirements

- **Go** 1.21+ (to build from source)
- Terminal with **True Color** (24-bit) support for the Catppuccin Mocha palette
- **xclip** or **wl-clipboard** for clipboard in edit mode on Linux

## Installation

### From source (all platforms)

```bash
git clone https://github.com/guidocauli/zettelnote.git
cd zettelnote
bash build.sh 0.5.4
```

Binaries are created in `dist/v0.5.4/`:

| File | Platform |
|------|----------|
| `zettelnote-linux-amd64` | Linux x86_64 |
| `zettelnote-linux-arm64` | Linux ARM64 (Raspberry Pi, ARM servers) |
| `zettelnote-darwin-amd64` | macOS Intel |
| `zettelnote-darwin-arm64` | macOS Apple Silicon (M1/M2/M3/M4) |
| `zettelnote-windows-amd64.exe` | Windows x86_64 |

### Quick install (Linux / macOS)

```bash
# Install to ~/.local/bin/ (user)
bash install.sh

# Install to /usr/local/bin/ (system-wide, requires sudo)
bash install.sh --system

# Install to a custom directory
bash install.sh --prefix /opt/zettelnote/bin

# Uninstall
bash install.sh --uninstall
```

The script auto-detects platform and architecture, looks for the binary in `dist/v*` and, if not found, compiles automatically.

### From pre-built binary

Download the release archive from [GitHub Releases](https://github.com/guidocauli/zettelnote/releases), extract and copy the binary to your `PATH`:

```bash
# Linux AMD64
tar xzf zettelnote-linux-amd64.tar.gz
sudo cp zettelnote-linux-amd64 /usr/local/bin/zettelnote

# macOS Apple Silicon
tar xzf zettelnote-darwin-arm64.tar.gz
cp zettelnote-darwin-arm64 ~/.local/bin/zettelnote

# Windows — copy zettelnote-windows-amd64.exe to a folder in your PATH
```

### Manual build

```bash
# Single platform (linux/amd64)
CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=0.5.4" -o zettelnote .

# All platforms
bash build.sh 0.5.4
```

## Usage

```bash
# Use the current directory
zettelnote

# Specific directory
zettelnote ~/my-notes

# Explicit flag
zettelnote -dir /path/to/notes

# Environment variable
ZETTEL_NOTES_DIR=~/notes zettelnote
```

### Configuration

zettelnote looks for configuration in this order:

1. **CLI flag**: `-dir /path` or positional argument
2. **Environment variable**: `ZETTEL_NOTES_DIR`
3. **Config file**: `~/.config/zettel/config.yaml`
4. **Default**: current directory (`.`)

Example `~/.config/zettel/config.yaml`:

```yaml
dir: ~/Documents/notes
```

### Key bindings

| Key | Mode | Action |
|-----|------|--------|
| `j` / `↓` | Browser | Next note |
| `k` / `↑` | Browser | Previous note |
| `/` | Browser | Start search (fzf-style) |
| `→` | Browser | Enter right panel |
| `←` | Right panel | Back to browser (or reopen search) |
| `j` / `↓` | Right panel | Scroll down |
| `k` / `↑` | Right panel | Scroll up |
| `e` | Browser | Enter edit mode |
| `Ctrl+S` | Edit | Save note |
| `Esc` | Edit / Right panel | Cancel edit / exit right panel |
| `]` | Browser | Next backlink |
| `[` | Browser | Previous backlink |
| `Enter` | Browser | Jump to linked note |
| `n` | Browser | New note |
| `r` | Browser | Rename note |
| `Tab` | Browser | Toggle fullscreen editor |
| `Ctrl+Y` | Edit | Copy selection |
| `Ctrl+V` | Edit | Paste |
| `q` | Browser | Quit |

## Project structure

```
zettelnote/
├── main.go                  # Entry point
├── build.sh                 # Cross-platform build
├── install.sh               # Installer with platform detection
├── go.mod                   # Module github.com/guidocauli/zettelnote
├── zettel/
│   ├── tui.go               # Bubbletea model (panels, keys, status bar)
│   ├── editor.go            # EditorView (view/edit, scroll, backlinks, cache)
│   ├── browser.go           # Left panel (filter, selection)
│   ├── buffer.go            # Custom EditBuffer (textarea + highlighting)
│   ├── renderer.go          # Glamour wrapper for markdown rendering
│   ├── styles.go            # Catppuccin Mocha palette + lipgloss styles
│   ├── md_highlight.go      # Regex-based syntax highlighting for edit mode
│   ├── index.go             # Note index, backlinks, wiki-link resolution
│   ├── loader.go            # Note loading from filesystem
│   ├── persistence.go       # CRUD operations on disk (create, rename, delete)
│   ├── config.go            # Configuration (flags, env, YAML)
│   ├── watcher.go           # Filesystem watcher with fsnotify + debounce
│   ├── parser/
│   │   └── parser.go        # Markdown parsing → Note (title, tags, wiki-links)
│   ├── types/
│   │   └── types.go         # Types: Note, Link, ResolvedLink
│   └── test_data/           # Sample notes for tests
└── dist/                    # Compiled binaries (generated by build.sh)
```

## Testing

```bash
go test ./... -count=1 -v
```

## Dependencies

- [bubbletea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [bubbles](https://github.com/charmbracelet/bubbles) — TUI components (textarea, viewport)
- [lipgloss](https://github.com/charmbracelet/lipgloss) — styling
- [glamour](https://github.com/charmbracelet/glamour) — markdown rendering in the terminal
- [fsnotify](https://github.com/fsnotify/fsnotify) — filesystem watcher
- [clipboard](https://github.com/atotto/clipboard) — clipboard copy/paste

## License

GPL-3.0 — see [LICENSE](LICENSE)

---

**Author:** Guido Cauli &lt;guido.cauli@gmail.com&gt;