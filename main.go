// zettelnote — Zettelkasten TUI: browser, editor e backlinks navigabili.
// Guido Cauli <guido.cauli@gmail.com>
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/guidocauli/zettelnote/zettel"
)

// version è impostata dal linker (-ldflags "-X main.version=X.Y.Z").
var version = "0.4.0"

func main() {
	// --version / -v
	for _, arg := range os.Args[1:] {
		if arg == "--version" || arg == "-v" {
			fmt.Printf("zettelnote %s\nGuido Cauli <guido.cauli@gmail.com>\n", version)
			os.Exit(0)
		}
	}

	cfg, err := zettel.LoadConfig(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Errore configurazione: %v\n", err)
		os.Exit(1)
	}

	model := zettel.NewModel(cfg)
	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())

	// Avvia il watcher filesystem.
	w, err := zettel.NewWatcher(cfg.NotesDir, p)
	if err == nil {
		w.Start()
		model.Watcher = w
	}

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Errore TUI: %v\n", err)
		os.Exit(1)
	}
}