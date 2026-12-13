package zettel

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/guidocauli/zettelnote/zettel/types"
)

func TestGraphConsistency(t *testing.T) {
	noteA := &types.Note{
		ID:      "noteA",
		Path:    "noteA.md",
		Title:   "Nota A",
		Content: "Questa è la nota A che linka a [[Nota B]].",
		Links: []types.Link{
			{Raw: "[[Nota B]]", Title: "Nota B", Type: "wiki"},
		},
	}

	noteB := &types.Note{
		ID:      "noteB",
		Path:    "noteB.md",
		Title:   "Nota B",
		Content: "Questa è la nota B che linka a [[Nota A]].",
		Links: []types.Link{
			{Raw: "[[Nota A]]", Title: "Nota A", Type: "wiki"},
		},
	}

	idx := NewNoteIndex()
	idx.Add(noteA)
	idx.Add(noteB)

	if err := idx.BatchUpdateLinks(); err != nil {
		t.Fatalf("BatchUpdateLinks: %v", err)
	}

	// GetBacklinks restituisce le note sorgente (source)
	backlinksA := idx.GetBacklinks("noteA")
	if len(backlinksA) != 1 {
		t.Errorf("Expected 1 backlink for noteA, got %d", len(backlinksA))
	}
	if backlinksA[0].ID != "noteB" {
		t.Errorf("Expected backlink from noteB, got %s", backlinksA[0].ID)
	}

	backlinksB := idx.GetBacklinks("noteB")
	if len(backlinksB) != 1 {
		t.Errorf("Expected 1 backlink for noteB, got %d", len(backlinksB))
	}
	if backlinksB[0].ID != "noteA" {
		t.Errorf("Expected backlink from noteA, got %s", backlinksB[0].ID)
	}

	// Verifica forward links risolti
	nA, _ := idx.GetNote("noteA")
	if nA.Links[0].ResolvedID != "noteB" {
		t.Errorf("noteA link resolved: expected noteB, got %q", nA.Links[0].ResolvedID)
	}

	// Verifica Backlinks struct sul target
	bNote, _ := idx.GetNote("noteB")
	if len(bNote.Backlinks) != 1 {
		t.Fatalf("noteB.Backlinks: expected 1, got %d", len(bNote.Backlinks))
	}
	if bNote.Backlinks[0].SourceID != "noteA" {
		t.Errorf("noteB.Backlinks[0].SourceID: expected noteA, got %q", bNote.Backlinks[0].SourceID)
	}
}

func TestNotePersistenceAndBacklinks(t *testing.T) {
	tmpDir := t.TempDir()

	content := "# Nota Persistita\n\nLink a [[Altra Nota]].\n"
	filePath := filepath.Join(tmpDir, "persistita.md")
	os.WriteFile(filePath, []byte(content), 0644)

	loader, err := NewNoteLoader(tmpDir)
	if err != nil {
		t.Fatalf("NewNoteLoader: %v", err)
	}

	notes := loader.Index.GetAllNotes()
	if len(notes) != 1 {
		t.Fatalf("Expected 1 note, got %d", len(notes))
	}

	note := notes[0]
	if note.Title != "Nota Persistita" {
		t.Errorf("Expected title 'Nota Persistita', got '%s'", note.Title)
	}
	if len(note.Links) != 1 {
		t.Errorf("Expected 1 link, got %d", len(note.Links))
	}
}