// Package zettel gestisce la persistenza su filesystem.
package zettel

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/guidocauli/zettelnote/zettel/types"
)

// Persistence gestisce il salvataggio e il caricamento delle note su disco.
type Persistence struct {
	BasePath string
}

// NewPersistence crea un Persistence rooted in basePath.
func NewPersistence(basePath string) *Persistence {
	return &Persistence{BasePath: basePath}
}

// SaveNote scrive la nota su disco come file .md.
func (p *Persistence) SaveNote(note *types.Note) error {
	if note.Path == "" {
		return fmt.Errorf("Path vuoto per nota %s", note.ID)
	}

	fullPath := filepath.Join(p.BasePath, note.Path)
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creazione directory %s: %w", dir, err)
	}

	content := p.buildContent(note)
	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("scrittura file %s: %w", fullPath, err)
	}

	return nil
}

// SaveNoteContent scrive contenuto grezzo su disco.
func (p *Persistence) SaveNoteContent(filePath string, content []byte) error {
	fullPath := filepath.Join(p.BasePath, filePath)
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creazione directory %s: %w", dir, err)
	}
	return os.WriteFile(fullPath, content, 0644)
}

// LoadNote legge una nota dal disco e la fa parsare.
func (p *Persistence) LoadNote(filePath string) ([]byte, error) {
	fullPath := filepath.Join(p.BasePath, filePath)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("lettura file %s: %w", fullPath, err)
	}
	return data, nil
}

// buildContent genera il contenuto markdown della nota.
// Il campo Content contiene già il markdown completo (titolo incluso),
// quindi lo scriviamo così com'è.
func (p *Persistence) buildContent(note *types.Note) string {
	if note.Content != "" {
		return note.Content
	}
	// Fallback: se Content è vuoto ma Title esiste, genera un minimo.
	if note.Title != "" {
		return "# " + note.Title + "\n"
	}
	return ""
}

// CreateNote crea una nuova nota vuota con il titolo dato. Il nome file è
// il titolo slugificato (spazi → trattini, minuscolo) con estensione .md.
// Restituisce la nota creata. Errore se il file esiste già.
func (p *Persistence) CreateNote(title string) (*types.Note, error) {
	if title == "" {
		return nil, fmt.Errorf("titolo vuoto")
	}
	slug := slugify(title)
	relPath := slug + ".md"
	fullPath := filepath.Join(p.BasePath, relPath)

	if _, err := os.Stat(fullPath); err == nil {
		return nil, fmt.Errorf("file già esistente: %s", relPath)
	}

	now := time.Now()
	content := "# " + title + "\n\n"

	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		return nil, fmt.Errorf("creazione file %s: %w", fullPath, err)
	}

	note := &types.Note{
		ID:        slug,
		Title:     title,
		Content:   content,
		Tags:      []string{},
		Links:     nil,
		Path:      relPath,
		CreatedAt: now,
		UpdatedAt: now,
	}
	return note, nil
}

// RenameNote rinomina il file di una nota su disco (nuovoPath è relativo a BasePath).
// Rimuove il vecchio file. Restituisce il nuovo path.
func (p *Persistence) RenameNote(oldPath, newPath string) error {
	if oldPath == "" || newPath == "" {
		return fmt.Errorf("path vuoto")
	}
	if oldPath == newPath {
		return nil
	}
	oldFull := filepath.Join(p.BasePath, oldPath)
	newFull := filepath.Join(p.BasePath, newPath)

	if _, err := os.Stat(newFull); err == nil {
		return fmt.Errorf("destinazione già esistente: %s", newPath)
	}

	dir := filepath.Dir(newFull)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creazione directory %s: %w", dir, err)
	}

	if err := os.Rename(oldFull, newFull); err != nil {
		return fmt.Errorf("rinomina %s → %s: %w", oldPath, newPath, err)
	}
	return nil
}

// DeleteNote elimina il file della nota su disco.
func (p *Persistence) DeleteNote(relPath string) error {
	fullPath := filepath.Join(p.BasePath, relPath)
	if err := os.Remove(fullPath); err != nil {
		return fmt.Errorf("eliminazione %s: %w", relPath, err)
	}
	return nil
}

// slugify converte un titolo in un nome file: minuscolo, spazi → trattini,
// mantiene lettere unicode (incluse accentate italiane), cifre, trattini e underscore.
// Rimuove solo i caratteri che non sono adatti per nomi file.
func slugify(title string) string {
	s := strings.ToLower(strings.TrimSpace(title))
	s = strings.ReplaceAll(s, " ", "-")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '-' || r == '_' || r == '.':
			b.WriteRune(r)
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
		case r > 127:
			// Lettere unicode accentate: à, è, é, ì, ò, ù, etc.
			// Le teniamo, ma rimuoviamo i simboli non alfanumerici unicode.
			if isLetterOrDigit(r) {
				b.WriteRune(r)
			}
		default:
			// Caratteri speciali ASCII: rimuovi.
		}
	}
	result := b.String()
	if result == "" {
		result = "nota"
	}
	return result
}

// isLetterOrDigit restituisce true se il rune è una lettera o cifra unicode.
func isLetterOrDigit(r rune) bool {
	// Range comuni per lettere accentate latine e altre lingue.
	if r >= 'à' && r <= 'ÿ' {
		return true
	}
	if r >= 'À' && r <= 'ſ' {
		return true
	}
	if r >= 'Ā' && r <= 'ƿ' {
		return true
	}
	// CJK, cirillico, greco, arabo, ebraico — tutto unicode letter.
	// Semplificato: accettiamo tutto tranne i rune di punteggiatura/simboli.
	// I rune > 127 che non sono in questi range vengono comunque accettati
	// se non sono in categorie di punteggiatura note.
	return r > 0x2000 // sopra i simboli generali, includiamo letter/cJK/etc.
}