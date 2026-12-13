// Package zettel — buffer editabile per la modalità modifica note.
package zettel

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/atotto/clipboard"
)

// Stili per il rendering custom della textarea con syntax highlighting.
var (
	bufLineNumberStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorOverlay))
	bufCursorLineNum   = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorText)).Bold(true)
	bufEndOfBuffer     = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorOverlay))
	bufCursorLineStyle = lipgloss.NewStyle()
)

// EditBuffer gestisce un'area di testo editabile usando la textarea di bubbles.
type EditBuffer struct {
	TA      textarea.Model
	Dirty   bool // true se il contenuto è stato modificato
	MaxH    int
	MaxW    int

	// Selezione via mouse (rune offsets nel testo).
	SelStart  int // start rune index (-1 = nessuna selezione)
	SelEnd    int // end rune index (exclusive)
	Selecting bool // true durante drag

	// ScrollOffset è la prima riga visibile nel viewport.
	ScrollOffset int
}

// NewEditBuffer crea un buffer editabile con il contenuto iniziale.
func NewEditBuffer(content string, width, height int) *EditBuffer {
	ta := textarea.New()
	ta.SetValue(content)
	ta.ShowLineNumbers = true
	ta.Prompt = ""
	ta.SetWidth(width)
	ta.SetHeight(height)
	ta.KeyMap.InsertNewline.SetKeys("enter")

	return &EditBuffer{
		TA:       ta,
		Dirty:    false,
		MaxH:     height,
		MaxW:     width,
		SelStart: -1,
	}
}

// Value restituisce il contenuto corrente.
func (b *EditBuffer) Value() string {
	return b.TA.Value()
}

// SelectedText restituisce il testo selezionato, o vuoto.
func (b *EditBuffer) SelectedText() string {
	if b.SelStart < 0 || b.SelEnd <= b.SelStart {
		return ""
	}
	runes := []rune(b.TA.Value())
	if b.SelEnd > len(runes) {
		b.SelEnd = len(runes)
	}
	if b.SelStart >= len(runes) {
		return ""
	}
	return string(runes[b.SelStart:b.SelEnd])
}

// CopySelection copia il testo selezionato nella clipboard di sistema.
func (b *EditBuffer) CopySelection() error {
	sel := b.SelectedText()
	if sel == "" {
		return nil
	}
	return clipboard.WriteAll(sel)
}

// PasteFromClipboard incolla il contenuto della clipboard al cursore.
func (b *EditBuffer) PasteFromClipboard() tea.Cmd {
	return func() tea.Msg {
		text, err := clipboard.ReadAll()
		if err != nil || text == "" {
			return nil
		}
		b.TA.InsertString(text)
		b.Dirty = true
		return nil
	}
}

// ClearSelection azzera la selezione.
func (b *EditBuffer) ClearSelection() {
	b.SelStart = -1
	b.SelEnd = 0
	b.Selecting = false
}

// SetSelection imposta la selezione tra due rune offsets.
func (b *EditBuffer) SetSelection(start, end int) {
	if start > end {
		start, end = end, start
	}
	b.SelStart = start
	b.SelEnd = end
}

// Focus dà il focus alla textarea.
func (b *EditBuffer) Focus() tea.Cmd {
	b.Dirty = false
	return b.TA.Focus()
}

// Blur toglie il focus alla textarea.
func (b *EditBuffer) Blur() {
	b.TA.Blur()
}

// Update delega alla textarea; segna Dirty se cambia qualcosa.
func (b *EditBuffer) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	oldVal := b.TA.Value()
	b.TA, cmd = b.TA.Update(msg)
	if b.TA.Value() != oldVal {
		b.Dirty = true
	}
	return cmd
}

// View restituisce il rendering della textarea con syntax highlighting markdown.
// Riproduce la logica della textarea bubbles nativa ma applica HighlightLine a ogni riga.
func (b *EditBuffer) View() string {
	// Delega alla textarea nativa per aggiornare il viewport interno (scrolling).
	_ = b.TA.View()

	value := b.TA.Value()
	lines := strings.Split(value, "\n")
	cursorLine := b.TA.Line()
	lineInfo := b.TA.LineInfo()
	width := b.TA.Width()
	height := b.TA.Height()
	focused := b.TA.Focused()

	// Calcola la larghezza dei numeri di riga.
	lineCount := len(lines)
	digits := len(fmt.Sprintf("%d", lineCount))
	if digits < 2 {
		digits = 2
	}

	// ── Logica di scrolling (viewport) ──
	// Mostriamo al massimo `height` righe. Se il cursore esce dal range visibile,
	// spostiamo la finestra. L'offset viene tenuto nell'EditBuffer.
	visibleLines := height
	if lineCount < visibleLines {
		visibleLines = lineCount
	}

	// Aggiorna scrollOffset: il cursore deve restare visibile.
	if cursorLine < b.ScrollOffset {
		b.ScrollOffset = cursorLine
	}
	if cursorLine >= b.ScrollOffset+visibleLines {
		b.ScrollOffset = cursorLine - visibleLines + 1
	}
	if b.ScrollOffset > lineCount-visibleLines {
		b.ScrollOffset = max(0, lineCount-visibleLines)
	}

	var sb strings.Builder
	state := NewHighlightState()

	// Pre-calcola lo stato di highlighting dalle righe precedenti (per i code block).
	// Dobbiamo processare tutte le righe fino a cursorLine per avere lo stato corretto.
	for i := 0; i < b.ScrollOffset; i++ {
		HighlightLine(lines[i], state) // scarta output, aggiorna stato
	}

	// Renderizza le righe visibili.
	end := b.ScrollOffset + visibleLines
	if end > lineCount {
		end = lineCount
	}

	for i := b.ScrollOffset; i < end; i++ {
		line := lines[i]

		// Numero di riga.
		lnStr := fmt.Sprintf(" %*d ", digits, i+1)
		if i == cursorLine && focused {
			sb.WriteString(bufCursorLineNum.Render(lnStr))
		} else {
			sb.WriteString(bufLineNumberStyle.Render(lnStr))
		}

		// Contenuto della riga con highlighting.
		highlighted := HighlightLine(line, state)

		// Se è la riga del cursore e ha il focus, mostriamo il cursore.
		if i == cursorLine && focused {
			colOff := lineInfo.ColumnOffset
			runes := []rune(line)
			if colOff >= len(runes) {
				// Cursore a fine riga: mostra riga highlighted + cursore.
				sb.WriteString(highlighted)
				sb.WriteString(b.TA.Cursor.View())
			} else {
				// Cursore in mezzo: spezza la riga in prima/cursore/dopo.
				before := string(runes[:colOff])
				cursorChar := string(runes[colOff])
				after := string(runes[colOff+1:])

				beforeHL := highlightFragment(before, state.InCodeBlock)
				afterHL := highlightFragment(after, state.InCodeBlock)

				sb.WriteString(beforeHL)
				b.TA.Cursor.SetChar(cursorChar)
				sb.WriteString(b.TA.Cursor.View())
				sb.WriteString(afterHL)
			}
		} else {
			sb.WriteString(highlighted)
		}

		sb.WriteString("\n")
	}

	// Riempi con end-of-buffer (~) fino all'altezza richiesta.
	for i := end - b.ScrollOffset; i < height; i++ {
		gutter := fmt.Sprintf(" %*s ", digits, "")
		sb.WriteString(bufEndOfBuffer.Render(gutter))
		sb.WriteString(bufEndOfBuffer.Render(strings.Repeat("~", max(0, width-digits-2))))
		sb.WriteString("\n")
	}

	return sb.String()
}

// highlightFragment applica l'highlighting a un frammento di riga (usato per il cursore).
func highlightFragment(text string, inCode bool) string {
	if inCode {
		return hlCode.Render(text)
	}
	return highlightInline(text)
}

// Resize adatta width e height della textarea.
func (b *EditBuffer) Resize(width, height int) {
	b.TA.SetWidth(width)
	b.TA.SetHeight(height)
	b.MaxW = width
	b.MaxH = height
}

// LineCount restituisce il numero di righe nel buffer.
func (b *EditBuffer) LineCount() int {
	return strings.Count(b.TA.Value(), "\n") + 1
}