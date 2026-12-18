// Test: TUI con directory vuota — deve mostrare browser vuoto e permettere
// la creazione di nuove note.
package zettel

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// TestNewModel_EmptyDir verifica che NewModel non vada in panic con directory vuota.
func TestNewModel_EmptyDir(t *testing.T) {
	dir := t.TempDir()
	cfg := &Config{NotesDir: dir}
	m := NewModel(cfg)

	if m.Browser == nil {
		t.Fatal("Browser è nil")
	}
	if len(m.Browser.Notes) != 0 {
		t.Fatalf("Atteso 0 note, trovate %d", len(m.Browser.Notes))
	}
	if m.Editor != nil {
		t.Fatal("Editor dovrebbe essere nil con directory vuota")
	}
}

// TestNewModel_EmptyDir_CanCreateNote verifica che si possa creare una nota
// anche quando la directory è vuota e l'editor è nil.
func TestNewModel_EmptyDir_CanCreateNote(t *testing.T) {
	dir := t.TempDir()
	cfg := &Config{NotesDir: dir}
	m := NewModel(cfg)

	// Simula: premi 'n' per aprire il prompt.
	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}}
	m2, _ := m.Update(msg)
	m = m2.(*Model)

	if !m.PromptActive {
		t.Fatal("Prompt non attivo dopo 'n'")
	}
	if m.Mode != "new" {
		t.Fatalf("Mode atteso 'new', trovato %q", m.Mode)
	}

	// Digita il titolo.
	for _, r := range " Mia Nota " {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		m2, _ = m.Update(msg)
		m = m2.(*Model)
	}

	if m.PromptText != " Mia Nota " {
		t.Fatalf("PromptText atteso ' Mia Nota ', trovato %q", m.PromptText)
	}

	// Premi invio.
	msg = tea.KeyMsg{Type: tea.KeyEnter}
	m2, _ = m.Update(msg)
	m = m2.(*Model)

	// Verifica che il file sia stato creato.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("Atteso 1 file, trovati %d", len(entries))
	}

	// Verifica che il browser ora abbia 1 nota.
	if len(m.Browser.Notes) != 1 {
		t.Fatalf("Atteso 1 nota nel browser, trovate %d", len(m.Browser.Notes))
	}
	if m.Browser.Notes[0].Title != "Mia Nota" {
		t.Fatalf("Titolo atteso 'Mia Nota', trovato %q", m.Browser.Notes[0].Title)
	}

	// Verifica che l'editor ora sia valorizzato.
	if m.Editor == nil {
		t.Fatal("Editor è nil dopo la creazione della nota")
	}
}

// TestNewModel_EmptyDir_ViewNoPanic verifica che View() non vada in panic
// con browser vuoto e editor nil.
func TestNewModel_EmptyDir_ViewNoPanic(t *testing.T) {
	dir := t.TempDir()
	cfg := &Config{NotesDir: dir}
	m := NewModel(cfg)
	m.Width = 80
	m.Height = 24

	// View() non deve panicare.
	view := m.View()
	if view == "" {
		t.Fatal("View() ha restituito stringa vuota")
	}
}

// TestNewModel_NonExistentDir verifica che NewModel non vada in panic anche
// se la directory non esiste (il loader fallisce ma il modello viene creato).
func TestNewModel_NonExistentDir(t *testing.T) {
	cfg := &Config{NotesDir: filepath.Join(os.TempDir(), "zettel-nonexistent-dir-test")}
	// Rimuovi se esiste da run precedenti.
	os.RemoveAll(cfg.NotesDir)

	m := NewModel(cfg)
	if m == nil {
		t.Fatal("Modello è nil")
	}
	if m.Browser == nil {
		t.Fatal("Browser è nil")
	}
	// Non deve panicare.
	m.Width = 80
	m.Height = 24
	_ = m.View()
}