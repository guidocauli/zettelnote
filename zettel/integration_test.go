package zettel

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/guidocauli/zettelnote/zettel/types"
)

func TestLoaderLoadAll(t *testing.T) {
	// Crea una directory temporanea con note .md
	dir := t.TempDir()

	note1 := "# Alpha\n\nContent of alpha with [[Beta]] link.\n#tag1\n"
	note2 := "# Beta\n\nContent of beta, references [[Alpha]].\n#tag2 #golang\n"

	os.WriteFile(filepath.Join(dir, "alpha.md"), []byte(note1), 0644)
	os.WriteFile(filepath.Join(dir, "beta.md"), []byte(note2), 0644)

	loader, err := NewNoteLoader(dir)
	if err != nil {
		t.Fatalf("NewNoteLoader: %v", err)
	}

	if loader.Index.Count() != 2 {
		t.Fatalf("expected 2 notes, got %d", loader.Index.Count())
	}

	// Verifica che alpha esista
	alpha, ok := loader.Index.GetNote("alpha")
	if !ok {
		t.Fatal("alpha not found")
	}
	if alpha.Title != "Alpha" {
		t.Errorf("alpha title: expected 'Alpha', got %q", alpha.Title)
	}
	if len(alpha.Tags) != 1 || alpha.Tags[0] != "tag1" {
		t.Errorf("alpha tags: expected [tag1], got %v", alpha.Tags)
	}

	// Verifica beta
	beta, ok := loader.Index.GetNote("beta")
	if !ok {
		t.Fatal("beta not found")
	}
	if len(beta.Tags) != 2 {
		t.Errorf("beta tags: expected 2, got %d: %v", len(beta.Tags), beta.Tags)
	}
}

func TestLoaderBacklinks(t *testing.T) {
	dir := t.TempDir()

	noteA := "# Note A\n\nLinks to [[Note B]] and [[Note C]].\n"
	noteB := "# Note B\n\nBack to [[Note A]].\n"
	noteC := "# Note C\n\nNo outgoing links.\n"

	os.WriteFile(filepath.Join(dir, "note-a.md"), []byte(noteA), 0644)
	os.WriteFile(filepath.Join(dir, "note-b.md"), []byte(noteB), 0644)
	os.WriteFile(filepath.Join(dir, "note-c.md"), []byte(noteC), 0644)

	loader, err := NewNoteLoader(dir)
	if err != nil {
		t.Fatalf("NewNoteLoader: %v", err)
	}

	// After LoadAll, BatchUpdateLinks should have been called.
	// Note B should have a backlink from Note A.
	b, ok := loader.Index.GetNote("note-b")
	if !ok {
		t.Fatal("note-b not found")
	}
	if len(b.Backlinks) < 1 {
		t.Fatalf("note-b backlinks: expected >=1, got %d", len(b.Backlinks))
	}

	// Note A should have 2 forward links resolved
	a, _ := loader.Index.GetNote("note-a")
	resolvedCount := 0
	for _, l := range a.Links {
		if l.ResolvedID != "" {
			resolvedCount++
		}
	}
	if resolvedCount != 2 {
		t.Errorf("note-a resolved forward links: expected 2, got %d", resolvedCount)
	}
}

func TestLoaderReload(t *testing.T) {
	dir := t.TempDir()

	os.WriteFile(filepath.Join(dir, "x.md"), []byte("# X\n\nContent.\n"), 0644)

	loader, err := NewNoteLoader(dir)
	if err != nil {
		t.Fatalf("NewNoteLoader: %v", err)
	}
	if loader.Index.Count() != 1 {
		t.Fatalf("expected 1 note, got %d", loader.Index.Count())
	}

	// Add a new file and reload
	os.WriteFile(filepath.Join(dir, "y.md"), []byte("# Y\n\nMore.\n"), 0644)
	if err := loader.Reload(); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if loader.Index.Count() != 2 {
		t.Errorf("after reload: expected 2 notes, got %d", loader.Index.Count())
	}
}

func TestLoaderEmptyDir(t *testing.T) {
	dir := t.TempDir()

	loader, err := NewNoteLoader(dir)
	if err != nil {
		t.Fatalf("NewNoteLoader on empty dir: %v", err)
	}
	if loader.Index.Count() != 0 {
		t.Errorf("expected 0 notes, got %d", loader.Index.Count())
	}
}

func TestPersistenceSaveLoad(t *testing.T) {
	dir := t.TempDir()
	p := NewPersistence(dir)

	content := "# Test Note\n\nHello world.\n"
	err := p.SaveNoteContent("test-note.md", []byte(content))
	if err != nil {
		t.Fatalf("SaveNoteContent: %v", err)
	}

	data, err := p.LoadNote("test-note.md")
	if err != nil {
		t.Fatalf("LoadNote: %v", err)
	}
	if string(data) != content {
		t.Errorf("content mismatch:\nwant: %q\ngot:  %q", content, string(data))
	}
}

func TestBrowserFilter(t *testing.T) {
	b := NewBrowser(nil)
	b.Notes = []*types.Note{
		{ID: "1", Title: "Go Scheduling", Tags: []string{"golang"}},
		{ID: "2", Title: "Python Async", Tags: []string{"python"}},
		{ID: "3", Title: "Go Routines", Tags: []string{"golang", "concurrency"}},
	}
	b.FilteredNotes = b.Notes

	b.FilterNotes("go")
	if len(b.FilteredNotes) != 2 {
		t.Errorf("filter 'go': expected 2, got %d", len(b.FilteredNotes))
	}

	b.FilterNotes("python")
	if len(b.FilteredNotes) != 1 {
		t.Errorf("filter 'python': expected 1, got %d", len(b.FilteredNotes))
	}

	b.FilterNotes("")
	if len(b.FilteredNotes) != 3 {
		t.Errorf("filter '': expected 3, got %d", len(b.FilteredNotes))
	}
}

func TestBrowserNavigation(t *testing.T) {
	b := NewBrowser(nil)
	b.Notes = []*types.Note{
		{ID: "1", Title: "A"},
		{ID: "2", Title: "B"},
		{ID: "3", Title: "C"},
	}
	b.FilteredNotes = b.Notes

	if b.Current() == nil || b.Current().Title != "A" {
		t.Error("expected first note A")
	}

	b.SelectNext()
	if b.Current().Title != "B" {
		t.Errorf("after SelectNext: expected B, got %s", b.Current().Title)
	}

	b.SelectPrev()
	if b.Current().Title != "A" {
		t.Errorf("after SelectPrev: expected A, got %s", b.Current().Title)
	}

	// Boundary: SelectPrev at 0 should stay at 0
	b.SelectPrev()
	if b.Selected != 0 {
		t.Errorf("SelectPrev at 0: expected 0, got %d", b.Selected)
	}
}