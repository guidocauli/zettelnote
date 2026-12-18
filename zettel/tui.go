// Package zettel — TUI a due pannelli con bubbletea.
package zettel

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/guidocauli/zettelnote/zettel/types"
)

// Stili dalla palette Catppuccin Mocha (styles.go).
var (
	titleStyle    = BrowserTitleStyle
	selectedStyle = BrowserSelectedStyle
	normalStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorText))
	sepStyle      = BrowserSeparatorStyle
	searchBarSty  = lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color(ColorYellow))
	statusStyle   = StatusStyle
)

// Model è il modello bubbletea principale.
type Model struct {
	Config       *Config
	Loader       *NoteLoader
	Browser      *Browser
	Editor       *EditorView
	Index        *NoteIndex
	Persistence  *Persistence
	Watcher      *Watcher
	Search       string
	Mode         string // "normal" | "edit" | "new" | "rename"
	Width        int
	Height       int
	LastErr      error
	SearchActive bool
	StatusMsg    string
	PromptActive bool   // prompt inline per nuova nota / rinomina
	PromptText   string // testo digitato nel prompt
	PromptLabel  string // es. "Nuova nota: " o "Rinomina in: "
	Fullscreen   bool   // editor a schermo intero (toggle con tab)
	ViewFocused  bool   // focus sul pannello destro (view mode): frecce scrollano il documento
}

// ── Calcolo dimensioni pannelli ──

// panelWidth restituisce la larghezza del pannello sinistro (40%, o 0 in fullscreen).
func (m *Model) panelWidth() int {
	if m.Fullscreen {
		return 0
	}
	return m.Width * 2 / 5
}

// panelRightWidth restituisce la larghezza del pannello destro.
// In fullscreen occupa tutto lo schermo; altrimenti totale - sinistro - 1.
func (m *Model) panelRightWidth() int {
	if m.Fullscreen {
		return m.Width
	}
	return m.Width - m.panelWidth() - 1
}

// panelHeight restituisce l'altezza disponibile per i pannelli.
// Totale - 1 (status bar in basso).
func (m *Model) panelHeight() int {
	return m.Height - 1
}

// browserListHeight restituisce quante righe di note stanno nel pannello sinistro.
// Totale - header (1) - separatore (1) - search bar (0 o 1).
func (m *Model) browserListHeight() int {
	h := m.panelHeight() - 2 // header + separatore
	if m.SearchActive || m.Search != "" {
		h-- // search bar
	}
	if h < 1 {
		h = 1
	}
	return h
}

// NewModel crea il modello TUI.
func NewModel(cfg *Config) *Model {
	loader, err := NewNoteLoader(cfg.NotesDir)
	if err != nil {
		loader = &NoteLoader{
			Index: NewNoteIndex(),
			Root:  cfg.NotesDir,
		}
	}
	idx := loader.Index
	notes := idx.GetAllNotes()

	m := &Model{
		Config:       cfg,
		Loader:       loader,
		Index:        idx,
		Persistence:  NewPersistence(cfg.NotesDir),
		Browser:      NewBrowser(notes),
		Mode:         "normal",
		SearchActive: false,
	}
	m.updateEditor()
	return m
}

func (m *Model) updateEditor() {
	if note := m.Browser.Current(); note != nil {
		// Preserva l'edit state se è la stessa nota.
		if m.Editor != nil && m.Editor.Note != nil && m.Editor.Note.ID == note.ID && m.Editor.Editing {
			return
		}
		m.Editor = NewEditorView(note, m.Index)
		if m.Width > 0 {
			m.Editor.SetRenderWidth(m.panelRightWidth())
		}
		// Resetta scroll quando si cambia nota.
		m.Editor.ViewScrollOffset = 0
	}
}

// countRenderedLines restituisce il numero di righe renderizzate usando la cache.
func (m *Model) countRenderedLines() int {
	if m.Editor == nil || m.Editor.Note == nil {
		return 0
	}
	return m.Editor.TotalRenderedLines()
}

// Init implementa tea.Model.
func (m *Model) Init() tea.Cmd { return nil }

// Update gestisce i messaggi.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// --- Prompt mode (nuova nota / rinomina) ---
		if m.PromptActive {
			switch msg.String() {
			case "esc":
				m.PromptActive = false
				m.PromptText = ""
				m.Mode = "normal"
				m.StatusMsg = "Annullato"
			case "enter":
				m.PromptActive = false
				title := strings.TrimSpace(m.PromptText)
				m.PromptText = ""
				if title != "" {
					if m.Mode == "new" {
						return m.createNewNote(title)
					} else if m.Mode == "rename" {
						return m.renameCurrentNote(title)
					}
				} else {
					// Titolo vuoto: annulla e torna a normal.
					m.Mode = "normal"
					m.StatusMsg = "Annullato"
				}
			case "backspace":
				if len(m.PromptText) > 0 {
					runes := []rune(m.PromptText)
					m.PromptText = string(runes[:len(runes)-1])
				}
			default:
				if len(msg.String()) == 1 {
					m.PromptText += msg.String()
				}
			}
			return m, nil
		}

		// --- Search mode (filtro fzf-like) ---
		if m.SearchActive {
			switch msg.String() {
			case "esc":
				m.SearchActive = false
				m.Search = ""
				m.Browser.Filter("")
				m.updateEditor()
			case "enter":
				m.SearchActive = false
				// Salta alla prima nota filtrata se la selezione è fuori dai risultati.
				if len(m.Browser.FilteredNotes) > 0 {
					if m.Browser.Selected >= len(m.Browser.FilteredNotes) {
						m.Browser.Selected = 0
					}
					m.updateEditor()
				}
			case "backspace":
				if len(m.Search) > 0 {
					m.Search = m.Search[:len(m.Search)-1]
				}
				m.Browser.Filter(m.Search)
			default:
				if len(msg.String()) == 1 {
					m.Search += msg.String()
					m.Browser.Filter(m.Search)
				}
			}
			return m, nil
		}

		// --- Edit mode: tutti i tasti vanno alla textarea tranne i comandi ---
		if m.Mode == "edit" {
			switch msg.String() {
			case "ctrl+s":
				return m.saveCurrentNote()
			case "ctrl+y":
				// Copia selezione nella clipboard.
				if m.Editor != nil && m.Editor.Buffer != nil {
					if err := m.Editor.Buffer.CopySelection(); err != nil {
						m.StatusMsg = "Clipboard non disponibile"
					} else {
						m.StatusMsg = "Copiato nella clipboard"
					}
				}
				return m, nil
			case "ctrl+v":
				// Incolla dalla clipboard.
				if m.Editor != nil && m.Editor.Buffer != nil {
					cmd := m.Editor.Buffer.PasteFromClipboard()
					return m, cmd
				}
				return m, nil
			case "tab":
				// Toggle fullscreen anche in edit mode.
				m.Fullscreen = !m.Fullscreen
				if m.Editor != nil {
					m.Editor.SetRenderWidth(m.panelRightWidth())
				}
				if m.Editor != nil && m.Editor.Buffer != nil {
					m.Editor.Buffer.Resize(m.panelRightWidth(), m.panelHeight()-6)
				}
				return m, nil
			case "esc":
				if m.Editor != nil {
					m.Editor.StopEditing()
				}
				m.Mode = "normal"
				m.StatusMsg = "Modifica annullata (non salvata)"
				return m, nil
			default:
				var cmd tea.Cmd
				if m.Editor != nil {
					cmd = m.Editor.Update(msg)
				}
				return m, cmd
			}
		}

		// --- Normal mode ---
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "j", "down":
			if m.ViewFocused {
				// Scroll giù nel documento, fermati quando l'ultima riga è a fondo.
				if m.Editor != nil {
					total := m.countRenderedLines()
					maxOff := total - m.Editor.ViewMaxLines
					if maxOff < 0 {
						maxOff = 0
					}
					if m.Editor.ViewScrollOffset < maxOff {
						m.Editor.ViewScrollOffset++
					}
				}
			} else {
				m.Browser.SelectNext()
				m.updateEditor()
				m.StatusMsg = ""
			}
		case "k", "up":
			if m.ViewFocused {
				// Scroll su nel documento.
				if m.Editor != nil && m.Editor.ViewScrollOffset > 0 {
					m.Editor.ViewScrollOffset--
				}
			} else {
				m.Browser.SelectPrev()
				m.updateEditor()
				m.StatusMsg = ""
			}

		case "right":
			// Passa al view focused: frecce scrollano il documento nel pannello destro.
			if !m.ViewFocused && m.Editor != nil && m.Editor.Note != nil {
				m.ViewFocused = true
				m.Editor.ViewScrollOffset = 0
				// Assicura che ViewMaxLines sia valorizzato per lo scroll.
				m.Editor.ViewMaxLines = m.panelHeight() - 4
				if m.Editor.ViewMaxLines < 3 {
					m.Editor.ViewMaxLines = 3
				}
				m.StatusMsg = "→ View (← torna al browser)"
			}
		case "left":
			if m.ViewFocused {
				// Torna dal view focused al browser.
				m.ViewFocused = false
				m.StatusMsg = ""
			} else if m.Search != "" {
				// Con filtro attivo: riapri la ricerca nel campo.
				m.SearchActive = true
				m.StatusMsg = ""
			}

		case "/":
			m.SearchActive = true
			m.Search = ""
		case "e":
			if m.Editor != nil && m.Editor.Note != nil {
				cmd := m.Editor.StartEditing(m.panelRightWidth(), m.panelHeight()-4)
				m.Mode = "edit"
				m.StatusMsg = ""
				return m, cmd
			}
		case "]":
			if m.Editor != nil {
				m.Editor.SelectNextBacklink()
			}
		case "[":
			if m.Editor != nil {
				m.Editor.SelectPrevBacklink()
			}
		case "enter":
			if m.Editor != nil {
				target := m.Editor.SelectedBacklink()
				if target != nil {
					m.jumpToNote(target)
				}
			}
		case "n":
			m.Mode = "new"
			m.PromptActive = true
			m.PromptText = ""
			m.PromptLabel = "Nuova nota: "
			m.StatusMsg = ""
		case "r":
			if m.Browser.Current() != nil {
				m.Mode = "rename"
				m.PromptActive = true
				m.PromptText = m.Browser.Current().Title
				m.PromptLabel = "Rinomina in: "
				m.StatusMsg = ""
			}
		case "tab":
			m.Fullscreen = !m.Fullscreen
			if m.Editor != nil {
				m.Editor.SetRenderWidth(m.panelRightWidth())
			}
			if m.Mode == "edit" && m.Editor != nil && m.Editor.Buffer != nil {
				m.Editor.Buffer.Resize(m.panelRightWidth(), m.panelHeight()-6)
			}
		}

	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		if m.Editor != nil {
			m.Editor.SetRenderWidth(m.panelRightWidth())
			// Aggiorna ViewMaxLines: altezza pannello - header nota (2) - backlinks spazio.
			m.Editor.ViewMaxLines = m.panelHeight() - 4
			if m.Editor.ViewMaxLines < 3 {
				m.Editor.ViewMaxLines = 3
			}
		}
		if m.Mode == "edit" && m.Editor != nil && m.Editor.Buffer != nil {
			m.Editor.Buffer.Resize(m.panelRightWidth(), m.panelHeight()-6)
		}

	case tea.MouseMsg:
		return m.handleMouse(msg)

	case NotesChangedMsg:
		if err := m.Loader.Reload(); err != nil {
			m.LastErr = err
			m.StatusMsg = "Watcher: errore reload"
			return m, nil
		}
		notes := m.Index.GetAllNotes()
		selectedID := ""
		if m.Browser.Current() != nil {
			selectedID = m.Browser.Current().ID
		}

		// Preserva il filtro attivo prima di ricostruire il browser.
		activeFilter := m.Search
		wasSearching := m.SearchActive

		m.Browser = NewBrowser(notes)
		if activeFilter != "" {
			m.Browser.Filter(activeFilter)
		}

		if selectedID != "" {
			for i, n := range m.Browser.FilteredNotes {
				if n.ID == selectedID {
					m.Browser.Selected = i
					break
				}
			}
		}
		m.updateEditor()
		m.StatusMsg = "Aggiornato (watcher)"
		_ = wasSearching // SearchActive resta invariato
	}
	return m, nil
}

// handleMouse gestisce gli eventi del mouse: click nel browser per selezionare note,
// scroll con la rotellina, click nel textarea per posizionare il cursore.
func (m *Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	leftW := m.panelWidth()

	// Click sinistro nel pannello sinistro (browser): seleziona la nota.
	if msg.Button == tea.MouseButtonLeft && msg.Action == tea.MouseActionPress {
		if !m.Fullscreen && msg.X < leftW {
			// Calcola quale nota è stata cliccata.
			// Header occupa 2 righe (+1 se search attiva).
			headerLines := 2
			if m.SearchActive || m.Search != "" {
				headerLines++
			}
			listY := msg.Y - headerLines
			if listY >= 0 {
				// Ogni nota occupa esattamente 1 riga (solo titolo).
				// Considera lo scrollTop attuale del viewport.
				listH := m.browserListHeight()
				sel := m.Browser.Selected
				scrollTop := 0
				if sel >= listH {
					scrollTop = sel - listH + 1
				}
				noteIdx := scrollTop + listY
				notes := m.Browser.FilteredNotes
				if noteIdx < len(notes) {
					m.Browser.Selected = noteIdx
					m.updateEditor()
					m.StatusMsg = ""
				}
			}
			return m, nil
		}

		// Click nel pannello destro in edit mode: posiziona cursore nel textarea.
		if m.Mode == "edit" && m.Editor != nil && m.Editor.Buffer != nil {
			// Delega il mouse event alla textarea.
			var cmd tea.Cmd
			m.Editor.Buffer.TA, cmd = m.Editor.Buffer.TA.Update(msg)
			return m, cmd
		}
	}

	// Scroll con la rotellina nel browser.
	if tea.MouseEvent(msg).IsWheel() && !m.Fullscreen {
		listH := m.browserListHeight()
		if msg.Button == tea.MouseButtonWheelDown {
			// Scrolla in giù: seleziona la prossima.
			if m.Browser.Selected < len(m.Browser.FilteredNotes)-1 {
				m.Browser.SelectNext()
				m.updateEditor()
			}
		} else if msg.Button == tea.MouseButtonWheelUp {
			if m.Browser.Selected > 0 {
				m.Browser.SelectPrev()
				m.updateEditor()
			}
		}
		_ = listH
		return m, nil
	}

	return m, nil
}

// saveCurrentNote salva la nota corrente su disco e ricarica l'indice.
func (m *Model) saveCurrentNote() (tea.Model, tea.Cmd) {
	if m.Editor == nil || m.Editor.Note == nil {
		return m, nil
	}

	note := m.Editor.Note
	note.Content = m.Editor.Buffer.Value()

	err := m.Persistence.SaveNote(note)
	if err != nil {
		m.LastErr = err
		m.StatusMsg = fmt.Sprintf("Errore salvataggio: %v", err)
		return m, nil
	}

	if err := m.Loader.Reload(); err != nil {
		m.LastErr = err
		m.StatusMsg = fmt.Sprintf("Errore reload: %v", err)
		return m, nil
	}

	notes := m.Index.GetAllNotes()
	selectedID := note.ID
	m.Browser = NewBrowser(notes)
	for i, n := range m.Browser.Notes {
		if n.ID == selectedID {
			m.Browser.Selected = i
			break
		}
	}
	m.Browser.FilteredNotes = m.Browser.Notes

	m.Editor.StopEditing()
	m.Mode = "normal"
	m.LastErr = nil
	m.StatusMsg = "Salvato ✓"

	return m, nil
}

// createNewNote crea una nuova nota con il titolo dato, ricarica l'indice e
// seleziona la nuova nota.
func (m *Model) createNewNote(title string) (tea.Model, tea.Cmd) {
	note, err := m.Persistence.CreateNote(title)
	if err != nil {
		m.LastErr = err
		m.StatusMsg = fmt.Sprintf("Errore creazione: %v", err)
		m.Mode = "normal"
		return m, nil
	}

	if err := m.Loader.Reload(); err != nil {
		m.LastErr = err
		m.StatusMsg = fmt.Sprintf("Errore reload: %v", err)
		m.Mode = "normal"
		return m, nil
	}

	// Seleziona la nuova nota nel browser.
	notes := m.Index.GetAllNotes()
	m.Browser = NewBrowser(notes)
	for i, n := range m.Browser.Notes {
		if n.ID == note.ID {
			m.Browser.Selected = i
			break
		}
	}
	m.Browser.FilteredNotes = m.Browser.Notes
	m.updateEditor()
	m.Mode = "normal"
	m.LastErr = nil
	m.StatusMsg = "Creata: " + title

	return m, nil
}

// renameCurrentNote rinomina la nota corrente (file su disco + indice).
func (m *Model) renameCurrentNote(newTitle string) (tea.Model, tea.Cmd) {
	if m.Browser.Current() == nil {
		m.Mode = "normal"
		return m, nil
	}

	oldNote := m.Browser.Current()
	oldPath := oldNote.Path

	// Slug del nuovo titolo per il nome file.
	newSlug := slugify(newTitle)
	newPath := newSlug + ".md"

	if oldPath == newPath {
		m.Mode = "normal"
		m.StatusMsg = "Nessuna modifica"
		return m, nil
	}

	if err := m.Persistence.RenameNote(oldPath, newPath); err != nil {
		m.LastErr = err
		m.StatusMsg = fmt.Sprintf("Errore rinomina: %v", err)
		m.Mode = "normal"
		return m, nil
	}

	// Aggiorna il contenuto del file: sostituisci il titolo nell'heading.
	data, err := m.Persistence.LoadNote(newPath)
	if err == nil {
		content := string(data)
		// Sostituisci il primo heading con il nuovo titolo.
		oldContent := fmt.Sprintf("# %s", oldNote.Title)
		newContent := fmt.Sprintf("# %s", newTitle)
		content = strings.Replace(content, oldContent, newContent, 1)
		if err := m.Persistence.SaveNoteContent(newPath, []byte(content)); err != nil {
			m.LastErr = err
			m.StatusMsg = fmt.Sprintf("Errore aggiornamento contenuto: %v", err)
		}
	}

	if err := m.Loader.Reload(); err != nil {
		m.LastErr = err
		m.StatusMsg = fmt.Sprintf("Errore reload: %v", err)
		m.Mode = "normal"
		return m, nil
	}

	// Seleziona la nota rinominata.
	notes := m.Index.GetAllNotes()
	m.Browser = NewBrowser(notes)
	for i, n := range m.Browser.Notes {
		if n.ID == newSlug {
			m.Browser.Selected = i
			break
		}
	}
	m.Browser.FilteredNotes = m.Browser.Notes
	m.updateEditor()
	m.Mode = "normal"
	m.LastErr = nil
	m.StatusMsg = fmt.Sprintf("Rinominata → %s", newTitle)

	return m, nil
}

// jumpToNote sposta il browser e l'editor sulla nota target.
// Prima cerca in FilteredNotes (indice coerente con Browser.Selected).
// Se non trovata, deseleziona il filtro e cerca in Notes.
func (m *Model) jumpToNote(target *types.Note) {
	if target == nil {
		return
	}

	// Prima tentativ: cerca in FilteredNotes (Selected indica FilteredNotes).
	for i, n := range m.Browser.FilteredNotes {
		if n.ID == target.ID {
			m.Browser.Selected = i
			m.Editor = NewEditorView(n, m.Index)
			if m.Width > 0 {
				m.Editor.SetRenderWidth(m.panelRightWidth())
			}
			m.StatusMsg = "→ " + n.Title
			return
		}
	}

	// Fallback: la nota non è nel filtro attivo. Deseleziona il filtro
	// e cerca in Notes, dove l'indice di Selected è coerente.
	if m.Search != "" || m.SearchActive {
		m.Search = ""
		m.SearchActive = false
		m.Browser.Filter("")
		for i, n := range m.Browser.Notes {
			if n.ID == target.ID {
				m.Browser.Selected = i
				m.Editor = NewEditorView(n, m.Index)
				if m.Width > 0 {
					m.Editor.SetRenderWidth(m.panelRightWidth())
				}
				m.StatusMsg = "→ " + n.Title + " (filtro disattivato)"
				return
			}
		}
	}
}

// ── View ──

// truncateRune tronca s a max rune, aggiungendo "…" se troncato.
func truncateRune(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max-1]) + "…"
}

// View renderizza i due pannelli con scroll viewport nel browser.
func (m *Model) View() string {
	if m.Width == 0 {
		return "Caricamento..."
	}

	leftW := m.panelWidth()
	panelH := m.panelHeight()
	listH := m.browserListHeight()

	// ── Pannello sinistro: header fisso + lista scrollabile ──
	var leftContent string
	if !m.Fullscreen {
		// Header fisso — tronca il testo PRIMA di applicare lo stile ANSI.
		focusMark := ""
		if m.ViewFocused {
			focusMark = " ○" // browser non focusato
		}
		headerText := fmt.Sprintf(" Note (%d)%s", len(m.Browser.FilteredNotes), focusMark)
		var header strings.Builder
		header.WriteString(titleStyle.Render(truncateRune(headerText, leftW)))
		header.WriteString("\n")
		header.WriteString(sepStyle.Render(strings.Repeat("─", leftW)))
		header.WriteString("\n")

		showSearch := m.SearchActive || m.Search != ""
		if showSearch {
			cursor := ""
			if m.SearchActive {
				cursor = "█"
			}
			searchText := "/" + m.Search + cursor
			header.WriteString(searchBarSty.Render(truncateRune(searchText, leftW)))
			header.WriteString("\n")
		}

		// Lista note scrollabile.
		notes := m.Browser.FilteredNotes
		sel := m.Browser.Selected
		scrollTop := 0
		if sel >= listH {
			scrollTop = sel - listH + 1
		}

		maxTitleW := leftW - 3 // prefisso "▸ " (2) + 1 per ellissi
		if maxTitleW < 4 {
			maxTitleW = 4
		}

		var list strings.Builder
		for i := scrollTop; i < len(notes) && i < scrollTop+listH; i++ {
			prefix := "  "
			style := normalStyle
			if i == sel {
				prefix = "▸ "
				style = selectedStyle
			}
			// Tronca titolo + prefisso a leftW PRIMA dello stile.
			title := truncateRune(notes[i].Title, maxTitleW)
			line := truncateRune(prefix+title, leftW)
			list.WriteString(style.Render(line))
			list.WriteString("\n")
		}

		// Padding: se la lista è più corta di listH, riempie con righe vuote.
		visibleCount := scrollTop + listH
		if visibleCount > len(notes) {
			visibleCount = len(notes)
		}
		gap := listH - visibleCount
		for i := 0; i < gap; i++ {
			list.WriteString(strings.Repeat(" ", leftW) + "\n")
		}

		// Costruisci il pannello sinistro completo.
		leftContent = header.String() + list.String()
	}

	// ── Pannello destro: editor ──
	var right strings.Builder
	if m.Editor != nil {
		right.WriteString(m.Editor.View())
	} else if len(m.Browser.Notes) == 0 {
		// Directory vuota: mostra un benvenuto utile.
		welcome := lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorOverlay)).
			Italic(true).
			Render("Nessuna nota in questa directory.\n\n" +
				"Premi " + lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorLavender)).Render("n") + " per creare la prima nota.")
		right.WriteString("\n  " + welcome)
	} else {
		right.WriteString("Nessuna nota selezionata.")
	}

	// ── Barra di stato ──
	var statusBar string
	if m.PromptActive {
		promptCursor := "█"
		statusBar = searchBarSty.Render(m.PromptLabel + m.PromptText + promptCursor)
	} else if m.Mode == "edit" {
		statusBar = statusStyle.Render(" -- EDIT -- ctrl+s: salva | ctrl+y: copia | ctrl+v: incolla | tab: fullscreen | esc: annulla ")
	} else if m.ViewFocused {
		// Calcola percentuale di scroll per l'indicatore a destra.
		pctStr := ""
		if m.Editor != nil && m.Editor.ViewMaxLines > 0 {
			totalLines := m.countRenderedLines()
			if totalLines > m.Editor.ViewMaxLines {
				offset := m.Editor.ViewScrollOffset
				if offset >= totalLines {
					offset = totalLines - m.Editor.ViewMaxLines
				}
				end := offset + m.Editor.ViewMaxLines
				if end > totalLines {
					end = totalLines
				}
				pct := (end * 100) / totalLines
				pctStr = fmt.Sprintf(" %3d%% (%d/%d) ", pct, end, totalLines)
			} else {
				pctStr = " 100% "
			}
		}
		leftText := " ← VIEW — j/k: scroll | ← browser | e: edit | q: esci "
		// Costruisci la riga: sinistra + padding + percentuale a destra.
		totalW := m.Width
		leftLen := lipgloss.Width(leftText)
		rightLen := lipgloss.Width(pctStr)
		padding := totalW - leftLen - rightLen
		if padding < 0 {
			padding = 0
		}
		statusBar = statusStyle.Render(leftText+strings.Repeat(" ", padding)+pctStr)
	} else if m.StatusMsg != "" {
		statusBar = statusStyle.Render(" " + m.StatusMsg + " ")
	} else {
		fsLabel := ""
		if m.Fullscreen {
			fsLabel = " [FULLSCREEN] "
		}
		statusBar = statusStyle.Render(" j/k: nota | →: view doc | ]/[ : bl | invio: salta | e: edit | n: nuova | r: rinomina | /: cerca | tab: fullscreen | q: esci " + fsLabel)
	}

	// ── Layout ──
	rightStr := right.String()
	var panels string

	if m.Fullscreen {
		// Fullscreen: solo il pannello destro a tutta larghezza.
		panels = rightStr
	} else {
		// Padding ogni riga del sinistro a leftW caratteri visibili, poi join.
		leftLines := strings.Split(strings.TrimRight(leftContent, "\n"), "\n")
		var leftPadded strings.Builder
		for _, line := range leftLines {
			// lipgloss.Width calcola la larghezza visibile ignorando i codici ANSI.
			w := lipgloss.Width(line)
			if w < leftW {
				line += strings.Repeat(" ", leftW-w)
			}
			leftPadded.WriteString(line)
			leftPadded.WriteString("\n")
		}

		separator := lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorOverlay)).
			Render("│")

		panels = lipgloss.JoinHorizontal(lipgloss.Top, leftPadded.String(), separator, rightStr)
	}

	// Tronca o padding verticale al terminale.
	_, panelLines := lipgloss.Size(panels)
	if panelLines > m.Height-1 {
		// Troppo alto: taglia alle righe disponibili.
		allLines := strings.Split(panels, "\n")
		if len(allLines) > m.Height-1 {
			allLines = allLines[:m.Height-1]
		}
		panels = strings.Join(allLines, "\n")
	} else if panelLines < panelH {
		panels += strings.Repeat("\n", panelH-panelLines)
	}

	return panels + "\n" + statusBar
}