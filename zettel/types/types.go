package types

import "time"

// Note represents a single zettelkasten note parsed from a markdown file.
type Note struct {
	ID         string            // unique identifier (filename without extension)
	Title      string            // extracted title (first # heading or filename)
	Content    string            // raw markdown content
	Tags       []string          // tags found in the note (#tag or [tag])
	Links      []Link            // outgoing wiki-links [[Note Title]]
	ResolvedID string            // resolved target note ID (if link was resolved)
	ResolvedTitle string         // resolved target note title
	Backlinks  []ResolvedLink    // incoming links from other notes
	Path       string            // filesystem path relative to notes dir
	CreatedAt  time.Time         // file modification time
	UpdatedAt  time.Time         // last edit time
}

// Link represents a single wiki-link found in note content.
type Link struct {
	Raw           string // raw text e.g. "[[Note Title]]"
	Title         string // extracted title e.g. "Note Title"
	Href          string // resolved href or empty
	Type          string // "wiki" or "md"
	Snippet       string // surrounding context text
	ResolvedID    string // resolved target note ID (filled by BatchUpdateLinks)
	ResolvedTitle string // resolved target title (filled by BatchUpdateLinks)
}

// ResolvedLink represents a link that has been resolved to a target note.
type ResolvedLink struct {
	Link        Link   // the original link
	SourceID    string // ID of the note containing the link
	SourcePath  string // path of the source note
	TargetID    string // ID of the target note
	TargetPath  string // path of the target note
	ResolvedTitle string // resolved title of target
}