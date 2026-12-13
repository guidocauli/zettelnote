// Package zettel — editor con backlinks navigabili nel pannello destro.
package zettel

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/guidocauli/zettelnote/zettel/types"
)

// Gli stili sono definiti in styles.go (palette Catppuccin Mocha).
// Alias locali per compatibilità col codice esistente.
var (
	backlinkSelStyle = BacklinkSelStyle
	backlinkNormStyle = BacklinkNormStyle
	editorTitleStyle = EditorTitleStyle
	editorSepStyle   = EditorSeparatorStyle
	editorTagStyle   = EditorTagStyle
)

// EditorView gestisce la visualizzazione di una nota e dei suoi backlinks.
// In edit mode mostra una textarea editabile; in view mode mostra il contenuto
// formattato con tag e backlinks navigabili.
type EditorView struct {
	Note      *types.Note
	Index     *NoteIndex
	StatusMsg string
	LastError error

	Editing bool
	Buffer  *EditBuffer

	// Backlink navigation (view mode only).
	Backlinks        []*types.Note // cached backlink list
	BacklinkSelected int           // index into Backlinks, -1 = none

	// Markdown renderer (lazy, cache by width).
	renderer *MarkdownRenderer
	renderW  int // larghezza per cui è stato creato il renderer

	// Cache del markdown renderizzato: evitiamo di chiamare glamour ad ognikeypress.
	renderedLines []string // righe del markdown renderizzato
	renderCacheID string   // ID nota per cui è stata generata la cache
	renderCacheW  int      // larghezza per cui è stata generata la cache

	// Scroll viewport in view mode (quando ViewFocused nel Model).
	ViewScrollOffset int // prima riga visibile del contenuto
	ViewMaxLines     int // righe visibili disponibili (impostato dal Model)
}

// NewEditorView crea una vista editor in modalità lettura.
func NewEditorView(note *types.Note, idx *NoteIndex) *EditorView {
	ev := &EditorView{Note: note, Index: idx, BacklinkSelected: -1}
	ev.refreshBacklinks()
	return ev
}

// refreshBacklinks aggiorna la lista cached di backlinks.
func (e *EditorView) refreshBacklinks() {
	if e.Note == nil || e.Index == nil {
		e.Backlinks = nil
		e.BacklinkSelected = -1
		return
	}
	e.Backlinks = e.Index.GetBacklinks(e.Note.ID)
	if e.BacklinkSelected >= len(e.Backlinks) {
		e.BacklinkSelected = len(e.Backlinks) - 1
	}
}

// StartEditing attiva la modalità modifica con un buffer caricato dalla nota.
func (e *EditorView) StartEditing(width, height int) tea.Cmd {
	content := e.Note.Content
	if e.Buffer != nil {
		content = e.Buffer.Value()
	}
	e.Buffer = NewEditBuffer(content, width, height)
	e.Editing = true
	return e.Buffer.Focus()
}

// StopEditing disattiva la modalità modifica.
func (e *EditorView) StopEditing() {
	if e.Buffer != nil {
		e.Note.Content = e.Buffer.Value()
		e.Buffer.Blur()
	}
	e.Editing = false
}

// Update delega i messaggi alla textarea quando in edit mode.
func (e *EditorView) Update(msg tea.Msg) tea.Cmd {
	if e.Editing && e.Buffer != nil {
		return e.Buffer.Update(msg)
	}
	return nil
}

// SelectNextBacklink scorre al backlink successivo.
func (e *EditorView) SelectNextBacklink() {
	if len(e.Backlinks) == 0 {
		return
	}
	if e.BacklinkSelected < 0 {
		e.BacklinkSelected = 0
	} else if e.BacklinkSelected < len(e.Backlinks)-1 {
		e.BacklinkSelected++
	}
}

// SelectPrevBacklink scorre al backlink precedente.
func (e *EditorView) SelectPrevBacklink() {
	if len(e.Backlinks) == 0 {
		return
	}
	if e.BacklinkSelected > 0 {
		e.BacklinkSelected--
	} else {
		e.BacklinkSelected = len(e.Backlinks) - 1
	}
}

// SelectedBacklink restituisce la nota del backlink selezionato, o nil.
func (e *EditorView) SelectedBacklink() *types.Note {
	if e.BacklinkSelected < 0 || e.BacklinkSelected >= len(e.Backlinks) {
		return nil
	}
	return e.Backlinks[e.BacklinkSelected]
}

// View restituisce la stringa da mostrare nel pannello destro.
func (e *EditorView) View() string {
	if e.Note == nil {
		return "Nessuna nota selezionata."
	}

	if e.Editing && e.Buffer != nil {
		return e.editView()
	}
	return e.viewView()
}

// viewView renderizza la nota in modalità lettura con backlinks navigabili.
// Quando ViewMaxLines > 0, applica lo scroll viewport sul contenuto markdown.
func (e *EditorView) viewView() string {
	var sb strings.Builder

	sepW := e.renderW
	if sepW < 20 {
		sepW = 20
	}

	sb.WriteString(editorTitleStyle.Render(e.Note.Title))
	sb.WriteString("\n")
	sb.WriteString(editorSepStyle.Render(strings.Repeat("─", sepW)))
	sb.WriteString("\n\n")

	if len(e.Note.Tags) > 0 {
		sb.WriteString(editorTagStyle.Render("Tags: "+strings.Join(e.Note.Tags, ", ")))
		sb.WriteString("\n\n")
	}

	// Righe renderizzate (dalla cache, glamour chiamato solo alla prima volta).
	lines := e.RenderedLines()
	total := len(lines)

	// Applica scroll viewport se ViewMaxLines è impostato.
	if e.ViewMaxLines > 0 {
		maxLines := e.ViewMaxLines
		offset := e.ViewScrollOffset

		// Clamp offset.
		if offset >= total {
			offset = total - maxLines
			if offset < 0 {
				offset = 0
			}
		}

		end := offset + maxLines
		if end > total {
			end = total
		}

		var visible strings.Builder
		for i := offset; i < end; i++ {
			visible.WriteString(lines[i])
			visible.WriteString("\n")
		}
		// Indicatore scroll: percentuale e riga riferite all'ultima riga visibile.
		if total > maxLines {
			lastVisible := end // ultima riga visualizzata (1-based would be end, ma end è già il limite)
			pct := (lastVisible * 100) / total
			visible.WriteString(StatusStyle.Render(fmt.Sprintf(" ── %d%% (%d/%d) ──", pct, lastVisible, total)))
			visible.WriteString("\n")
		}
		sb.WriteString(visible.String())
	} else {
		// Nessuno scroll: scrive tutte le righe dalla cache.
		sb.WriteString(strings.Join(lines, "\n"))
	}
	sb.WriteString("\n\n")

	// Backlinks navigabili
	e.refreshBacklinks()
	if len(e.Backlinks) > 0 {
		sb.WriteString("← Backlinks (]/[ scorri, invio salta):\n")
		for i, bl := range e.Backlinks {
			prefix := "  "
			style := backlinkNormStyle
			if i == e.BacklinkSelected {
				prefix = fmt.Sprintf("▸ %d. ", i+1)
				style = backlinkSelStyle
			} else {
				prefix = fmt.Sprintf("  %d. ", i+1)
			}
			sb.WriteString(style.Render(prefix+bl.Title))
			sb.WriteString("\n")
		}
	}

	if e.StatusMsg != "" {
		sb.WriteString("\n")
		sb.WriteString(StatusStyle.Render("["+e.StatusMsg+"]"))
	}
	if e.LastError != nil {
		sb.WriteString("\n")
		sb.WriteString(ErrorStyle.Render("[ERR] "+e.LastError.Error()))
	}

	return sb.String()
}

// SetRenderWidth imposta la larghezza per il rendering markdown.
// Va chiamata quando si conosce la dimensione del pannello destro.
// Invalida la cache renderizzata.
func (e *EditorView) SetRenderWidth(w int) {
	if e.renderW != w {
		e.renderW = w
		e.renderer = nil // forza ricreazione
		e.invalidateRenderCache()
	}
}

// invalidateRenderCache pulisce la cache del markdown renderizzato.
func (e *EditorView) invalidateRenderCache() {
	e.renderedLines = nil
	e.renderCacheID = ""
	e.renderCacheW = 0
}

// RenderedLines restituisce le righe del markdown renderizzato, usando la cache.
// Il rendering glamour viene eseguito solo al primo accesso o dopo invalidazione.
func (e *EditorView) RenderedLines() []string {
	if e.Note == nil {
		return nil
	}
	width := e.renderW
	if width < 20 {
		width = 20
	}
	// Cache hit: stessa nota, stessa larghezza.
	if e.renderedLines != nil && e.renderCacheID == e.Note.ID && e.renderCacheW == width {
		return e.renderedLines
	}
	// Cache miss: renderizza e salva.
	rendered := e.renderMarkdown(width)
	e.renderedLines = strings.Split(rendered, "\n")
	e.renderCacheID = e.Note.ID
	e.renderCacheW = width
	return e.renderedLines
}

// TotalRenderedLines restituisce il numero di righe renderizzate (per la status bar).
func (e *EditorView) TotalRenderedLines() int {
	return len(e.RenderedLines())
}

// renderMarkdown renderizza il contenuto della nota con glamour.
// Se il renderer non è ancora creato o la larghezza è cambiata, lo ricrea.
func (e *EditorView) renderMarkdown(width int) string {
	if e.renderer == nil || e.renderW != width {
		r, err := NewMarkdownRenderer(width)
		if err != nil {
			// Fallback: testo plain con wiki-link convertiti.
			return RenderPlain(e.Note.Content)
		}
		e.renderer = r
		e.renderW = width
	}
	return e.renderer.Render(e.Note.Content, width)
}

// editView renderizza la nota in modalità modifica.
func (e *EditorView) editView() string {
	var sb strings.Builder

	sb.WriteString("✏️  ")
	sb.WriteString(editorTitleStyle.Render(e.Note.Title))
	if e.Buffer != nil && e.Buffer.Dirty {
		sb.WriteString(" ")
		sb.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(ColorYellow)).Render("[modificato]"))
	}
	sb.WriteString("\n")
	sepW := e.renderW
	if sepW < 20 {
		sepW = 20
	}
	sb.WriteString(editorSepStyle.Render(strings.Repeat("─", sepW)))
	sb.WriteString("\n")
	sb.WriteString(e.Buffer.View())

	if e.StatusMsg != "" {
		sb.WriteString("\n")
		sb.WriteString(StatusStyle.Render("["+e.StatusMsg+"]"))
	}
	if e.LastError != nil {
		sb.WriteString("\n")
		sb.WriteString(ErrorStyle.Render("[ERR] "+e.LastError.Error()))
	}

	return sb.String()
}