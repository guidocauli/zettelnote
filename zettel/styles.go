// Package zettel — schema colori e stili per la TUI e il rendering markdown.
// Guido Cauli <guido.cauli@gmail.com>
package zettel

import (
	"github.com/charmbracelet/lipgloss"
)

// ── Palette: Catppuccin Mocha (ispirata, adattata per terminale) ──
const (
	ColorBase      = "#1e1e2e" // sfondo (non usato direttamente, il terminale lo gestisce)
	ColorText      = "#cdd6f4" // testo normale
	ColorSubtext   = "#a6adc8" // testo secondario
	ColorOverlay   = "#6c7086" // separatori, placeholder
	ColorSurface0  = "#313244" // superfice card
	ColorSurface1  = "#45475a" // superfice hover
	ColorBlue      = "#89b4fa" // link, heading h1
	ColorLavender  = "#b4befe" // heading h2, selezione
	ColorMauve     = "#cba6f7" // heading h3, accento
	ColorGreen     = "#a6e3a1" // code inline, tag
	ColorPeach     = "#fab387" // bold, strong
	ColorRed       = "#f38ba8" // errori
	ColorYellow    = "#f9e2af" // warning, status
	ColorTeal      = "#94e2d5" // code block, keyword
)

// ── Stili lipgloss per i pannelli TUI ──

var (
	// Pannello browser (sinistra).
	BrowserTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(ColorBlue))

	BrowserSelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(ColorMauve))

	BrowserNormalStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(ColorText))

	BrowserSeparatorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(ColorOverlay))

	// Pannello editor (destra).
	EditorTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(ColorLavender))

	EditorSeparatorStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(ColorOverlay))

	EditorTagStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorGreen)).
			Italic(true)

	BacklinkSelStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(ColorBlue))

	BacklinkNormStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(ColorSubtext))

	// Status bar.
	StatusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorOverlay)).
			Italic(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorRed)).
			Bold(true)

	// Search bar.
	SearchPromptStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(ColorYellow)).
				Bold(true)

	SearchTextStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorText))
)

// ── Glamour style JSON: schema "Zettel" basato su Catppuccin Mocha ──

const zettelGlamourStyleJSON = `{
  "document": {
    "block_prefix": "\n",
    "block_suffix": "\n",
    "color": "` + ColorText + `",
    "margin": 2
  },
  "block_quote": {
    "color": "` + ColorSubtext + `",
    "italic": true,
    "indent": 2,
    "indent_token": "│ "
  },
  "paragraph": {},
  "list": {
    "color": "` + ColorText + `",
    "level_indent": 2
  },
  "heading": {
    "block_suffix": "\n",
    "bold": true
  },
  "h1": {
    "prefix": "# ",
    "color": "` + ColorBlue + `",
    "bold": true,
    "underline": true
  },
  "h2": {
    "prefix": "## ",
    "color": "` + ColorLavender + `"
  },
  "h3": {
    "prefix": "### ",
    "color": "` + ColorMauve + `"
  },
  "h4": {
    "prefix": "#### ",
    "color": "` + ColorPeach + `"
  },
  "h5": {
    "prefix": "##### ",
    "color": "` + ColorTeal + `"
  },
  "h6": {
    "prefix": "###### ",
    "color": "` + ColorSubtext + `"
  },
  "text": {},
  "strikethrough": {
    "crossed_out": true
  },
  "emph": {
    "color": "` + ColorYellow + `",
    "italic": true
  },
  "strong": {
    "color": "` + ColorPeach + `",
    "bold": true
  },
  "hr": {
    "color": "` + ColorOverlay + `",
    "format": "\n────────\n"
  },
  "item": {
    "block_prefix": "• "
  },
  "enumeration": {
    "block_prefix": ". ",
    "color": "` + ColorBlue + `"
  },
  "task": {
    "ticked": "[✓] ",
    "unticked": "[ ] "
  },
  "link": {
    "color": "` + ColorBlue + `",
    "underline": true
  },
  "link_text": {
    "color": "` + ColorTeal + `"
  },
  "image": {
    "color": "` + ColorBlue + `",
    "underline": true
  },
  "image_text": {
    "color": "` + ColorTeal + `",
    "format": "📷 {{.text}} →"
  },
  "code": {
    "color": "` + ColorGreen + `"
  },
  "code_block": {
    "color": "` + ColorTeal + `",
    "margin": 2,
    "chroma": {
      "text": {
        "color": "` + ColorText + `"
      },
      "error": {
        "color": "` + ColorText + `",
        "background_color": "` + ColorRed + `"
      },
      "comment": {
        "color": "` + ColorOverlay + `"
      },
      "comment_preproc": {
        "color": "` + ColorTeal + `"
      },
      "keyword": {
        "color": "` + ColorMauve + `"
      },
      "keyword_reserved": {
        "color": "` + ColorMauve + `"
      },
      "keyword_namespace": {
        "color": "` + ColorMauve + `"
      },
      "keyword_type": {
        "color": "` + ColorBlue + `"
      },
      "operator": {
        "color": "` + ColorTeal + `"
      },
      "punctuation": {
        "color": "` + ColorText + `"
      },
      "name": {
        "color": "` + ColorBlue + `"
      },
      "name_builtin": {
        "color": "` + ColorBlue + `"
      },
      "name_tag": {
        "color": "` + ColorMauve + `"
      },
      "name_attribute": {
        "color": "` + ColorGreen + `"
      },
      "name_class": {
        "color": "` + ColorBlue + `"
      },
      "name_constant": {
        "color": "` + ColorPeach + `"
      },
      "name_decorator": {
        "color": "` + ColorGreen + `"
      },
      "name_function": {
        "color": "` + ColorGreen + `"
      },
      "literal_number": {
        "color": "` + ColorPeach + `"
      },
      "literal_string": {
        "color": "` + ColorGreen + `"
      },
      "literal_string_escape": {
        "color": "` + ColorTeal + `"
      },
      "generic_deleted": {
        "color": "` + ColorRed + `"
      },
      "generic_emph": {
        "italic": true
      },
      "generic_inserted": {
        "color": "` + ColorGreen + `"
      },
      "generic_strong": {
        "bold": true
      },
      "generic_subheading": {
        "color": "` + ColorLavender + `"
      },
      "background": {
        "background_color": "` + ColorBase + `"
      }
    }
  },
  "table": {},
  "definition_list": {},
  "definition_term": {},
  "definition_description": {
    "block_prefix": "\n↳ "
  },
  "html_block": {},
  "html_span": {}
}`

// ZettelGlamourJSON restituisce lo stile JSON per glamour.
func ZettelGlamourJSON() []byte {
	return []byte(zettelGlamourStyleJSON)
}