package zettel

import (
	"testing"

	"github.com/guidocauli/zettelnote/zettel/types"
)

func TestNoteIndexAddGet(t *testing.T) {
	idx := NewNoteIndex()

	note := &types.Note{
		ID:      "note1",
		Title:   "First Note",
		Content: "Hello [[Second Note]]",
		Tags:    []string{"golang"},
		Links: []types.Link{
			{Raw: "[[Second Note]]", Title: "Second Note", Type: "wiki"},
		},
		Path: "note1.md",
	}
	idx.Add(note)

	got, ok := idx.GetNote("note1")
	if !ok {
		t.Fatal("GetNote(note1) not found")
	}
	if got.Title != "First Note" {
		t.Errorf("Title: expected %q, got %q", "First Note", got.Title)
	}
	if idx.Count() != 1 {
		t.Errorf("Count: expected 1, got %d", idx.Count())
	}
}

func TestNoteIndexGetByTitle(t *testing.T) {
	idx := NewNoteIndex()
	idx.Add(&types.Note{ID: "abc", Title: "My Title", Path: "abc.md"})

	got, ok := idx.GetByTitle("my title")
	if !ok {
		t.Fatal("GetByTitle not found")
	}
	if got.ID != "abc" {
		t.Errorf("expected ID abc, got %s", got.ID)
	}
}

func TestNoteIndexRemove(t *testing.T) {
	idx := NewNoteIndex()
	idx.Add(&types.Note{ID: "x", Title: "X", Path: "x.md"})
	idx.Add(&types.Note{ID: "y", Title: "Y", Path: "y.md"})

	idx.Remove("x")
	if idx.Count() != 1 {
		t.Errorf("expected count 1 after remove, got %d", idx.Count())
	}
	if _, ok := idx.GetNote("x"); ok {
		t.Error("note x still present after remove")
	}
}

func TestNoteIndexClear(t *testing.T) {
	idx := NewNoteIndex()
	idx.Add(&types.Note{ID: "a", Title: "A", Path: "a.md"})
	idx.Clear()
	if idx.Count() != 0 {
		t.Errorf("expected count 0 after clear, got %d", idx.Count())
	}
}

func TestNoteIndexBatchUpdateLinks(t *testing.T) {
	idx := NewNoteIndex()

	noteA := &types.Note{
		ID:      "a",
		Title:   "Note A",
		Content: "Links to [[Note B]] and [[Note C]]",
		Path:    "a.md",
		Links: []types.Link{
			{Raw: "[[Note B]]", Title: "Note B", Type: "wiki"},
			{Raw: "[[Note C]]", Title: "Note C", Type: "wiki"},
		},
	}
	noteB := &types.Note{
		ID:      "b",
		Title:   "Note B",
		Content: "Back to [[Note A]]",
		Path:    "b.md",
		Links: []types.Link{
			{Raw: "[[Note A]]", Title: "Note A", Type: "wiki"},
		},
	}
	noteC := &types.Note{
		ID:      "c",
		Title:   "Note C",
		Content: "No links",
		Path:    "c.md",
	}

	idx.Add(noteA)
	idx.Add(noteB)
	idx.Add(noteC)

	if err := idx.BatchUpdateLinks(); err != nil {
		t.Fatalf("BatchUpdateLinks: %v", err)
	}

	// Note A should have 2 forward links resolved
	a, _ := idx.GetNote("a")
	if len(a.Links) != 2 {
		t.Fatalf("note A links: expected 2, got %d", len(a.Links))
	}
	if a.Links[0].ResolvedID != "b" {
		t.Errorf("A->B resolved: expected 'b', got %q", a.Links[0].ResolvedID)
	}
	if a.Links[1].ResolvedID != "c" {
		t.Errorf("A->C resolved: expected 'c', got %q", a.Links[1].ResolvedID)
	}

	// Note B should have 1 backlink from A
	b, _ := idx.GetNote("b")
	if len(b.Backlinks) != 1 {
		t.Fatalf("note B backlinks: expected 1, got %d", len(b.Backlinks))
	}
	if b.Backlinks[0].SourceID != "a" {
		t.Errorf("B backlink source: expected 'a', got %q", b.Backlinks[0].SourceID)
	}

	// Note C should have 1 backlink from A
	c, _ := idx.GetNote("c")
	if len(c.Backlinks) != 1 {
		t.Fatalf("note C backlinks: expected 1, got %d", len(c.Backlinks))
	}

	// GetForwardLinks from A
	fwd := idx.GetForwardLinks("a")
	if len(fwd) != 2 {
		t.Errorf("GetForwardLinks(a): expected 2, got %d", len(fwd))
	}

	// GetBacklinks for B
	back := idx.GetBacklinks("b")
	if len(back) != 1 {
		t.Errorf("GetBacklinks(b): expected 1, got %d", len(back))
	}
}

func TestNoteIndexResolveLink(t *testing.T) {
	idx := NewNoteIndex()
	idx.Add(&types.Note{ID: "target", Title: "Target Note", Path: "target.md"})

	// Resolve by title
	id := idx.ResolveLink(types.Link{Title: "Target Note"})
	if id != "target" {
		t.Errorf("resolve by title: expected 'target', got %q", id)
	}

	// Resolve by exact ID in notes map
	id = idx.ResolveLink(types.Link{Href: "target"})
	if id != "target" {
		t.Errorf("resolve by href: expected 'target', got %q", id)
	}

	// Non-existent
	id = idx.ResolveLink(types.Link{Title: "Nonexistent"})
	if id != "" {
		t.Errorf("resolve nonexistent: expected empty, got %q", id)
	}
}