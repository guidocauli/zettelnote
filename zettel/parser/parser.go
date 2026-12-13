// Package parser estrae wiki-link e tag dal contenuto markdown.
package parser

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/guidocauli/zettelnote/zettel/types"
)

var (
	wikiLinkRegex = regexp.MustCompile(`\[\[([^\]|]+)(?:\|([^\]]+))?\]\]`)
	tagRegex      = regexp.MustCompile(`(?:^|\s)#([a-zA-Z0-9_-]+)`)
	titleRegex    = regexp.MustCompile(`(?m)^#\s+(.+)`)
)

// ParseNote analizza il contenuto grezzo e popola Links, Tags, Title.
// Il parametro idx è accettato per compatibilità con il loader ma non usato
// (la risoluzione dei link avviene in NoteIndex.RebuildIndex).
func ParseNote(raw, relPath string, idx interface{}) *types.Note {
	// Estrai ID dal path: filename senza estensione.
	id := strings.TrimSuffix(filepath.Base(relPath), filepath.Ext(relPath))

	// Estrai titolo: primo heading markdown o fallback al filename.
	title := id
	if m := titleRegex.FindStringSubmatch(raw); len(m) > 1 {
		title = strings.TrimSpace(m[1])
	}

	// Estrai tag.
	tags := extractTags(raw)

	// Estrai wiki-link.
	links := extractLinks(raw)

	note := &types.Note{
		ID:      id,
		Title:   title,
		Content: raw,
		Tags:    tags,
		Links:   links,
		Path:    relPath,
	}

	return note
}

// extractTags trova tutti i #tag nel contenuto.
func extractTags(raw string) []string {
	matches := tagRegex.FindAllStringSubmatch(raw, -1)
	seen := make(map[string]bool)
	tags := make([]string, 0, len(matches))
	for _, m := range matches {
		tag := strings.ToLower(m[1])
		if !seen[tag] {
			seen[tag] = true
			tags = append(tags, tag)
		}
	}
	return tags
}

// extractLinks trova tutti i [[wiki-link]] nel contenuto.
func extractLinks(raw string) []types.Link {
	matches := wikiLinkRegex.FindAllStringSubmatch(raw, -1)
	links := make([]types.Link, 0, len(matches))
	for _, m := range matches {
		title := strings.TrimSpace(m[1])
		display := title
		if m[2] != "" {
			display = strings.TrimSpace(m[2])
		}
		links = append(links, types.Link{
			Raw:   "[[" + title + "]]",
			Title: title,
			Type:  "wiki",
		})
		_ = display // display usato solo per rendering, non nell'estrazione
	}
	return links
}