// Package zettel — rendering markdown con glamour.
// Guido Cauli <guido.cauli@gmail.com>
package zettel

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/glamour"
)

// wikiLinkRe matche [[Note Title]] o [[Note Title|Display Text]].
var wikiLinkRe = regexp.MustCompile(`\[\[([^\]|]+)(?:\|([^\]]+))?\]\]`)

// MarkdownRenderer wrappa glamour per renderizzare markdown nel terminale.
type MarkdownRenderer struct {
	renderer *glamour.TermRenderer
}

// NewMarkdownRenderer crea un renderer con la larghezza specificata.
// width è la larghezza in colonne del pannello destro.
func NewMarkdownRenderer(width int) (*MarkdownRenderer, error) {
	r, err := glamour.NewTermRenderer(
		glamour.WithStylesFromJSONBytes(ZettelGlamourJSON()),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return nil, err
	}
	return &MarkdownRenderer{renderer: r}, nil
}

// Render converte il markdown in output ANSI stilizzato.
// I wiki-link [[Nota]] vengono convertiti in link markdown prima del rendering.
// Se il rendering fallisce, restituisce il testo raw.
func (mr *MarkdownRenderer) Render(content string, width int) string {
	// Converti wiki-link in link markdown.
	processed := ConvertWikiLinks(content)

	// Renderizza con glamour.
	out, err := mr.renderer.Render(processed)
	if err != nil {
		return processed
	}
	return out
}

// ConvertWikiLinks trasforma [[Nota]] in [Nota](nota) e
// [[Nota|Testo]] in [Testo](nota).
// Il target è il lowercase del titolo, senza spazi.
func ConvertWikiLinks(content string) string {
	return wikiLinkRe.ReplaceAllStringFunc(content, func(match string) string {
		submatches := wikiLinkRe.FindStringSubmatch(match)
		if len(submatches) < 2 {
			return match
		}
		title := submatches[1]
		display := title
		if len(submatches) > 2 && submatches[2] != "" {
			display = submatches[2]
		}
		// Slug: lowercase, spazi → trattini.
		slug := strings.ToLower(strings.ReplaceAll(title, " ", "-"))
		return "[" + display + "](#" + slug + ")"
	})
}

// RenderPlain renderizza il markdown senza glamour (fallback o edit mode).
func RenderPlain(content string) string {
	return ConvertWikiLinks(content)
}