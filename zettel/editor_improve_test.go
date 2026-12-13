package zettel

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// ── Test: Fullscreen toggle ──

func TestFullscreenToggle(t *testing.T) {
	m := setupTestModel(t)
	m.Width = 120
	m.Height = 40

	// Default: non fullscreen.
	if m.Fullscreen {
		t.Fatal("atteso fullscreen=false di default")
	}
	if m.panelWidth() != 48 { // 120 * 2/5 = 48
		t.Fatalf("atteso panelWidth=48, ottenuto %d", m.panelWidth())
	}
	if m.panelRightWidth() != 71 { // 120 - 48 - 1 = 71
		t.Fatalf("atteso panelRightWidth=71, ottenuto %d", m.panelRightWidth())
	}

	// Toggle con tab.
	mm := sendKey(m, tea.KeyMsg{Type: tea.KeyTab})
	if !mm.Fullscreen {
		t.Fatal("atteso fullscreen=true dopo tab")
	}
	if mm.panelWidth() != 0 {
		t.Fatalf("atteso panelWidth=0 in fullscreen, ottenuto %d", mm.panelWidth())
	}
	if mm.panelRightWidth() != 120 {
		t.Fatalf("atteso panelRightWidth=120 in fullscreen, ottenuto %d", mm.panelRightWidth())
	}

	// Toggle di nuovo.
	mm3 := sendKey(mm, tea.KeyMsg{Type: tea.KeyTab})
	if mm3.Fullscreen {
		t.Fatal("atteso fullscreen=false dopo secondo tab")
	}
}

// ── Test: EditBuffer selezione ──

func TestEditBufferSelection(t *testing.T) {
	buf := NewEditBuffer("Hello World\nSeconda riga", 80, 20)

	// Nessuna selezione iniziale.
	if buf.SelStart != -1 {
		t.Fatalf("atteso SelStart=-1, ottenuto %d", buf.SelStart)
	}
	if buf.SelectedText() != "" {
		t.Fatalf("atteso testo vuoto, ottenuto %q", buf.SelectedText())
	}

	// Imposta selezione.
	buf.SetSelection(0, 5)
	if buf.SelectedText() != "Hello" {
		t.Fatalf("atteso 'Hello', ottenuto %q", buf.SelectedText())
	}

	// Selezione invertita.
	buf.SetSelection(10, 6)
	if buf.SelStart != 6 || buf.SelEnd != 10 {
		t.Fatalf("atteso start=6 end=10, ottenuto start=%d end=%d", buf.SelStart, buf.SelEnd)
	}

	// Clear.
	buf.ClearSelection()
	if buf.SelStart != -1 {
		t.Fatalf("atteso SelStart=-1 dopo Clear, ottenuto %d", buf.SelStart)
	}
}

func TestEditBufferCopyPaste(t *testing.T) {
	buf := NewEditBuffer("testo da copiare", 80, 20)
	buf.SetSelection(0, 4)

	// SelectedText funziona.
	if buf.SelectedText() != "test" {
		t.Fatalf("atteso 'test', ottenuto %q", buf.SelectedText())
	}

	// CopySelection non deve panicare (clipboard potrebbe non essere disponibile in test).
	// In un ambiente headless senza X11/wayland, clipboard.ReadAll/Write fallisce silenziosamente.
	_ = buf.CopySelection()

	// PasteFromClipboard restituisce una cmd.
	cmd := buf.PasteFromClipboard()
	if cmd == nil {
		t.Fatal("atteso cmd non nil da PasteFromClipboard")
	}
	// Esegui la cmd (non deve panicare).
	_ = cmd()
}

func TestEditBufferLineNumbers(t *testing.T) {
	buf := NewEditBuffer("riga1\nriga2\nriga3", 80, 20)
	if !buf.TA.ShowLineNumbers {
		t.Fatal("atteso ShowLineNumbers=true")
	}
	if buf.LineCount() != 3 {
		t.Fatalf("atteso 3 righe, ottenuto %d", buf.LineCount())
	}
}

func TestEditBufferLineCountEmpty(t *testing.T) {
	buf := NewEditBuffer("", 80, 20)
	if buf.LineCount() != 1 {
		t.Fatalf("atteso 1 riga per stringa vuota, ottenuto %d", buf.LineCount())
	}
}

// ── Test: Mouse handling nel browser ──

func TestMouseClickSelectsNote(t *testing.T) {
	m := setupTestModel(t)
	m.Width = 120
	m.Height = 40

	// Simula click sulla prima nota (Y=2, X=5 — dentro il pannello sinistro).
	// Header = 2 righe (titolo + separatore), niente search.
	// Prima nota a Y=2 (index 0 della lista).
	msg := tea.MouseMsg{
		X:      5,
		Y:      2,
		Button: tea.MouseButtonLeft,
		Action: tea.MouseActionPress,
	}

	m2, _ := m.Update(msg)
	mm := m2.(*Model)

	// setupTestModel crea 5 note ordinate per titolo: Alpha, Beta, Delta, Gamma, Git Server.
	// Click su Y=2 (prima riga della lista) seleziona index 0.
	if mm.Browser.Selected != 0 {
		t.Fatalf("atteso Selected=0 dopo click, ottenuto %d", mm.Browser.Selected)
	}
}

func TestMouseWheelScrollsBrowser(t *testing.T) {
	m := setupTestModel(t)
	m.Width = 120
	m.Height = 40
	m.Browser.Selected = 2 // parte dalla terza nota

	// Wheel down.
	msg := tea.MouseMsg{
		X:      10,
		Y:      5,
		Button: tea.MouseButtonWheelDown,
		Action: tea.MouseActionPress,
	}
	m2, _ := m.Update(msg)
	mm := m2.(*Model)
	if mm.Browser.Selected != 3 {
		t.Fatalf("atteso Selected=3 dopo wheel down, ottenuto %d", mm.Browser.Selected)
	}

	// Wheel up.
	msg2 := tea.MouseMsg{
		X:      10,
		Y:      5,
		Button: tea.MouseButtonWheelUp,
		Action: tea.MouseActionPress,
	}
	m3, _ := mm.Update(msg2)
	mm3 := m3.(*Model)
	if mm3.Browser.Selected != 2 {
		t.Fatalf("atteso Selected=2 dopo wheel up, ottenuto %d", mm3.Browser.Selected)
	}
}

// ── Test: Fullscreen in edit mode ──

func TestFullscreenEditResize(t *testing.T) {
	m := setupTestModel(t)
	m.Width = 120
	m.Height = 40

	// Entra in edit mode.
	mm := sendKey(m, runeKey('e'))
	if mm.Mode != "edit" {
		t.Fatalf("atteso mode=edit, ottenuto %q", mm.Mode)
	}

	// Tab per fullscreen.
	mm3 := sendKey(mm, tea.KeyMsg{Type: tea.KeyTab})
	if !mm3.Fullscreen {
		t.Fatal("atteso fullscreen=true")
	}
	if mm3.Editor.Buffer == nil {
		t.Fatal("atteso buffer non nil")
	}
	// In fullscreen la larghezza del buffer deve essere il width totale.
	if mm3.Editor.Buffer.MaxW != 120 {
		t.Fatalf("atteso buffer MaxW=120, ottenuto %d", mm3.Editor.Buffer.MaxW)
	}
}

// ── Test: Ctrl+Y copy in edit mode ──

func TestCtrlYCopyInEdit(t *testing.T) {
	m := setupTestModel(t)
	m.Width = 120
	m.Height = 40

	// Entra in edit mode.
	mm := sendKey(m, runeKey('e'))

	// Seleziona del testo.
	mm.Editor.Buffer.SetSelection(0, 5)

	// Ctrl+Y.
	mm3 := sendKey(mm, tea.KeyMsg{Type: tea.KeyCtrlY})
	// In ambiente headless la clipboard può fallire; accettiamo entrambi i messaggi.
	if mm3.StatusMsg != "Copiato nella clipboard" && mm3.StatusMsg != "Clipboard non disponibile" {
		t.Fatalf("atteso 'Copiato nella clipboard' o 'Clipboard non disponibile', ottenuto %q", mm3.StatusMsg)
	}
}

// ── Test: View fullscreen non mostra pannello sinistro ──

func TestViewFullscreenNoLeftPanel(t *testing.T) {
	m := setupTestModel(t)
	m.Width = 120
	m.Height = 40
	m.Fullscreen = true

	view := m.View()
	// In fullscreen non deve esserci il separatore │.
	// (Potrebbe esserci nel contenuto della nota, ma non come separatore di pannelli.)
	// Verifica che la prima riga non sia il browser header.
	lines := splitLines(view)
	if len(lines) == 0 {
		t.Fatal("view vuota")
	}
	// La prima riga dovrebbe essere il titolo della nota, non "Note (N)".
	firstLine := lines[0]
	if len(firstLine) > 10 && firstLine[:6] == " Note " {
		t.Fatal("atteso nessun pannello sinistro in fullscreen, ma trovato header browser")
	}
}

// ── Helper ──

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}