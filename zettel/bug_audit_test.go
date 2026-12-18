// Package zettel — test per i bug trovati nel controllo completo v0.5.5.
package zettel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/guidocauli/zettelnote/zettel/types"
)

// ── Bug 1: Filter non resetta Selected correttamente ──

func TestFilterSelectedOutOfBounds(t *testing.T) {
	notes := []*types.Note{
		{ID: "a", Title: "Alpha", Tags: []string{"go"}},
		{ID: "b", Title: "Beta", Tags: []string{"rust"}},
		{ID: "c", Title: "Gamma", Tags: []string{"go"}},
		{ID: "d", Title: "Delta", Tags: []string{"python"}},
		{ID: "e", Title: "Epsilon", Tags: []string{"rust"}},
	}
	b := NewBrowser(notes)
	b.Selected = 4 // ultima nota

	// Filtra per "rust": restano Beta e Epsilon (2 note).
	b.Filter("rust")

	if b.Current() == nil {
		t.Fatalf("Current() nil dopo filtro: Selected=%d, FilteredNotes=%d", b.Selected, len(b.FilteredNotes))
	}
	if b.Current().Title != "Beta" {
		t.Errorf("atteso Beta, ottenuto %s (Selected=%d)", b.Current().Title, b.Selected)
	}
}

// ── Bug 2: watcher resetta il filtro attivo ──

func TestWatcherPreservesFilter(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"alpha.md", "beta.md", "gamma.md"} {
		title := name[:len(name)-3]
		os.WriteFile(filepath.Join(dir, name), []byte("# "+title+"\n"), 0644)
	}

	cfg := &Config{NotesDir: dir}
	m := NewModel(cfg)
	m.Width = 120
	m.Height = 30

	// Attiva filtro.
	m.SearchActive = true
	m.Search = "alp"
	m.Browser.Filter("alp")

	if len(m.Browser.FilteredNotes) != 1 {
		t.Fatalf("atteso 1 nota filtrata, ottenuto %d", len(m.Browser.FilteredNotes))
	}

	// Simula il handler NotesChangedMsg (stessa logica del watcher).
	os.WriteFile(filepath.Join(dir, "alpha.md"), []byte("# Alpha\nmodified\n"), 0644)
	m.Loader.Reload()

	notes := m.Index.GetAllNotes()
	selectedID := ""
	if m.Browser.Current() != nil {
		selectedID = m.Browser.Current().ID
	}
	activeFilter := m.Search
	m.Browser = NewBrowser(notes)
	if activeFilter != "" {
		m.Browser.Filter(activeFilter)
	}
	if selectedID != "" {
		for i, n := range m.Browser.FilteredNotes {
			if n.ID == selectedID {
				m.Browser.Selected = i
				break
			}
		}
	}
	m.updateEditor()

	// Il filtro DEVE essere preservato: FilteredNotes deve riflettere "alp".
	if len(m.Browser.FilteredNotes) != 1 {
		t.Errorf("atteso 1 nota (filtro preservato), ottenuto %d", len(m.Browser.FilteredNotes))
	}
	if m.Browser.FilteredNotes[0].ID != "alpha" {
		t.Errorf("atteso alpha, ottenuto %s", m.Browser.FilteredNotes[0].ID)
	}
}

// ── Bug 5: jumpToNote disallinea Selected tra Notes e FilteredNotes ──

func TestJumpToNoteFilterMismatch(t *testing.T) {
	notes := []*types.Note{
		{ID: "a", Title: "Alpha", Tags: []string{"x"}},
		{ID: "b", Title: "Beta", Tags: []string{"y"}},
		{ID: "c", Title: "Gamma", Tags: []string{"x"}},
	}

	dir := t.TempDir()
	for _, n := range notes {
		os.WriteFile(filepath.Join(dir, n.ID+".md"), []byte("# "+n.Title+"\n"), 0644)
	}

	cfg := &Config{NotesDir: dir}
	m := NewModel(cfg)
	m.Width = 120
	m.Height = 30

	// Filtra per "x": restano Alpha e Gamma.
	m.Search = "x"
	m.Browser.Filter("x")

	// Alpha è a indice 0 in FilteredNotes e 0 in Notes.
	// Gamma è a indice 1 in FilteredNotes ma 2 in Notes.
	gamma := m.Index.GetAllNotes()[2] // cerca per ID
	if gamma.ID != "c" {
		// Ordine non garantito, cerchiamo esplicitamente.
		for _, n := range m.Index.GetAllNotes() {
			if n.ID == "c" {
				gamma = n
				break
			}
		}
	}

	m.jumpToNote(gamma)

	// Selected dovrebbe puntare a Gamma in FilteredNotes.
	cur := m.Browser.Current()
	if cur == nil {
		t.Fatal("Current() nil dopo jumpToNote")
	}
	if cur.ID != "c" {
		t.Errorf("atteso nota 'c', ottenuto '%s' (Selected=%d)", cur.ID, m.Browser.Selected)
	}
}

// ── Bug 6: slugify rimuove accenti italiani ──

func TestSlugifyAccents(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Città", "città"},
		{"Perché", "perché"},
		{"Àncora", "àncora"},
		{"Fùria", "fùria"},
		{"Riassunto", "riassunto"},
		{"Hello World", "hello-world"},
	}
	for _, tt := range tests {
		got := slugify(tt.input)
		if got != tt.want {
			t.Errorf("slugify(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

// ── Bug 4: saveCurrentNote non aggiorna la cache renderizzata ──

func TestSaveUpdatesRenderCache(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "test.md"), []byte("# Test\nvecchio contenuto\n"), 0644)

	cfg := &Config{NotesDir: dir}
	m := NewModel(cfg)
	m.Width = 120
	m.Height = 30

	// Seleziona la nota.
	m.updateEditor()
	if m.Editor == nil {
		t.Fatal("Editor nil")
	}

	// Entra in edit mode e modifica.
	m.Editor.StartEditing(60, 20)
	m.Editor.Buffer.TA.SetValue("# Test\nnuovo contenuto\n")

	// Salva.
	newM, _ := m.saveCurrentNote()
	m = newM.(*Model)

	// L'editor deve mostrare il nuovo contenuto, non la cache vecchia.
	if m.Editor == nil {
		t.Fatal("Editor nil dopo save")
	}
	rendered := m.Editor.RenderedLines()
	found := false
	for _, line := range rendered {
		if len(line) > 0 {
			// glamour aggiunge escape ANSI, cerchiamo il testo.
			plain := stripANSIRender(line)
			if bugContains(plain, "nuovo contenuto") {
				found = true
				break
			}
		}
	}
	if !found {
		t.Errorf("render cache non aggiornata dopo save: %v", rendered)
	}
}

func stripANSIRender(s string) string {
	var out strings.Builder
	inEsc := false
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b {
			inEsc = true
			continue
		}
		if inEsc {
			if s[i] == 'm' {
				inEsc = false
			}
			continue
		}
		out.WriteByte(s[i])
	}
	return out.String()
}

func bugContains(s, sub string) bool {
	return len(s) >= len(sub) && bugSearch(s, sub)
}

func bugSearch(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}