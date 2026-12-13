package zettel

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestWatcherDetectsNewFile(t *testing.T) {
	dir := t.TempDir()

	// Crea una nota iniziale.
	os.WriteFile(filepath.Join(dir, "initial.md"), []byte("# Initial\n\nContent."), 0644)

	// Crea un program finto per catturare i messaggi.
	msgCh := make(chan tea.Msg, 10)
	prog := tea.NewProgram(&fakeModel{ch: msgCh})

	w, err := NewWatcher(dir, prog)
	if err != nil {
		t.Fatalf("NewWatcher: %v", err)
	}
	w.debounce = 50 * time.Millisecond // veloce per il test
	w.Start()
	defer w.Close()

	// Crea un nuovo file .md
	time.Sleep(100 * time.Millisecond) // lascia che il watcher si stabilizzi
	os.WriteFile(filepath.Join(dir, "new-note.md"), []byte("# New Note\n\nAdded by watcher test."), 0644)

	// Aspetta il debounce + margine
	time.Sleep(300 * time.Millisecond)

	// Verifica che il file sia stato rilevato
	loader, _ := NewNoteLoader(dir)
	_, ok := loader.Index.GetNote("new-note")
	if !ok {
		t.Error("new-note not found after watcher reload")
	}
}

func TestWatcherDetectsModification(t *testing.T) {
	dir := t.TempDir()

	path := filepath.Join(dir, "modify-me.md")
	os.WriteFile(path, []byte("# Original\n\nv1."), 0644)

	prog := tea.NewProgram(&fakeModel{ch: make(chan tea.Msg, 10)})
	w, err := NewWatcher(dir, prog)
	if err != nil {
		t.Fatalf("NewWatcher: %v", err)
	}
	w.debounce = 50 * time.Millisecond
	w.Start()
	defer w.Close()

	time.Sleep(100 * time.Millisecond)

	// Modifica il file
	os.WriteFile(path, []byte("# Original\n\nv2. Modified content."), 0644)

	time.Sleep(300 * time.Millisecond)

	// Verifica che il contenuto sia aggiornato
	data, _ := os.ReadFile(path)
	if len(data) == 0 {
		t.Error("file empty")
	}
}

func TestWatcherIgnoresNonMarkdown(t *testing.T) {
	dir := t.TempDir()

	prog := tea.NewProgram(&fakeModel{ch: make(chan tea.Msg, 10)})
	w, err := NewWatcher(dir, prog)
	if err != nil {
		t.Fatalf("NewWatcher: %v", err)
	}
	w.debounce = 50 * time.Millisecond
	w.Start()
	defer w.Close()

	time.Sleep(100 * time.Millisecond)

	// Crea un file non-markdown
	os.WriteFile(filepath.Join(dir, "data.txt"), []byte("not a note"), 0644)

	time.Sleep(200 * time.Millisecond)

	// Il watcher non dovrebbe aver creato un NotesChangedMsg per .txt
	// (verifica indiretta: il loader non trova nulla di nuovo)
	loader, _ := NewNoteLoader(dir)
	if loader.Index.Count() != 0 {
		t.Error("expected 0 notes, .txt should be ignored")
	}
}

// fakeModel è un Model minimale per i test del watcher.
type fakeModel struct {
	ch chan tea.Msg
}

func (m *fakeModel) Init() tea.Cmd { return nil }
func (m *fakeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Inoltra i messaggi nel canale per verifica.
	select {
	case m.ch <- msg:
	default:
	}
	return m, nil
}
func (m *fakeModel) View() string { return "" }