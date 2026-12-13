package zettel

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func init() {
	// Forza il true color nei test (altrimenti lipgloss non emette escape ANSI
	// perché rileva un output non-TTY).
	lipgloss.SetColorProfile(termenv.TrueColor)
}

func TestHighlightLine_Heading(t *testing.T) {
	state := NewHighlightState()

	tests := []struct {
		input    string
		contains string // deve contenere questa sottostringa (testo visibile)
	}{
		{"# Titolo H1", "Titolo H1"},
		{"## Sottotitolo H2", "Sottotitolo H2"},
		{"### Sezione H3", "Sezione H3"},
		{"#### Sub H4", "Sub H4"},
	}

	for _, tt := range tests {
		result := HighlightLine(tt.input, state)
		if !strings.Contains(result, tt.contains) {
			t.Errorf("HighlightLine(%q) non contiene %q; got: %q", tt.input, tt.contains, result)
		}
		// Verifica che ci sia codice ANSI (sequenza escape).
		if !strings.Contains(result, "\x1b[") {
			t.Errorf("HighlightLine(%q) non contiene escape ANSI; got: %q", tt.input, result)
		}
	}
}

func TestHighlightLine_WikiLink(t *testing.T) {
	state := NewHighlightState()

	input := "Vedi [[Altra Nota]] per dettagli"
	result := HighlightLine(input, state)
	plain := stripANSI(result)

	if !strings.Contains(plain, "[[Altra Nota]]") {
		t.Errorf("Wiki-link non preservato: %q (plain: %q)", result, plain)
	}
	if !strings.Contains(result, "\x1b[") {
		t.Error("Wiki-link non evidenziato (nessun ANSI)")
	}
}

func TestHighlightLine_WikiLinkWithAlias(t *testing.T) {
	state := NewHighlightState()

	input := "Link [[Nota|Testo personalizzato]] qui"
	result := HighlightLine(input, state)
	plain := stripANSI(result)

	if !strings.Contains(plain, "[[Nota|Testo personalizzato]]") {
		t.Errorf("Wiki-link con alias non preservato: %q (plain: %q)", result, plain)
	}
}

func TestHighlightLine_Tag(t *testing.T) {
	state := NewHighlightState()

	input := "Nota su #bioinformatica e #proteine"
	result := HighlightLine(input, state)

	if !strings.Contains(result, "#bioinformatica") {
		t.Errorf("Tag #bioinformatica non presente: %q", result)
	}
	if !strings.Contains(result, "#proteine") {
		t.Errorf("Tag #proteine non presente: %q", result)
	}
}

func TestHighlightLine_Bold(t *testing.T) {
	state := NewHighlightState()

	input := "Questo è **testo in grassetto** importante"
	result := HighlightLine(input, state)

	if !strings.Contains(result, "**testo in grassetto**") {
		t.Errorf("Bold non preservato: %q", result)
	}
}

func TestHighlightLine_Italic(t *testing.T) {
	state := NewHighlightState()

	input := "Questo è *testo in corsivo* ok"
	result := HighlightLine(input, state)

	if !strings.Contains(result, "*testo in corsivo*") {
		t.Errorf("Italic non preservato: %q", result)
	}
}

func TestHighlightLine_InlineCode(t *testing.T) {
	state := NewHighlightState()

	input := "Usa `fmt.Println` per stampare"
	result := HighlightLine(input, state)

	if !strings.Contains(result, "`fmt.Println`") {
		t.Errorf("Inline code non preservato: %q", result)
	}
}

func TestHighlightLine_CodeBlock(t *testing.T) {
	state := NewHighlightState()

	// Apertura code block.
	open := HighlightLine("```go", state)
	if !state.InCodeBlock {
		t.Error("Dovrebbe essere in code block dopo ```")
	}
	if !strings.Contains(open, "```go") {
		t.Errorf("Fence non preservato: %q", open)
	}

	// Riga dentro code block.
	inside := HighlightLine("fmt.Println(\"ciao\")", state)
	if !strings.Contains(inside, "fmt.Println") {
		t.Errorf("Contenuto code block perso: %q", inside)
	}

	// Chiusura code block.
	close := HighlightLine("```", state)
	if state.InCodeBlock {
		t.Error("Non dovrebbe più essere in code block")
	}
	_ = close
}

func TestHighlightLine_List(t *testing.T) {
	state := NewHighlightState()

	input := "- elemento lista"
	result := HighlightLine(input, state)

	if !strings.Contains(result, "elemento lista") {
		t.Errorf("Testo lista perso: %q", result)
	}
	if !strings.Contains(result, "\x1b[") {
		t.Error("List marker non evidenziato")
	}
}

func TestHighlightLine_OrderedList(t *testing.T) {
	state := NewHighlightState()

	input := "1. primo"
	result := HighlightLine(input, state)

	if !strings.Contains(result, "primo") {
		t.Errorf("Testo lista ordinata perso: %q", result)
	}
}

func TestHighlightLine_Blockquote(t *testing.T) {
	state := NewHighlightState()

	input := "> citazione importante"
	result := HighlightLine(input, state)

	if !strings.Contains(result, "citazione importante") {
		t.Errorf("Testo blockquote perso: %q", result)
	}
}

func TestHighlightLine_HR(t *testing.T) {
	state := NewHighlightState()

	input := "---"
	result := HighlightLine(input, state)

	if !strings.Contains(result, "---") {
		t.Errorf("HR non preservato: %q", result)
	}
}

func TestHighlightLine_PlainText(t *testing.T) {
	state := NewHighlightState()

	input := "testo semplice senza markup"
	result := HighlightLine(input, state)

	if !strings.Contains(result, "testo semplice senza markup") {
		t.Errorf("Testo plain perso: %q", result)
	}
}

func TestHighlightAll_MultiLine(t *testing.T) {
	content := `# Titolo

Nota su [[Altra]] con #tag e **bold**.

## Sezione

- lista uno
- lista due

> blockquote

` + "```bash" + `
echo ciao
` + "```" + `

Fine.`

	result := HighlightAll(content)

	// Verifica che tutte le parti siano presenti (strippa ANSI prima).
	plain := stripANSI(result)
	checks := []string{"Titolo", "[[Altra]]", "#tag", "**bold**", "lista uno", "blockquote", "echo ciao", "Fine."}
	for _, c := range checks {
		if !strings.Contains(plain, c) {
			t.Errorf("HighlightAll: manca %q nel risultato (plain: %q)", c, plain)
		}
	}

	// Verifica che ci siano escape ANSI.
	if !strings.Contains(result, "\x1b[") {
		t.Error("HighlightAll: nessun ANSI escape nel risultato")
	}
}

func TestHighlightState_CodeBlockTracking(t *testing.T) {
	state := NewHighlightState()

	if state.InCodeBlock {
		t.Error("Stato iniziale dovrebbe essere fuori code block")
	}

	HighlightLine("```python", state)
	if !state.InCodeBlock {
		t.Error("Dovrebbe essere in code block")
	}

	HighlightLine("print('hello')", state)
	if !state.InCodeBlock {
		t.Error("Dovrebbe restare in code block")
	}

	HighlightLine("```", state)
	if state.InCodeBlock {
		t.Error("Dovrebbe essere fuori code block")
	}
}

func TestHighlightLine_Strikethrough(t *testing.T) {
	state := NewHighlightState()

	input := "~~deprecato~~ ma ancora usato"
	result := HighlightLine(input, state)
	plain := stripANSI(result)

	if !strings.Contains(plain, "~~deprecato~~") {
		t.Errorf("Strikethrough non preservato: %q (plain: %q)", result, plain)
	}
}

func TestHighlightLine_EmptyLine(t *testing.T) {
	state := NewHighlightState()

	result := HighlightLine("", state)
	if result != "" {
		t.Errorf("Riga vuota dovrebbe restare vuota, got: %q", result)
	}
}

func TestEditBuffer_ViewWithHighlight(t *testing.T) {
	content := "# Hello World\n\nQuesta è una **nota** con #tag e [[Link]].\n\n```go\nfmt.Println(\"ciao\")\n```"
	buf := NewEditBuffer(content, 60, 10)
	buf.Focus()

	view := buf.View()

	// Il contenuto visibile deve esserci (strippa ANSI prima).
	plainView := stripANSI(view)
	checks := []string{"Hello World", "nota", "#tag", "[[Link]]", "fmt.Println"}
	for _, c := range checks {
		if !strings.Contains(plainView, c) {
			t.Errorf("EditBuffer.View(): manca %q (plain: %q)", c, plainView)
		}
	}

	// Deve avere numeri di riga.
	if !strings.Contains(view, " 1 ") && !strings.Contains(view, "1") {
		t.Error("EditBuffer.View(): numeri di riga mancanti")
	}

	// Deve avere escape ANSI per l'highlighting.
	if !strings.Contains(view, "\x1b[") {
		t.Error("EditBuffer.View(): nessun highlighting ANSI")
	}
}

func TestEditBuffer_ViewScrolling(t *testing.T) {
	// Crea un buffer con più righe dell'altezza visibile.
	var lines []string
	for i := 0; i < 30; i++ {
		lines = append(lines, "Riga di testo numero "+string(rune('A'+i%26)))
	}
	content := strings.Join(lines, "\n")

	buf := NewEditBuffer(content, 60, 5) // solo 5 righe visibili
	buf.Focus()

	// SetValue porta il cursore alla fine (riga 29), quindi lo scroll parte da lì.
	// Dopo la prima View(), ScrollOffset si adatta.
	view := buf.View()

	// Dovrebbe mostrare al massimo ~5 righe di contenuto + end-of-buffer.
	lineCount := strings.Count(view, "\n")
	if lineCount > 12 { // 5 contenuto + 5 end-of-buffer + margine
		t.Errorf("View troppo alta: %d righe per height=5", lineCount)
	}

	// Il cursore è alla riga 29 (fine), quindi ScrollOffset ≈ 25.
	if buf.ScrollOffset < 20 {
		t.Errorf("ScrollOffset = %d, atteso ~25 (cursore a fine documento)", buf.ScrollOffset)
	}

	// Ora testiamo lo scroll verso l'alto: inviamo ctrl+home per andare all'inizio.
	buf.TA, _ = buf.TA.Update(tea.KeyMsg{Type: tea.KeyCtrlHome})
	view2 := buf.View()
	if buf.ScrollOffset != 0 {
		t.Errorf("ScrollOffset dopo ctrl+home = %d, atteso 0", buf.ScrollOffset)
	}

	// Verifica che la prima riga sia visibile.
	if !strings.Contains(view2, "Riga di testo") {
		t.Error("Prima riga non visibile dopo scroll a 0")
	}
}