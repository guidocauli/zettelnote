// Package zettel — pannello sinistro: lista note con filtro fzf-like.
package zettel

import (
	"strings"

	"github.com/guidocauli/zettelnote/zettel/types"
)

// Browser gestisce la lista di note nel pannello sinistro.
type Browser struct {
	Notes         []*types.Note
	FilteredNotes []*types.Note
	Selected      int
	SearchInput   string
}

// NewBrowser crea un browser con la lista di note.
func NewBrowser(notes []*types.Note) *Browser {
	return &Browser{
		Notes:         notes,
		FilteredNotes: notes,
		Selected:      0,
	}
}

// FilterNotes filtra le note per query (match su titolo o tag).
func (b *Browser) FilterNotes(query string) {
	b.SearchInput = query
	if query == "" {
		b.FilteredNotes = b.Notes
		return
	}

	q := strings.ToLower(query)
	b.FilteredNotes = nil
	for _, n := range b.Notes {
		if strings.Contains(strings.ToLower(n.Title), q) {
			b.FilteredNotes = append(b.FilteredNotes, n)
			continue
		}
		for _, tag := range n.Tags {
			if strings.Contains(strings.ToLower(tag), q) {
				b.FilteredNotes = append(b.FilteredNotes, n)
				break
			}
		}
	}
	if b.Selected >= len(b.FilteredNotes) {
		b.Selected = 0
	}
}

// SelectNext sposta la selezione in giù.
func (b *Browser) SelectNext() {
	if b.Selected < len(b.FilteredNotes)-1 {
		b.Selected++
	}
}

// SelectPrev sposta la selezione in su.
func (b *Browser) SelectPrev() {
	if b.Selected > 0 {
		b.Selected--
	}
}

// Current restituisce la nota selezionata.
func (b *Browser) Current() *types.Note {
	if b.Selected < len(b.FilteredNotes) {
		return b.FilteredNotes[b.Selected]
	}
	return nil
}

// Filter è un alias di FilterNotes per compatibilità con tui.go.
func (b *Browser) Filter(query string) {
	b.FilterNotes(query)
}