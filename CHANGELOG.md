# Changelog — zettelnote

## [0.5.5] - 2026-12-18

### Fixed
- **Directory vuota**: il TUI ora mostra un messaggio di benvenuto nel pannello destro con suggerimento "Premi n per creare la prima nota" invece di "Nessuna nota selezionata."
- **Watcher**: avviato in goroutine separato dopo `tea.NewProgram` per evitare possibili deadlock con `program.Send()` prima che il program sia in ascolto
- **Versione hardcoded**: `main.go` ora riporta `0.5.4` come default (era `0.4.0`)

### Added
- Test unitari per directory vuota (`tui_empty_test.go`): `TestNewModel_EmptyDir`, `TestNewModel_EmptyDir_CanCreateNote`, `TestNewModel_EmptyDir_ViewNoPanic`, `TestNewModel_NonExistentDir`

## [0.5.4] - 2026-12-13

### Fixed
- **Scroll lag**: cache del markdown renderizzato — glamour gira una sola volta per nota+larghezza invece di 3 volte perkeypress
- **Percentuale scroll**: ora riferita all'ultima riga visibile (`end`) invece della prima

### Added
- `EditorView.RenderedLines()` e `TotalRenderedLines()` con cache invalidata su cambio nota/resize
- Test unitari per la cache (`editor_cache_test.go`)

## [0.5.3] - 2026-12-13

### Changed
- Indicatore percentuale e conteggio righe nella status bar e nel viewport riferiti all'ultima riga visibile

## [0.5.2] - 2026-12-13

### Added
- Syntax highlighting regex-based nel pannello editor (`md_highlight.go`)
- Build cross-platform con `build.sh` (linux/amd64, linux/arm64, windows/amd64, darwin/arm64, darwin/amd64)
- Installer `install.sh` con rilevamento piattaforma, backup e verifica

### Changed
- Palette Catppuccin Mocha per tutti gli stili
- Pannello sinistro: solo titoli, niente riga tag

## [0.5.0] - 2026-12-13

### Added
- Interfaccia a due pannelli (browser + editor/anteprima) stile IDE
- Navigazione con frecce, `j`/`k`, `]`/`[` per backlinks
- Barra di ricerca fzf-like con `/`
- Scroll viewport nel pannello destro con indicatore percentuale
- Filesystem watcher con fsnotify e debounce
- Wiki-link `[[Nota]]` e `[[Nota|Testo]]` risolti automaticamente
- Backlinks navigabili con jump
- Modalità edit con numeri di riga, selezione, copia/incolla
- Rendering markdown con glamour
- Configurazione via flag, env `ZETTEL_NOTES_DIR`, file YAML `~/.config/zettel/config.yaml`

## [0.4.0] - 2026-12-12

### Added
- TUI base con bubbletea
- Browser note con filtro
- Editor con textarea custom
- Persistenza su filesystem
- Indice con backlinks