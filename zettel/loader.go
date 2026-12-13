// Package zettel gestisce il caricamento e l'indicizzazione delle note.
package zettel

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/guidocauli/zettelnote/zettel/parser"
	"github.com/guidocauli/zettelnote/zettel/types"
)

// NoteLoader scansiona la directory delle note, le fa parsare e le indicizza.
type NoteLoader struct {
	Index       *NoteIndex
	Root        string
	CurrentNote *types.Note
}

// NewNoteLoader crea un loader rooted in rootDir.
func NewNoteLoader(rootDir string) (*NoteLoader, error) {
	idx := NewNoteIndex()
	loader := &NoteLoader{
		Index: idx,
		Root:  rootDir,
	}
	if err := loader.loadAllInner(); err != nil {
		return nil, err
	}
	return loader, nil
}

// LoadAll scansiona la directory corrente (senza sottodirectory), parsia tutte
// le note .md e le indicizza.
func (nl *NoteLoader) LoadAll() error {
	nl.Index.Clear()

	entries, err := os.ReadDir(nl.Root)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
			continue
		}

		path := filepath.Join(nl.Root, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		note := parser.ParseNote(string(data), entry.Name(), nl.Index)
		nl.Index.Add(note)
	}

	return nil
}

// loadAllInner è la logica di LoadAll con BatchUpdateLinks alla fine.
func (nl *NoteLoader) loadAllInner() error {
	if err := nl.LoadAll(); err != nil {
		return err
	}
	return nl.Index.BatchUpdateLinks()
}

// Reload ricarica tutte le note da disco e ricalcola i backlink.
func (nl *NoteLoader) Reload() error {
	return nl.loadAllInner()
}

// SelectNote imposta la nota corrente per ID.
func (nl *NoteLoader) SelectNote(id string) (*types.Note, bool) {
	note, ok := nl.Index.GetNote(id)
	if ok {
		nl.CurrentNote = note
	}
	return note, ok
}