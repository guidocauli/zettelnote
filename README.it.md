# zettelnote

[🇮🇹 Italiano](README.it.md) | [🇬🇧 English](README.en.md)

TUI Zettelkasten per il terminale — browser a due pannelli, editor markdown con syntax highlighting, backlinks navigabili, ricerca istantanea e rendering glamour.

---

## Caratteristiche

- **Due pannelli** — browser note a sinistra, editor/anteprima a destra (stile IDE)
- **Wiki-link** `[[Nota]]` e `[[Nota|Testo]]` risolti automaticamente con backlinks bidirezionali
- **Navigazione backlink** con `]` / `[` e jump alla nota collegata con Invio
- **Scroll viewport** nel pannello destro con indicatore percentuale e riga corrente
- **Ricerca istantanea** stile fzf con `/` — filtra note per titolo in tempo reale
- **Syntax highlighting** nel pannello editor: heading H1-H6, **bold**, *italic*, `code`, ~~strike~~, `#tag`, `[[wiki-link]]`, liste, blockquote, code fence
- **Rendering markdown** con [glamour](https://github.com/charmbracelet/glamour) nel pannello anteprima
- **Modalità edit** con numeri di riga, selezione testo, copia/incolla, cursore visibile
- **Filesystem watcher** — rileva modifiche esterne (anche da altri editor) e aggiorna l'indice in tempo reale
- **Palette Catppuccin Mocha** per tutti gli stili dell'interfaccia
- **Cache del rendering** — il markdown viene renderizzato una sola volta per nota e larghezza, zero lag allo scroll
- **Cross-platform** — Linux (amd64/arm64), macOS (amd64/arm64), Windows (amd64)
- **Configurazione flessibile** — flag CLI, variabile d'ambiente, file YAML

## Requisiti

- **Go** 1.21+ (per compilare dai sorgenti)
- Terminale con supporto **True Color** (24-bit) per la palette Catppuccin Mocha
- **xclip** o **wl-clipboard** per la copia/incolla dalla modalità edit su Linux

## Installazione

### Da sorgenti (tutte le piattaforme)

```bash
git clone https://github.com/guidocauli/zettelnote.git
cd zettelnote
bash build.sh 0.5.4
```

I binari vengono creati in `dist/v0.5.4/`:

| File | Piattaforma |
|------|-------------|
| `zettelnote-linux-amd64` | Linux x86_64 |
| `zettelnote-linux-arm64` | Linux ARM64 (Raspberry Pi, server ARM) |
| `zettelnote-darwin-amd64` | macOS Intel |
| `zettelnote-darwin-arm64` | macOS Apple Silicon (M1/M2/M3/M4) |
| `zettelnote-windows-amd64.exe` | Windows x86_64 |

### Installazione rapida (Linux / macOS)

```bash
# Installa in ~/.local/bin/ (user)
bash install.sh

# Installa in /usr/local/bin/ (di sistema, richiede sudo)
bash install.sh --system

# Installa in una directory personalizzata
bash install.sh --prefix /opt/zettelnote/bin

# Disinstalla
bash install.sh --uninstall
```

Lo script rileva automaticamente la piattaforma e l'architettura, cerca il binario in `dist/v*` e, se non lo trova, compila automaticamente.

### Da binario precompilato

Scarica l'archivio della release da [GitHub Releases](https://github.com/guidocauli/zettelnote/releases), estrai e copia il binario nella tua `PATH`:

```bash
# Linux AMD64
tar xzf zettelnote-linux-amd64.tar.gz
sudo cp zettelnote-linux-amd64 /usr/local/bin/zettelnote

# macOS Apple Silicon
tar xzf zettelnote-darwin-arm64.tar.gz
cp zettelnote-darwin-arm64 ~/.local/bin/zettelnote

# Windows — copia zettelnote-windows-amd64.exe in una cartella nel PATH
```

### Build manuale

```bash
# Singola piattaforma (linux/amd64)
CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=0.5.4" -o zettelnote .

# Tutte le piattaforme
bash build.sh 0.5.4
```

## Uso

```bash
# Usa la directory corrente
zettelnote

# Directory specifica
zettelnote ~/my-notes

# Flag esplicito
zettelnote -dir /path/to/notes

# Variabile d'ambiente
ZETTEL_NOTES_DIR=~/notes zettelnote
```

### Configurazione

zettelnote cerca la configurazione in questo ordine:

1. **Flag CLI**: `-dir /percorso` o percorso posizionale
2. **Variabile d'ambiente**: `ZETTEL_NOTES_DIR`
3. **File di configurazione**: `~/.config/zettel/config.yaml`
4. **Default**: directory corrente (`.`)

Esempio `~/.config/zettel/config.yaml`:

```yaml
dir: ~/Documents/notes
```

### Tasti

| Tasto | Modalità | Azione |
|-------|----------|--------|
| `j` / `↓` | Browser | Nota successiva |
| `k` / `↑` | Browser | Nota precedente |
| `/` | Browser | Attiva ricerca (fzf-like) |
| `→` | Browser | Entra nel pannello destro |
| `←` | Destro | Torna al browser (o riapre ricerca) |
| `j` / `↓` | Destro | Scroll giù |
| `k` / `↑` | Destro | Scroll su |
| `e` | Browser | Entra in modalità edit |
| `Ctrl+S` | Edit | Salva la nota |
| `Esc` | Edit / Destro | Annulla edit / esce dal pannello destro |
| `]` | Browser | Backlink successivo |
| `[` | Browser | Backlink precedente |
| `Enter` | Browser | Salta alla nota collegata |
| `n` | Browser | Nuova nota |
| `r` | Browser | Rinomina nota |
| `Tab` | Browser | Toggle fullscreen editor |
| `Ctrl+Y` | Edit | Copia selezione |
| `Ctrl+V` | Edit | Incolla |
| `q` | Browser | Esci |

## Struttura del progetto

```
zettelnote/
├── main.go                  # Entry point
├── build.sh                 # Build cross-platform
├── install.sh               # Installer con rilevamento piattaforma
├── go.mod                   # Module github.com/guidocauli/zettelnote
├── zettel/
│   ├── tui.go               # Model bubbletea (pannelli, tasti, status bar)
│   ├── editor.go            # EditorView (view/edit, scroll, backlinks, cache)
│   ├── browser.go           # Pannello sinistro (filtro, selezione)
│   ├── buffer.go            # EditBuffer custom (textarea + highlighting)
│   ├── renderer.go          # Wrapper glamour per rendering markdown
│   ├── styles.go            # Palette Catppuccin Mocha + stili lipgloss
│   ├── md_highlight.go      # Syntax highlighting regex per edit mode
│   ├── index.go             # Indice note, backlinks, risoluzione wiki-link
│   ├── loader.go            # Caricamento note da filesystem
│   ├── persistence.go       # CRUD note su disco (crea, rinomina, cancella)
│   ├── config.go            # Configurazione (flag, env, YAML)
│   ├── watcher.go           # Filesystem watcher con fsnotify + debounce
│   ├── parser/
│   │   └── parser.go        # Parsing markdown → Note (titolo, tag, wiki-link)
│   ├── types/
│   │   └── types.go         # Tipi: Note, Link, ResolvedLink
│   └── test_data/           # Note di esempio per i test
└── dist/                    # Binari compilati (generato da build.sh)
```

## Test

```bash
go test ./... -count=1 -v
```

## Dipendenze

- [bubbletea](https://github.com/charmbracelet/bubbletea) — framework TUI
- [bubbles](https://github.com/charmbracelet/bubbles) — componenti TUI (textarea, viewport)
- [lipgloss](https://github.com/charmbracelet/lipgloss) — styling
- [glamour](https://github.com/charmbracelet/glamour) — rendering markdown nel terminale
- [fsnotify](https://github.com/fsnotify/fsnotify) — watcher filesystem
- [clipboard](https://github.com/atotto/clipboard) — copia/incolla

## Licenza

GPL-3.0 — vedi [LICENSE](LICENSE)

---

**Autore:** Guido Cauli &lt;guido.cauli@gmail.com&gt;