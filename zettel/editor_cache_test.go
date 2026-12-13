package zettel

import (
	"testing"

	"github.com/guidocauli/zettelnote/zettel/types"
)

func TestRenderedLinesCache(t *testing.T) {
	idx := NewNoteIndex()
	note := &types.Note{
		ID:      "cache1",
		Title:   "Cache Test",
		Content: "# Cache Test\n\nLine 1\nLine 2\nLine 3\nLine 4\nLine 5",
		Path:    "cache1.md",
	}
	idx.Add(note)

	ev := NewEditorView(note, idx)
	ev.SetRenderWidth(80)

	// Prima chiamata: popola la cache.
	lines1 := ev.RenderedLines()
	if len(lines1) == 0 {
		t.Fatal("RenderedLines returned empty")
	}
	if ev.renderedLines == nil {
		t.Fatal("cache not populated after first call")
	}

	// Seconda chiamata: deve restituire lo stesso slice (cache hit).
	lines2 := ev.RenderedLines()
	if len(lines1) != len(lines2) {
		t.Fatalf("cache miss: first=%d lines, second=%d lines", len(lines1), len(lines2))
	}
	for i := range lines1 {
		if lines1[i] != lines2[i] {
			t.Fatalf("line %d differs: %q vs %q", i, lines1[i], lines2[i])
		}
	}

	// TotalRenderedLines deve essere O(1).
	total := ev.TotalRenderedLines()
	if total != len(lines1) {
		t.Errorf("TotalRenderedLines=%d, expected %d", total, len(lines1))
	}
}

func TestRenderedLinesCacheInvalidation(t *testing.T) {
	idx := NewNoteIndex()
	note1 := &types.Note{
		ID:      "n1",
		Title:   "Nota Uno",
		Content: "# Nota Uno\n\nContenuto breve.",
		Path:    "n1.md",
	}
	note2 := &types.Note{
		ID:      "n2",
		Title:   "Nota Due Molto Piu Lunga",
		Content: "# Nota Due Molto Piu Lunga\n\nQuesto e un contenuto completamente diverso con molte piu parole per garantire che il rendering sia differente. " +
			"Aggiungiamo altre righe per essere sicuri che il wrap cambi. Ancora testo per allungare il tutto in modo consistente.",
		Path: "n2.md",
	}
	idx.Add(note1)
	idx.Add(note2)

	ev := NewEditorView(note1, idx)
	ev.SetRenderWidth(80)

	lines1 := ev.RenderedLines()
	if len(lines1) == 0 {
		t.Fatal("empty render for note1")
	}
	savedCacheID := ev.renderCacheID
	if savedCacheID != "n1" {
		t.Fatalf("expected cache ID 'n1', got %q", savedCacheID)
	}

	// Cambio nota: la cache deve invalidarsi (ID diverso).
	ev.Note = note2
	lines2 := ev.RenderedLines()
	if len(lines2) == 0 {
		t.Fatal("empty render for note2")
	}
	if ev.renderCacheID != "n2" {
		t.Errorf("cache ID not updated: expected 'n2', got %q", ev.renderCacheID)
	}
	// I contenuti hanno numeri di righe diversi → la cache ha rigenerato.
	if len(lines1) == len(lines2) {
		// Stesso numero di righe ma contenuti diversi: confronta una riga non vuota.
		for i := range lines1 {
			if lines1[i] != "" && lines2[i] != "" && lines1[i] == lines2[i] {
				t.Error("cache not invalidated on note change: all non-empty lines identical")
				break
			}
		}
	}

	// Cambio larghezza: la cache deve invalidarsi.
	ev.Note = note1
	oldW := ev.renderW
	ev.SetRenderWidth(40)
	if ev.renderW == oldW {
		t.Fatal("SetRenderWidth did not change width")
	}
	lines3 := ev.RenderedLines()
	if len(lines3) == 0 {
		t.Fatal("empty render after width change")
	}
	if ev.renderCacheW != 40 {
		t.Errorf("cache width not updated: expected 40, got %d", ev.renderCacheW)
	}
}