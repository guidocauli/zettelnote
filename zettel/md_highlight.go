// Package zettel — syntax highlighting markdown per il textarea editor.
// Guido Cauli <guido.cauli@gmail.com>
package zettel

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Stili per l'highlighting inline nel textarea.
var (
	hlHeading  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorBlue))
	hlH2       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorLavender))
	hlH3       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorMauve))
	hlH4       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorPeach))
	hlWikiLink = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorLavender)).Underline(true)
	hlTag      = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorTeal))
	hlBold     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(ColorPeach))
	hlItalic   = lipgloss.NewStyle().Italic(true).Foreground(lipgloss.Color(ColorYellow))
	hlCode     = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorGreen))
	hlCodeFence = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorOverlay))
	hlListMark = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorBlue))
	hlBlockquote = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorSubtext)).Italic(true)
	hlHR       = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorOverlay))
	hlStrike   = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorOverlay)).Strikethrough(true)
)

// Regex patterns per il parsing riga-per-riga.
var (
	reHeading   = regexp.MustCompile(`^(#{1,6})\s(.+)$`)
	reWikiLink  = regexp.MustCompile(`\[\[([^\]]+)\]\]`)
	reTag       = regexp.MustCompile(`(^|\s)(#[a-zA-Z][a-zA-Z0-9_-]*)`)
	reCodeInl   = regexp.MustCompile("(`[^`]+`)")
	reBold      = regexp.MustCompile(`(\*\*(.+?)\*\*)`)
	reItalic    = regexp.MustCompile(`(\*(.+?)\*)`)
	reStrike    = regexp.MustCompile(`(~~(.+?)~~)`)
	reListUL    = regexp.MustCompile(`^(\s*)([-*+])\s(.+)$`)
	reListOL    = regexp.MustCompile(`^(\s*)(\d+\.)\s(.+)$`)
	reBlockquote = regexp.MustCompile(`^(>\s?)(.*)$`)
	reHR        = regexp.MustCompile(`^(-{3,}|\*{3,}|_{3,})$`)
	reCodeFence = regexp.MustCompile("^(`{3,}|~{3,})")
)

// inCodeBlock tiene traccia se siamo dentro un blocco di codice (``` ... ```).
type HighlightState struct {
	InCodeBlock bool
}

// NewHighlightState crea un nuovo stato per l'highlighting incrementale.
func NewHighlightState() *HighlightState {
	return &HighlightState{}
}

// HighlightLine applica l'highlighting markdown a una singola riga grezza.
// Se inCodeBlock è true, restituisce la riga intera in colore code-fence.
// Restituisce anche il nuovo stato (per gestire i blocchi di codice).
func HighlightLine(line string, state *HighlightState) string {
	// Gestione code block fence.
	if reCodeFence.MatchString(line) {
		state.InCodeBlock = !state.InCodeBlock
		return hlCodeFence.Render(line)
	}

	// Dentro un blocco di codice: tutto in verde teal.
	if state.InCodeBlock {
		return hlCode.Render(line)
	}

	// Horizontal rule.
	if reHR.MatchString(strings.TrimSpace(line)) {
		return hlHR.Render(line)
	}

	// Heading.
	if m := reHeading.FindStringSubmatch(line); m != nil {
		level := len(m[1])
		text := m[2]
		var style *lipgloss.Style
		switch level {
		case 1:
			style = &hlHeading
		case 2:
			style = &hlH2
		case 3:
			style = &hlH3
		default:
			style = &hlH4
		}
		hashes := style.Render(m[1])
		content := highlightInline(text)
		return hashes + " " + content
	}

	// Blockquote.
	if m := reBlockquote.FindStringSubmatch(line); m != nil {
		prefix := hlBlockquote.Render(m[1])
		content := highlightInline(m[2])
		return prefix + content
	}

	// List unordered.
	if m := reListUL.FindStringSubmatch(line); m != nil {
		indent := m[1]
		mark := hlListMark.Render(m[2])
		content := highlightInline(m[3])
		return indent + mark + " " + content
	}

	// List ordered.
	if m := reListOL.FindStringSubmatch(line); m != nil {
		indent := m[1]
		mark := hlListMark.Render(m[2])
		content := highlightInline(m[3])
		return indent + mark + " " + content
	}

	// Riga normale: applica highlighting inline.
	return highlightInline(line)
}

// highlightInline applica i pattern inline su un frammento di testo:
// wiki-link, tag, bold, italic, strike, code inline.
func highlightInline(text string) string {
	// Processiamo in ordine: prima estraiamo i segmenti speciali, poi rimontiamo.
	// Strategia: usiamo un approccio a sostituzione sequenziale con marker.

	result := text

	// Wiki-link [[Nota]] o [[Nota|Testo]] — proteggi per primo.
	result = reWikiLink.ReplaceAllStringFunc(result, func(match string) string {
		return hlWikiLink.Render(match)
	})

	// Inline code `code` — non processare al suo interno.
	result = reCodeInl.ReplaceAllStringFunc(result, func(match string) string {
		return hlCode.Render(match)
	})

	// Tags #tag (all'inizio o dopo spazio, ma non dopo # che è heading).
	result = reTag.ReplaceAllStringFunc(result, func(match string) string {
		// Separa il prefisso (spazio/inizio) dal tag vero e proprio.
		// Il pattern cattura "spazio#tag" o "#tag" a inizio stringa.
		parts := reTag.FindStringSubmatch(match)
		if len(parts) >= 3 {
			return parts[1] + hlTag.Render(parts[2])
		}
		return hlTag.Render(match)
	})

	// Bold **text**.
	result = reBold.ReplaceAllStringFunc(result, func(match string) string {
		inner := reBold.FindStringSubmatch(match)
		if len(inner) >= 3 {
			return hlBold.Render("**"+inner[2]+"**")
		}
		return hlBold.Render(match)
	})

	// Italic *text* (ma non dentro **).
	result = reItalic.ReplaceAllStringFunc(result, func(match string) string {
		// Evita di matchare dentro già processati **.
		if strings.Contains(match, "**") {
			return match
		}
		inner := reItalic.FindStringSubmatch(match)
		if len(inner) >= 3 {
			return hlItalic.Render("*"+inner[2]+"*")
		}
		return hlItalic.Render(match)
	})

	// Strikethrough ~~text~~.
	result = reStrike.ReplaceAllStringFunc(result, func(match string) string {
		inner := reStrike.FindStringSubmatch(match)
		if len(inner) >= 3 {
			return hlStrike.Render("~~"+inner[2]+"~~")
		}
		return hlStrike.Render(match)
	})

	return result
}

// HighlightAll applica l'highlighting a un intero documento markdown.
// Restituisce le righe processate separate da newline.
func HighlightAll(content string) string {
	lines := strings.Split(content, "\n")
	state := NewHighlightState()
	for i, line := range lines {
		lines[i] = HighlightLine(line, state)
	}
	return strings.Join(lines, "\n")
}