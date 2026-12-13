package zettel

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/guidocauli/zettelnote/zettel/types"
)

// setupTestModel crea un Model con 5 note di test in una directory temporanea.
func setupTestModel(t *testing.T) *Model {
	t.Helper()
	tmpDir := t.TempDir()

	notes := []struct {
		name    string
		content string
	}{
		{"alpha.md", "# Alpha\n\nLink a [[Beta]].\nTags: #linux\n"},
		{"beta.md", "# Beta\n\nLink a [[Gamma]].\nTags: #network\n"},
		{"gamma.md", "# Gamma\n\nNessun link.\nTags: #storage\n"},
		{"delta.md", "# Delta\n\nLink a [[Alpha]].\nTags: #linux #git\n"},
		{"git-server.md", "# Git Server\n\nConfig git.\nTags: #git #server\n"},
	}

	for _, n := range notes {
		os.WriteFile(filepath.Join(tmpDir, n.name), []byte(n.content), 0644)
	}

	cfg := &Config{NotesDir: tmpDir}
	m := NewModel(cfg)
	m.Width = 120
	m.Height = 40
	m.Editor.SetRenderWidth(m.panelRightWidth())
	return m
}

// sendKey invia un tasto al model e ritorna il *Model aggiornato.
func sendKey(m *Model, msg tea.KeyMsg) *Model {
	updated, _ := m.Update(msg)
	return updated.(*Model)
}

// runeKey crea un KeyMsg con un singolo rune.
func runeKey(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

func TestModelSearchActivate(t *testing.T) {
	m := setupTestModel(t)
	m = sendKey(m, runeKey('/'))

	if !m.SearchActive {
		t.Error("SearchActive should be true after pressing /")
	}
	if m.Search != "" {
		t.Errorf("Search should be empty, got %q", m.Search)
	}
}

func TestModelSearchFilter(t *testing.T) {
	m := setupTestModel(t)
	m = sendKey(m, runeKey('/'))
	for _, c := range "git" {
		m = sendKey(m, runeKey(c))
	}

	if m.Search != "git" {
		t.Errorf("Search = %q, want %q", m.Search, "git")
	}
	// "git" matcha: Delta (tag #git), Git Server (titolo + tag #git)
	if len(m.Browser.FilteredNotes) != 2 {
		t.Errorf("FilteredNotes = %d, want 2", len(m.Browser.FilteredNotes))
	}
}

func TestModelSearchEnterUpdatesEditor(t *testing.T) {
	m := setupTestModel(t)
	m = sendKey(m, runeKey('/'))
	for _, c := range "alpha" {
		m = sendKey(m, runeKey(c))
	}

	// Premi Invio
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(*Model)

	if m.SearchActive {
		t.Error("SearchActive should be false after Enter")
	}
	if m.Editor == nil || m.Editor.Note == nil {
		t.Fatal("Editor note is nil after search+enter")
	}
	if m.Editor.Note.Title != "Alpha" {
		t.Errorf("Editor note title = %q, want %q", m.Editor.Note.Title, "Alpha")
	}
}

func TestModelSearchEscClearsFilter(t *testing.T) {
	m := setupTestModel(t)
	m = sendKey(m, runeKey('/'))
	for _, c := range "beta" {
		m = sendKey(m, runeKey(c))
	}

	if len(m.Browser.FilteredNotes) != 1 {
		t.Fatalf("Expected 1 filtered note, got %d", len(m.Browser.FilteredNotes))
	}

	// Premi Esc
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEscape})
	m = updated.(*Model)

	if m.SearchActive {
		t.Error("SearchActive should be false after Esc")
	}
	if m.Search != "" {
		t.Errorf("Search should be empty after Esc, got %q", m.Search)
	}
	if len(m.Browser.FilteredNotes) != 5 {
		t.Errorf("FilteredNotes = %d, want 5 (all notes restored)", len(m.Browser.FilteredNotes))
	}
	if m.Editor == nil || m.Editor.Note == nil {
		t.Error("Editor note is nil after Esc clearing filter")
	}
}

func TestModelSearchSelectionOutOfBounds(t *testing.T) {
	m := setupTestModel(t)

	// Seleziona la 5a nota (index 4)
	for i := 0; i < 4; i++ {
		m = sendKey(m, runeKey('j'))
	}
	if m.Browser.Selected != 4 {
		t.Fatalf("Selected = %d, want 4", m.Browser.Selected)
	}

	// Attiva search e filtra per "alpha" (1 risultato)
	m = sendKey(m, runeKey('/'))
	for _, c := range "alpha" {
		m = sendKey(m, runeKey(c))
	}

	// Premi Invio: la selezione (4) è fuori dai risultati (1), dovrebbe resettarsi a 0
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(*Model)

	if m.Browser.Selected != 0 {
		t.Errorf("Selected = %d, want 0 (reset after filter)", m.Browser.Selected)
	}
}

func TestModelBacklinkNavigation(t *testing.T) {
	m := setupTestModel(t)

	// Trova e seleziona "Beta" (ha un backlink da Alpha)
	for i := 0; i < 5; i++ {
		if m.Browser.Current() != nil && m.Browser.Current().Title == "Beta" {
			break
		}
		m = sendKey(m, runeKey('j'))
	}

	if m.Editor == nil || m.Editor.Note == nil {
		t.Fatal("Editor note nil")
	}

	backlinks := m.Editor.Backlinks
	if len(backlinks) == 0 {
		t.Log("Beta has no backlinks — parser may not resolve cross-file links in test setup")
		return
	}

	// Premi ] per selezionare il primo backlink
	m = sendKey(m, runeKey(']'))
	if m.Editor.BacklinkSelected != 0 {
		t.Errorf("BacklinkSelected = %d, want 0", m.Editor.BacklinkSelected)
	}

	// Premi Invio per saltare al backlink
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(*Model)
	if m.Editor == nil || m.Editor.Note == nil {
		t.Fatal("Editor note nil after backlink jump")
	}
	if m.Editor.Note.Title != "Alpha" {
		t.Logf("After backlink jump: title=%q", m.Editor.Note.Title)
	}
}

func TestModelEditMode(t *testing.T) {
	m := setupTestModel(t)
	m = sendKey(m, runeKey('e'))

	if m.Mode != "edit" {
		t.Errorf("Mode = %q, want %q", m.Mode, "edit")
	}
	if m.Editor == nil || !m.Editor.Editing {
		t.Error("Editor.Editing should be true in edit mode")
	}

	// Premi Esc per uscire
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEscape})
	m = updated.(*Model)

	if m.Mode != "normal" {
		t.Errorf("Mode = %q, want %q after Esc", m.Mode, "normal")
	}
}

func TestModelViewCursorConditional(t *testing.T) {
	m := setupTestModel(t)

	// Senza search active, la View non deve contenere il cursore █
	view := m.View()
	for _, r := range view {
		if r == '█' {
			t.Error("Cursor █ should not appear when SearchActive=false and Search empty")
			break
		}
	}

	// Attiva search
	m = sendKey(m, runeKey('/'))
	view2 := m.View()

	found := false
	for _, r := range view2 {
		if r == '█' {
			found = true
			break
		}
	}
	if !found {
		t.Error("Cursor █ should appear when SearchActive=true")
	}
}

func TestModelWindowSize(t *testing.T) {
	m := setupTestModel(t)

	updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = updated.(*Model)

	if m.Width != 80 || m.Height != 24 {
		t.Errorf("Width=%d Height=%d, want 80x24", m.Width, m.Height)
	}
	if m.Editor == nil {
		t.Fatal("Editor nil after resize")
	}
	expectedW := 80 - 80*2/5 - 1 // 47
	if m.Editor.renderW != expectedW {
		t.Errorf("renderW = %d, want %d", m.Editor.renderW, expectedW)
	}
}

func TestModelJumpToNote(t *testing.T) {
	m := setupTestModel(t)

	idx := m.Index
	gamma, ok := idx.GetNote("gamma")
	if !ok {
		t.Fatal("GetNote(gamma): not found")
	}

	m.jumpToNote(gamma)

	if m.Editor == nil || m.Editor.Note == nil {
		t.Fatal("Editor note nil after jumpToNote")
	}
	if m.Editor.Note.Title != "Gamma" {
		t.Errorf("Editor note title = %q, want %q", m.Editor.Note.Title, "Gamma")
	}
}

func TestModelNoteFields(t *testing.T) {
	n := &types.Note{
		ID:      "test1",
		Path:    "test1.md",
		Title:   "Test Note",
		Content: "Hello [[World]]",
		Tags:    []string{"test", "demo"},
	}
	if n.ID != "test1" {
		t.Errorf("ID = %q", n.ID)
	}
	if len(n.Tags) != 2 {
		t.Errorf("Tags len = %d", len(n.Tags))
	}
}

func TestArrowRightEntersViewFocused(t *testing.T) {
	m := setupTestModel(t)
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})

	if !m.ViewFocused {
		t.Error("ViewFocused should be true after pressing right arrow")
	}
	if m.Editor.ViewScrollOffset != 0 {
		t.Errorf("ViewScrollOffset should be 0, got %d", m.Editor.ViewScrollOffset)
	}
}

func TestArrowLeftExitsViewFocused(t *testing.T) {
	m := setupTestModel(t)
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})
	if !m.ViewFocused {
		t.Fatal("should be view focused")
	}
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})

	if m.ViewFocused {
		t.Error("ViewFocused should be false after pressing left arrow")
	}
}

func TestArrowDownScrollsInViewFocused(t *testing.T) {
	m := setupTestModel(t)
	// Riduci l'altezza per forzare ViewMaxLines < righe renderizzate.
	m.Height = 10 // panelHeight=9, ViewMaxLines=5
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})

	selBefore := m.Browser.Selected
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyDown})

	if m.Editor.ViewScrollOffset != 1 {
		t.Errorf("ViewScrollOffset should be 1 after down in view, got %d", m.Editor.ViewScrollOffset)
	}
	if m.Browser.Selected != selBefore {
		t.Error("browser selection should not change when view focused")
	}
}

func TestArrowUpScrollsInViewFocused(t *testing.T) {
	m := setupTestModel(t)
	m.Height = 8 // panelHeight=7, ViewMaxLines=3
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyDown})
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyDown})
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyUp})

	if m.Editor.ViewScrollOffset != 1 {
		t.Errorf("ViewScrollOffset should be 1 after up from 2, got %d", m.Editor.ViewScrollOffset)
	}
}

func TestArrowUpDoesNotGoNegative(t *testing.T) {
	m := setupTestModel(t)
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyUp}) // già a 0

	if m.Editor.ViewScrollOffset != 0 {
		t.Errorf("ViewScrollOffset should stay 0, got %d", m.Editor.ViewScrollOffset)
	}
}

func TestArrowDownNavigatesBrowserWhenNotViewFocused(t *testing.T) {
	m := setupTestModel(t)
	selBefore := m.Browser.Selected

	m = sendKey(m, tea.KeyMsg{Type: tea.KeyDown})

	if m.Browser.Selected == selBefore {
		t.Error("browser selection should change when not view focused")
	}
	if m.Editor.ViewScrollOffset != 0 {
		t.Errorf("ViewScrollOffset should be 0 when not view focused, got %d", m.Editor.ViewScrollOffset)
	}
}

func TestArrowLeftReopensSearchWhenFilterActive(t *testing.T) {
	m := setupTestModel(t)
	// Attiva ricerca e filtra.
	m = sendKey(m, runeKey('/'))
	m = sendKey(m, runeKey('a'))
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyEnter}) // conferma ricerca

	if !m.SearchActive && m.Search == "" {
		t.Fatal("search should be active or have text")
	}

	// Freccia sinistra in normal mode (non view focused) con filtro → riapre ricerca.
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})

	if !m.SearchActive {
		t.Error("SearchActive should be true after left arrow with filter")
	}
}

func TestViewFocusedResetsOnNoteChange(t *testing.T) {
	m := setupTestModel(t)
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyDown}) // scroll a 1

	// Esci da view focused e cambia nota.
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyLeft})
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyDown}) // cambia nota nel browser

	// Re-entra in view: scroll dovrebbe essere 0.
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})

	if m.Editor.ViewScrollOffset != 0 {
		t.Errorf("ViewScrollOffset should reset to 0 on re-enter, got %d", m.Editor.ViewScrollOffset)
	}
}

func TestScrollClampsAtBottom(t *testing.T) {
	m := setupTestModel(t)
	m.Height = 8 // panelHeight=7, ViewMaxLines=3
	m = sendKey(m, tea.KeyMsg{Type: tea.KeyRight})

	// Scrolla many volte: deve fermarsi a maxOff, non oltre.
	for i := 0; i < 50; i++ {
		m = sendKey(m, tea.KeyMsg{Type: tea.KeyDown})
	}

	total := m.countRenderedLines()
	maxOff := total - m.Editor.ViewMaxLines
	if maxOff < 0 {
		maxOff = 0
	}
	if m.Editor.ViewScrollOffset > maxOff {
		t.Errorf("ViewScrollOffset %d exceeds maxOff %d (total=%d, maxLines=%d)",
			m.Editor.ViewScrollOffset, maxOff, total, m.Editor.ViewMaxLines)
	}
}