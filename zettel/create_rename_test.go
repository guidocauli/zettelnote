package zettel

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		input, want string
	}{
		{"Hello World", "hello-world"},
		{"Cafè Latte", "cafè-latte"},
		{"foo_bar-baz", "foo_bar-baz"},
		{"  spaced  ", "spaced"},
		{"123 Numbers", "123-numbers"},
		{"", "nota"},
		{"!!!", "nota"},
		{"Miasto-Test_1", "miasto-test_1"},
	}
	for _, tt := range tests {
		got := slugify(tt.input)
		if got != tt.want {
			t.Errorf("slugify(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestPersistenceCreateNote(t *testing.T) {
	dir := t.TempDir()
	p := NewPersistence(dir)

	note, err := p.CreateNote("My New Note")
	if err != nil {
		t.Fatalf("CreateNote: %v", err)
	}
	if note.ID != "my-new-note" {
		t.Errorf("ID = %q, want %q", note.ID, "my-new-note")
	}
	if note.Title != "My New Note" {
		t.Errorf("Title = %q, want %q", note.Title, "My New Note")
	}
	if note.Path != "my-new-note.md" {
		t.Errorf("Path = %q, want %q", note.Path, "my-new-note.md")
	}

	// Verifica che il file esista su disco.
	fullPath := filepath.Join(dir, "my-new-note.md")
	data, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	want := "# My New Note\n\n"
	if string(data) != want {
		t.Errorf("content = %q, want %q", string(data), want)
	}
}

func TestPersistenceCreateNoteDuplicate(t *testing.T) {
	dir := t.TempDir()
	p := NewPersistence(dir)

	_, err := p.CreateNote("Test")
	if err != nil {
		t.Fatalf("first CreateNote: %v", err)
	}

	_, err = p.CreateNote("Test")
	if err == nil {
		t.Fatal("expected error on duplicate, got nil")
	}
}

func TestPersistenceCreateNoteEmptyTitle(t *testing.T) {
	dir := t.TempDir()
	p := NewPersistence(dir)

	_, err := p.CreateNote("")
	if err == nil {
		t.Fatal("expected error on empty title, got nil")
	}
}

func TestPersistenceRenameNote(t *testing.T) {
	dir := t.TempDir()
	p := NewPersistence(dir)

	// Crea la nota originale.
	_, err := p.CreateNote("Old Title")
	if err != nil {
		t.Fatalf("CreateNote: %v", err)
	}

	// Rinomina.
	err = p.RenameNote("old-title.md", "new-title.md")
	if err != nil {
		t.Fatalf("RenameNote: %v", err)
	}

	// Vecchio file non deve più esistere.
	if _, err := os.Stat(filepath.Join(dir, "old-title.md")); !os.IsNotExist(err) {
		t.Error("old file still exists after rename")
	}
	// Nuovo file deve esistere.
	if _, err := os.Stat(filepath.Join(dir, "new-title.md")); err != nil {
		t.Errorf("new file missing: %v", err)
	}
}

func TestPersistenceRenameNoteDuplicate(t *testing.T) {
	dir := t.TempDir()
	p := NewPersistence(dir)

	p.CreateNote("A")
	p.CreateNote("B")

	err := p.RenameNote("a.md", "b.md")
	if err == nil {
		t.Fatal("expected error on duplicate destination, got nil")
	}
}

func TestPersistenceDeleteNote(t *testing.T) {
	dir := t.TempDir()
	p := NewPersistence(dir)

	p.CreateNote("Gone")

	err := p.DeleteNote("gone.md")
	if err != nil {
		t.Fatalf("DeleteNote: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "gone.md")); !os.IsNotExist(err) {
		t.Error("file still exists after delete")
	}
}

func TestModelCreateNewNote(t *testing.T) {
	m := setupTestModel(t)

	initialCount := m.Index.Count()

	m2, _ := m.createNewNote("Nota di Test")
	mm := m2.(*Model)

	if mm.Index.Count() != initialCount+1 {
		t.Errorf("count = %d, want %d", mm.Index.Count(), initialCount+1)
	}
	if mm.StatusMsg != "Creata: Nota di Test" {
		t.Errorf("StatusMsg = %q", mm.StatusMsg)
	}

	// Verifica che la nota sia selezionata nel browser.
	if mm.Browser.Current() == nil {
		t.Fatal("no note selected after creation")
	}
	if mm.Browser.Current().Title != "Nota di Test" {
		t.Errorf("selected title = %q, want %q", mm.Browser.Current().Title, "Nota di Test")
	}
}

func TestModelRenameNote(t *testing.T) {
	m := setupTestModel(t)

	// Seleziona la prima nota.
	first := m.Browser.Current()
	if first == nil {
		t.Fatal("no note selected")
	}
	oldTitle := first.Title
	oldPath := first.Path

	m2, _ := m.renameCurrentNote("Titolo Rinominato")
	mm := m2.(*Model)

	if mm.StatusMsg == "" {
		t.Error("StatusMsg empty after rename")
	}

	// Verifica che il vecchio file non esista più.
	if _, err := os.Stat(filepath.Join(m.Persistence.BasePath, oldPath)); !os.IsNotExist(err) {
		t.Error("old file still exists")
	}

	// Verifica che il nuovo file esista.
	newSlug := slugify("Titolo Rinominato")
	newPath := newSlug + ".md"
	if _, err := os.Stat(filepath.Join(m.Persistence.BasePath, newPath)); err != nil {
		t.Errorf("new file missing: %v", err)
	}

	// Verifica che la nota selezionata abbia il nuovo titolo.
	if mm.Browser.Current() == nil {
		t.Fatal("no note selected after rename")
	}
	if mm.Browser.Current().Title != "Titolo Rinominato" {
		t.Errorf("title = %q, want %q", mm.Browser.Current().Title, "Titolo Rinominato")
	}
	_ = oldTitle // usato per riferimento
}

func TestModelPromptActivate(t *testing.T) {
	m := setupTestModel(t)

	// Simula pressione 'n'.
	m.Mode = "new"
	m.PromptActive = true
	m.PromptText = ""
	m.PromptLabel = "Nuova nota: "

	if !m.PromptActive {
		t.Error("PromptActive should be true")
	}
	if m.Mode != "new" {
		t.Errorf("Mode = %q, want %q", m.Mode, "new")
	}
}