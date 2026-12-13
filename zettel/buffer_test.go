package zettel

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/guidocauli/zettelnote/zettel/types"
)

func TestEditBufferBasic(t *testing.T) {
	buf := NewEditBuffer("hello world", 80, 20)

	if buf.Value() != "hello world" {
		t.Errorf("expected 'hello world', got %q", buf.Value())
	}
	if buf.Dirty {
		t.Error("expected not dirty initially")
	}
}

func TestEditBufferDirtyOnUpdate(t *testing.T) {
	buf := NewEditBuffer("", 80, 20)
	buf.Focus()

	// Simula un tasto: inserisce 'a'
	buf.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})

	if !buf.Dirty {
		t.Error("expected dirty after typing")
	}
	if buf.Value() != "a" {
		t.Errorf("expected 'a', got %q", buf.Value())
	}
}

func TestEditBufferValue(t *testing.T) {
	buf := NewEditBuffer("line1\nline2\nline3", 80, 20)
	if buf.Value() != "line1\nline2\nline3" {
		t.Errorf("multiline mismatch: %q", buf.Value())
	}
}

func TestEditSaveReload(t *testing.T) {
	dir := t.TempDir()

	// Crea una nota iniziale
	os.WriteFile(filepath.Join(dir, "test-note.md"), []byte("# Test Note\n\nOriginal content.\n"), 0644)

	loader, err := NewNoteLoader(dir)
	if err != nil {
		t.Fatalf("NewNoteLoader: %v", err)
	}

	note, ok := loader.Index.GetNote("test-note")
	if !ok {
		t.Fatal("test-note not found")
	}
	if note.Title != "Test Note" {
		t.Errorf("title: expected 'Test Note', got %q", note.Title)
	}

	// Simula edit: cambia il contenuto
	note.Content = "# Test Note\n\nModified content with [[New Link]].\n"

	// Salva su disco
	p := NewPersistence(dir)
	err = p.SaveNote(note)
	if err != nil {
		t.Fatalf("SaveNote: %v", err)
	}

	// Verifica che il file su disco sia aggiornato
	data, _ := os.ReadFile(filepath.Join(dir, "test-note.md"))
	if len(data) == 0 {
		t.Fatal("file empty after save")
	}

	// Reload e verifica
	loader2, err := NewNoteLoader(dir)
	if err != nil {
		t.Fatalf("NewNoteLoader reload: %v", err)
	}

	note2, ok := loader2.Index.GetNote("test-note")
	if !ok {
		t.Fatal("test-note not found after reload")
	}
	if note2.Content != note.Content {
		t.Errorf("content mismatch after reload:\nwant: %q\ngot:  %q", note.Content, note2.Content)
	}
}

func TestEditorViewModes(t *testing.T) {
	idx := NewNoteIndex()
	note := &types.Note{
		ID:      "n1",
		Title:   "Test",
		Content: "Hello [[World]]",
		Path:    "n1.md",
		Tags:    []string{"test"},
	}
	idx.Add(note)

	ev := NewEditorView(note, idx)

	// Modalità view
	if ev.Editing {
		t.Error("expected not editing initially")
	}
	viewStr := ev.View()
	if viewStr == "" {
		t.Error("view string empty")
	}

	// Entra in edit mode
	cmd := ev.StartEditing(80, 20)
	_ = cmd // Focus cmd
	if !ev.Editing {
		t.Error("expected editing after StartEditing")
	}
	if ev.Buffer == nil {
		t.Fatal("buffer is nil")
	}
	if ev.Buffer.Value() != "Hello [[World]]" {
		t.Errorf("buffer content: expected 'Hello [[World]]', got %q", ev.Buffer.Value())
	}

	// Esci dall'edit mode
	ev.StopEditing()
	if ev.Editing {
		t.Error("expected not editing after StopEditing")
	}
}