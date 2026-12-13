// Package zettel gestisce l'indicizzazione e la persistenza delle note.
package zettel

import (
	"sort"
	"strings"
	"sync"

	"github.com/guidocauli/zettelnote/zettel/types"
)

// NoteIndex mantiene le note in memoria e calcola i backlinks bidirezionali.
// Safe per letture concorrenti; Add/Remove/BatchUpdateLinks non sono mutexati
// (uso singolo-goroutine nel TUI).
type NoteIndex struct {
	mu     sync.RWMutex
	notes  map[string]*types.Note // ID -> Note
	titles map[string]string      // Title (lowercase) -> ID
}

// NewNoteIndex crea un indice vuoto.
func NewNoteIndex() *NoteIndex {
	return &NoteIndex{
		notes:  make(map[string]*types.Note),
		titles: make(map[string]string),
	}
}

// Clear svuota l'indice.
func (idx *NoteIndex) Clear() {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	idx.notes = make(map[string]*types.Note)
	idx.titles = make(map[string]string)
}

// Add inserisce o aggiorna una nota, rimuovendo il vecchio title se presente.
func (idx *NoteIndex) Add(note *types.Note) {
	if note == nil {
		return
	}
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if old, exists := idx.notes[note.ID]; exists {
		delete(idx.titles, strings.ToLower(old.Title))
	}
	idx.notes[note.ID] = note
	if note.Title != "" {
		idx.titles[strings.ToLower(note.Title)] = note.ID
	}
}

// UpdateNote è un alias di Add.
func (idx *NoteIndex) UpdateNote(note *types.Note) {
	idx.Add(note)
}

// Remove elimina una nota dall'indice.
func (idx *NoteIndex) Remove(id string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	if note, ok := idx.notes[id]; ok {
		delete(idx.titles, strings.ToLower(note.Title))
		delete(idx.notes, id)
	}
}

// GetNote restituisce la nota per ID.
func (idx *NoteIndex) GetNote(id string) (*types.Note, bool) {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	n, ok := idx.notes[id]
	return n, ok
}

// GetNoteByID è un alias di GetNote.
func (idx *NoteIndex) GetNoteByID(id string) (*types.Note, bool) {
	return idx.GetNote(id)
}

// GetByTitle restituisce la nota per titolo (case-insensitive).
func (idx *NoteIndex) GetByTitle(title string) (*types.Note, bool) {
	idx.mu.RLock()
	id, ok := idx.titles[strings.ToLower(title)]
	idx.mu.RUnlock()
	if !ok {
		return nil, false
	}
	return idx.GetNote(id)
}

// GetBacklinks restituisce le note sorgente che linkano a id, ordinate per titolo.
func (idx *NoteIndex) GetBacklinks(id string) []*types.Note {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	var result []*types.Note
	for _, n := range idx.notes {
		for _, link := range n.Links {
			if link.ResolvedID == id {
				result = append(result, n)
				break
			}
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Title < result[j].Title
	})
	return result
}

// GetForwardLinks restituisce le note puntate da id.
func (idx *NoteIndex) GetForwardLinks(id string) []*types.Note {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	src, ok := idx.notes[id]
	if !ok {
		return nil
	}
	var result []*types.Note
	seen := make(map[string]bool)
	for _, link := range src.Links {
		tid := link.ResolvedID
		if tid == "" {
			continue
		}
		if seen[tid] {
			continue
		}
		seen[tid] = true
		if t, ok := idx.notes[tid]; ok {
			result = append(result, t)
		}
	}
	return result
}

// GetAllNotes restituisce tutte le note (ordine non garantito).
func (idx *NoteIndex) GetAllNotes() []*types.Note {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	result := make([]*types.Note, 0, len(idx.notes))
	for _, n := range idx.notes {
		result = append(result, n)
	}
	return result
}

// Count restituisce il numero di note indicizzate.
func (idx *NoteIndex) Count() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.notes)
}

// ResolveLink risolve un link al suo target ID usando prima il titolo
// esplicito, poi l'Href (senza estensione). Restituisce "" se non trovato.
func (idx *NoteIndex) ResolveLink(link types.Link) string {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.resolveLinkLocked(link)
}

// resolveLinkLocked è la logica di risoluzione senza lock (da chiamare
// tenendo già il lock).
func (idx *NoteIndex) resolveLinkLocked(link types.Link) string {
	if link.Title != "" {
		if id, ok := idx.titles[strings.ToLower(link.Title)]; ok {
			return id
		}
	}
	if link.Href != "" {
		if _, ok := idx.notes[link.Href]; ok {
			return link.Href
		}
		trimmed := strings.TrimSuffix(link.Href, ".md")
		if _, ok := idx.notes[trimmed]; ok {
			return trimmed
		}
		if id, ok := idx.titles[strings.ToLower(link.Href)]; ok {
			return id
		}
	}
	return ""
}

// BatchUpdateLinks ricalcola i link forward (ResolvedID/ResolvedTitle) e i
// backlinks di tutte le note. Va chiamato dopo che tutte le note sono state
// caricate con Add().
func (idx *NoteIndex) BatchUpdateLinks() error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	// Reset: azzera risoluzione e backlinks, conserva i link estratti dal parser.
	for _, n := range idx.notes {
		for i := range n.Links {
			n.Links[i].ResolvedID = ""
			n.Links[i].ResolvedTitle = ""
			n.Links[i].Href = ""
		}
		n.Backlinks = nil
	}

	// Costruisci forward link e backlink
	for srcID, src := range idx.notes {
		for i := range src.Links {
			link := &src.Links[i]
			targetID := idx.resolveLinkLocked(*link)
			if targetID == "" {
				continue
			}
			link.ResolvedID = targetID
			target := idx.notes[targetID]
			if target == nil {
				continue
			}
			link.ResolvedTitle = target.Title
			link.Href = target.Path

			target.Backlinks = append(target.Backlinks, types.ResolvedLink{
				Link:          *link,
				SourceID:      srcID,
				SourcePath:    src.Path,
				TargetID:      targetID,
				TargetPath:    target.Path,
				ResolvedTitle: target.Title,
			})
		}
	}
	return nil
}