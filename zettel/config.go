// Package zettel — configurazione dell'applicazione.
// Guido Cauli <guido.cauli@gmail.com>
package zettel

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config contiene la configurazione globale.
type Config struct {
	NotesDir string // directory radice delle note .md
}

// configFileName è il nome del file di config dentro la directory config.
const configFileName = "config.yaml"

// LoadConfig risolve la directory delle note con questa priorità:
//  1. Flag -dir (da命令行)
//  2. Variabile d'ambiente ZETTEL_NOTES_DIR
//  3. File ~/.config/zettel/config.yaml (chiave: notes_dir)
//  4. Default: ./notes
//
// flags.Args() è l'array di argomenti dopo il nome del programma.
// Se il primo argomento non inizia con '-', viene usato come shorthand
// posizionale per -dir (retrocompatibilità).
func LoadConfig(args []string) (*Config, error) {
	fs := flag.NewFlagSet("zettel", flag.ContinueOnError)
	dirFlag := fs.String("dir", "", "directory delle note .md")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Zettelkasten TUI — browser, editor e backlinks navigabili.\n")
		fmt.Fprintf(os.Stderr, "Guido Cauli <guido.cauli@gmail.com>\n\n")
		fmt.Fprintf(os.Stderr, "Uso:\n")
		fmt.Fprintf(os.Stderr, "  zettel [-dir PERCORSO] [PERCORSO]\n\n")
		fmt.Fprintf(os.Stderr, "Opzioni:\n")
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nPriorità di risoluzione directory:\n")
		fmt.Fprintf(os.Stderr, "  1. Flag -dir o argomento posizionale\n")
		fmt.Fprintf(os.Stderr, "  2. Variabile ZETTEL_NOTES_DIR\n")
		fmt.Fprintf(os.Stderr, "  3. File ~/.config/zettel/config.yaml (chiave: notes_dir)\n")
		fmt.Fprintf(os.Stderr, "  4. Default: directory corrente\n")
	}

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	dir := *dirFlag

	// Shorthand posizionale: se il primo argomento non è un flag, usalo come dir.
	if dir == "" && fs.NArg() > 0 {
		dir = fs.Arg(0)
	}

	// Variabile d'ambiente.
	if dir == "" {
		dir = os.Getenv("ZETTEL_NOTES_DIR")
	}

	// File di config.
	if dir == "" {
		dir = readConfigFile()
	}

	// Default: directory corrente.
	if dir == "" {
		dir = "."
	}

	// Espandi ~ e risolti percorso assoluto.
	dir = expandTilde(dir)
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("percorso non valido %q: %w", dir, err)
	}

	// Verifica che la directory esista e sia leggibile.
	info, err := os.Stat(absDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("directory note non trovata: %s\n"+
				"Crealala con: mkdir -p %s\n"+
				"Oppure imposta ZETTEL_NOTES_DIR o usa -dir PERCORSO", absDir, absDir)
		}
		return nil, fmt.Errorf("errore accesso a %s: %w", absDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s non è una directory", absDir)
	}

	return &Config{NotesDir: absDir}, nil
}

// DefaultConfig restituisce la config di default (retrocompatibilità).
func DefaultConfig() Config {
	dir := os.Getenv("ZETTEL_NOTES_DIR")
	if dir == "" {
		dir = "."
	}
	return Config{NotesDir: dir}
}

// readConfigFile legge ~/.config/zettel/config.yaml e restituisce il valore
// di notes_dir, o "" se il file non esiste o non contiene la chiave.
func readConfigFile() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	path := filepath.Join(home, ".config", "zettel", configFileName)

	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Salta commenti e righe vuote.
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Cerca "notes_dir: valore" o "notes_dir: \"valore\"".
		if strings.HasPrefix(line, "notes_dir:") {
			val := strings.TrimSpace(strings.TrimPrefix(line, "notes_dir:"))
			// Rimuovi virgolette eventuali.
			val = strings.Trim(val, "\"'")
			if val != "" {
				return val
			}
		}
	}
	return ""
}

// expandTilde sostituisce ~ con la home directory.
func expandTilde(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path
		}
		if path == "~" {
			return home
		}
		return filepath.Join(home, path[2:])
	}
	return path
}