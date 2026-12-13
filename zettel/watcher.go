// Package zettel — watcher filesystem per aggiornamento incrementale.
package zettel

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	tea "github.com/charmbracelet/bubbletea"
)

// NotesChangedMsg è il messaggio inviato al Model quando la directory note cambia.
type NotesChangedMsg struct {
	// Paths contiene i file .md modificati/creati/cancellati.
	Paths []string
}

// Watcher ascolta la directory delle note e invia NotesChangedMsg al program.
type Watcher struct {
	watcher *fsnotify.Watcher
	program *tea.Program
	root    string
	debounce time.Duration
	stop    chan struct{}
}

// NewWatcher crea un watcher per rootDir che notifica il program bubbletea.
func NewWatcher(rootDir string, program *tea.Program) (*Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	// Registra la directory principale e tutte le sottodirectory.
	if err := addRecursive(w, rootDir); err != nil {
		w.Close()
		return nil, err
	}

	return &Watcher{
		watcher:  w,
		program:  program,
		root:     rootDir,
		debounce: 300 * time.Millisecond,
		stop:     make(chan struct{}),
	}, nil
}

// Start avvia il loop di ascolto in un goroutine separato.
func (w *Watcher) Start() {
	go w.loop()
}

// Close ferma il watcher e chiude fsnotify.
func (w *Watcher) Close() {
	close(w.stop)
	w.watcher.Close()
}

// loop è il goroutine principale: ascolta eventi, fa debounce, notifica.
func (w *Watcher) loop() {
	// pending accumula i path modificati durante la finestra di debounce.
	pending := make(map[string]bool)
	var timer *time.Timer

	for {
		select {
		case <-w.stop:
			return

		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}

			// Ignora file non-markdown.
			if !strings.HasSuffix(strings.ToLower(event.Name), ".md") {
				continue
			}

			// Ignora eventi di scrittura parziali (Write senza Create/Rename/Remove).
			// In realtà li prendiamo tutti: il debounce li raggruppa.
			pending[event.Name] = true

			// Reset del timer di debounce.
			if timer != nil {
				timer.Stop()
			}
			timer = time.AfterFunc(w.debounce, func() {
				paths := make([]string, 0, len(pending))
				for p := range pending {
					paths = append(paths, p)
				}
				pending = make(map[string]bool)
				w.program.Send(NotesChangedMsg{Paths: paths})
			})

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("watcher error: %v", err)
		}
	}
}

// addRecursive aggiunge la directory e tutte le sottodirectory al watcher.
func addRecursive(w *fsnotify.Watcher, root string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return w.Add(path)
		}
		return nil
	})
}