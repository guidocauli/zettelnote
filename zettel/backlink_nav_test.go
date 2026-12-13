package zettel

import (
	"testing"

	"github.com/guidocauli/zettelnote/zettel/types"
)

func TestBacklinkNavigation(t *testing.T) {
	idx := NewNoteIndex()

	// Crea 3 note collegate: A → B, A → C, B → A
	noteA := &types.Note{
		ID: "a", Title: "Nota A", Content: "# Nota A\n\nLink a [[Nota B]] e [[Nota C]].",
		Path: "a.md",
		Links: []types.Link{
			{Raw: "[[Nota B]]", Title: "Nota B", Type: "wiki"},
			{Raw: "[[Nota C]]", Title: "Nota C", Type: "wiki"},
		},
	}
	noteB := &types.Note{
		ID: "b", Title: "Nota B", Content: "# Nota B\n\nLink a [[Nota A]].",
		Path: "b.md",
		Links: []types.Link{
			{Raw: "[[Nota A]]", Title: "Nota A", Type: "wiki"},
		},
	}
	noteC := &types.Note{
		ID: "c", Title: "Nota C", Content: "# Nota C\n\nNessun link.",
		Path: "c.md",
	}

	idx.Add(noteA)
	idx.Add(noteB)
	idx.Add(noteC)
	idx.BatchUpdateLinks()

	// EditorView su Nota A: deve avere 2 backlinks (B e C linkano ad A? No:
	// A ha link verso B e C, B ha link verso A.
	// Backlinks di A = note che linkano ad A = [B]
	// Backlinks di B = note che linkano a B = [A]
	// Backlinks di C = note che linkano a C = [A]

	evA := NewEditorView(noteA, idx)
	if len(evA.Backlinks) != 1 {
		t.Fatalf("expected 1 backlink for A (B), got %d", len(evA.Backlinks))
	}
	if evA.Backlinks[0].ID != "b" {
		t.Errorf("expected backlink b, got %s", evA.Backlinks[0].ID)
	}
	if evA.BacklinkSelected != -1 {
		t.Errorf("expected BacklinkSelected=-1 initially, got %d", evA.BacklinkSelected)
	}

	// Seleziona il primo backlink
	evA.SelectNextBacklink()
	if evA.BacklinkSelected != 0 {
		t.Errorf("expected selected=0, got %d", evA.BacklinkSelected)
	}
	target := evA.SelectedBacklink()
	if target == nil || target.ID != "b" {
		t.Errorf("expected target b, got %v", target)
	}

	// EditorView su Nota B: backlink = [A]
	evB := NewEditorView(noteB, idx)
	if len(evB.Backlinks) != 1 {
		t.Fatalf("expected 1 backlink for B (A), got %d", len(evB.Backlinks))
	}
	if evB.Backlinks[0].ID != "a" {
		t.Errorf("expected backlink a, got %s", evB.Backlinks[0].ID)
	}

	// EditorView su Nota C: backlink = [A]
	evC := NewEditorView(noteC, idx)
	if len(evC.Backlinks) != 1 {
		t.Fatalf("expected 1 backlink for C (A), got %d", len(evC.Backlinks))
	}
	if evC.Backlinks[0].ID != "a" {
		t.Errorf("expected backlink a, got %s", evC.Backlinks[0].ID)
	}
}

func TestBacklinkNavigationCycle(t *testing.T) {
	idx := NewNoteIndex()

	// A ↔ B ↔ C (ciclo)
	noteA := &types.Note{
		ID: "a", Title: "A", Content: "# A\n[[B]]",
		Path: "a.md",
		Links: []types.Link{{Raw: "[[B]]", Title: "B", Type: "wiki"}},
	}
	noteB := &types.Note{
		ID: "b", Title: "B", Content: "# B\n[[C]]",
		Path: "b.md",
		Links: []types.Link{{Raw: "[[C]]", Title: "C", Type: "wiki"}},
	}
	noteC := &types.Note{
		ID: "c", Title: "C", Content: "# C\n[[A]]",
		Path: "c.md",
		Links: []types.Link{{Raw: "[[A]]", Title: "A", Type: "wiki"}},
	}

	idx.Add(noteA)
	idx.Add(noteB)
	idx.Add(noteC)
	idx.BatchUpdateLinks()

	// Backlinks di A: chi linka ad A? C.
	evA := NewEditorView(noteA, idx)
	if len(evA.Backlinks) != 1 || evA.Backlinks[0].ID != "c" {
		t.Fatalf("A backlinks: expected [c], got %v", evA.Backlinks)
	}

	// Simula: da A, enter salta a C. Da C, backlink è B.
	evC := NewEditorView(noteC, idx)
	if len(evC.Backlinks) != 1 || evC.Backlinks[0].ID != "b" {
		t.Fatalf("C backlinks: expected [b], got %v", evC.Backlinks)
	}

	evB := NewEditorView(noteB, idx)
	if len(evB.Backlinks) != 1 || evB.Backlinks[0].ID != "a" {
		t.Fatalf("B backlinks: expected [a], got %v", evB.Backlinks)
	}
}

func TestBacklinkMultipleNavigation(t *testing.T) {
	idx := NewNoteIndex()

	// D ha 3 backlink: A, B, C
	noteD := &types.Note{ID: "d", Title: "D", Content: "# D", Path: "d.md"}
	noteA := &types.Note{
		ID: "a", Title: "A", Content: "# A\n[[D]]", Path: "a.md",
		Links: []types.Link{{Raw: "[[D]]", Title: "D", Type: "wiki"}},
	}
	noteB := &types.Note{
		ID: "b", Title: "B", Content: "# B\n[[D]]", Path: "b.md",
		Links: []types.Link{{Raw: "[[D]]", Title: "D", Type: "wiki"}},
	}
	noteC := &types.Note{
		ID: "c", Title: "C", Content: "# C\n[[D]]", Path: "c.md",
		Links: []types.Link{{Raw: "[[D]]", Title: "D", Type: "wiki"}},
	}

	idx.Add(noteD)
	idx.Add(noteA)
	idx.Add(noteB)
	idx.Add(noteC)
	idx.BatchUpdateLinks()

	evD := NewEditorView(noteD, idx)
	if len(evD.Backlinks) != 3 {
		t.Fatalf("expected 3 backlinks for D, got %d", len(evD.Backlinks))
	}

	// Inizialmente nessun selezionato
	if evD.BacklinkSelected != -1 {
		t.Errorf("expected -1, got %d", evD.BacklinkSelected)
	}

	// ] seleziona il primo
	evD.SelectNextBacklink()
	if evD.BacklinkSelected != 0 {
		t.Errorf("expected 0 after first ], got %d", evD.BacklinkSelected)
	}

	// ] seleziona il secondo
	evD.SelectNextBacklink()
	if evD.BacklinkSelected != 1 {
		t.Errorf("expected 1 after second ], got %d", evD.BacklinkSelected)
	}

	// ] oltre la fine resta all'ultimo
	evD.SelectNextBacklink()
	evD.SelectNextBacklink() // should stay at 2
	if evD.BacklinkSelected != 2 {
		t.Errorf("expected 2 (clamped), got %d", evD.BacklinkSelected)
	}

	// [ torna indietro
	evD.SelectPrevBacklink()
	if evD.BacklinkSelected != 1 {
		t.Errorf("expected 1 after [, got %d", evD.BacklinkSelected)
	}

	// SelectedBacklink restituisce una delle 3 note (ordine mappa non garantito).
	target := evD.SelectedBacklink()
	if target == nil {
		t.Fatal("expected non-nil target")
	}
	// Verifica che sia una delle note attese (a, b, o c).
	validIDs := map[string]bool{"a": true, "b": true, "c": true}
	if !validIDs[target.ID] {
		t.Errorf("expected one of a/b/c, got %s", target.ID)
	}
}