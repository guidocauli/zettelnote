# zettelnote

TUI Zettelkasten per il terminale — browser a due pannelli, editor markdown con syntax highlighting, backlinks navigabili, ricerca istantanea e rendering glamour.

**Autore:** Guido Cauli &lt;guido.cauli@gmail.com&gt;

## Funzionalità

- **Due pannelli** — browser note a sinistra, editor/anteprima a destra (stile IDE)
- **Wiki-link** `[[Nota]]` e `[[Nota|Testo]]` risolti automaticamente
- **Backlinks** navigabili con `]`/`[` e jump con Invio
- **Scroll viewport** nel pannello destro con indicatore percentuale e riga corrente
- **Ricerca fzf-like** con `/` — filtra per titolo
- **Syntax highlighting** nel pannello destro (heading, bold, italic, code, tag, wiki-link)
- **Modalità edit** con numeri di riga, selezione, copia/incolla, highlighting markdown
- **Filesystem watcher** — rileva modifiche esterne e aggiorna l'indice in tempo reale
- **Palette Catppuccin Mocha** per tutti gli stili
- **Cross-platform** — Linux (amd64/arm64), macOS (amd64/arm64), Windows (amd64)

## Requisiti

- Go 1.21+
- Terminale con supporto True Color (per la palette Catppuccin)

## Installazione rapida

```bash
git clone https://github.com/guidocauli/zettelnote.git
cd zettelnote
bash build.sh 0.5.4
bash install.sh          # installa in ~/.local/bin/
```

## Uso

```bash
zettelnote                    # usa la directory corrente
zettelnote ~/my-notes         # usa una directory specifica
zettelnote -dir /path/notes   # flag esplicito
ZETTEL_NOTES_DIR=~/notes zettelnote  # variabile d'ambiente
```

### Tasti

| Tasto | Azione |
|-------|--------|
| `j`/`k` o `↑`/`↓` | Naviga note nel browser |
| `→` | Entra nel pannello destro (view focused) |
| `←` | Torna al browser (o riapre ricerca se filtro attivo) |
| `j`/`k`/`↑`/`↓` | Scroll nel pannello destro (quando view focused) |
| `e` | Entra in modalità edit |
| `Ctrl+S` | Salva la nota |
| `Esc` | Annulla edit / esce da view focused |
| `]`/`[` | Scorri backlinks |
| `Enter` | Salta alla nota collegata |
| `n` | Nuova nota |
| `r` | Rinomina nota |
| `/` | Ricerca (fzf-like) |
| `Tab` | Toggle fullscreen editor |
| `Ctrl+Y`/`Ctrl+V` | Copia/incolla (in edit mode) |
| `q` | Esci |

## Struttura del progetto

```
zettelnote/
├── main.go              # Entry point
├── build.sh             # Build cross-platform
├── install.sh           # Installer con rilevamento piattaforma
├── zettel/
│   ├── tui.go           # Model bubbletea principale (pannelli, tasti, status bar)
│   ├── editor.go        # EditorView (view/edit, scroll, backlinks, cache render)
│   ├── browser.go       # Pannello sinistro (filtro, selezione)
│   ├── buffer.go        # EditBuffer custom (textarea con highlighting)
│   ├── renderer.go      # Wrapper glamour per rendering markdown
│   ├── styles.go        # Palette Catppuccin Mocha + stili lipgloss
│   ├── md_highlight.go  # Syntax highlighting regex-based per edit mode
│   ├── index.go         # Indice note con backlinks e risoluzione wiki-link
│   ├── loader.go        # Caricamento note da filesystem
│   ├── persistence.go   # CRUD note su disco
│   ├── config.go        # Configurazione (flag, env, file YAML)
│   ├── watcher.go       # Filesystem watcher con fsnotify
│   ├── parser/
│   │   └── parser.go    # Parsing markdown → Note (titolo, tag, wiki-link)
│   └── types/
│       └── types.go     # Tipi: Note, Link, ResolvedLink
└── dist/                # Binari compilati (generato da build.sh)
```

## Build manuale

```bash
# Tutte le piattaforme
bash build.sh 0.5.4

# Solo linux/amd64
CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=0.5.4" -o zettelnote .
```

## Licenza

MIT — vedi [LICENSE](LICENSE)