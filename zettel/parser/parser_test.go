package parser

import (
	"testing"
)

func TestExtractTags(t *testing.T) {
	raw := "# Hello World\n\nThis is a #golang test with #Docker and #golang again.\nNo tag here."
	tags := extractTags(raw)

	expected := []string{"golang", "docker"}
	if len(tags) != len(expected) {
		t.Fatalf("expected %d tags, got %d: %v", len(expected), len(tags), tags)
	}
	for i, e := range expected {
		if tags[i] != e {
			t.Errorf("tag[%d]: expected %q, got %q", i, e, tags[i])
		}
	}
}

func TestExtractTagsNoDuplicates(t *testing.T) {
	raw := "#test #test #other"
	tags := extractTags(raw)
	if len(tags) != 2 {
		t.Fatalf("expected 2 unique tags, got %d: %v", len(tags), tags)
	}
}

func TestExtractLinks(t *testing.T) {
	raw := "See [[Note One]] and [[Note Two|display two]] for details."
	links := extractLinks(raw)

	if len(links) != 2 {
		t.Fatalf("expected 2 links, got %d", len(links))
	}
	if links[0].Title != "Note One" {
		t.Errorf("link[0].Title: expected %q, got %q", "Note One", links[0].Title)
	}
	if links[0].Type != "wiki" {
		t.Errorf("link[0].Type: expected %q, got %q", "wiki", links[0].Type)
	}
	if links[1].Title != "Note Two" {
		t.Errorf("link[1].Title: expected %q, got %q", "Note Two", links[1].Title)
	}
}

func TestExtractLinksEmpty(t *testing.T) {
	raw := "No links here at all."
	links := extractLinks(raw)
	if len(links) != 0 {
		t.Fatalf("expected 0 links, got %d", len(links))
	}
}

func TestParseNote(t *testing.T) {
	raw := "# My Note Title\n\nSome content with [[Other Note]] and #tag1 #tag2.\n"
	note := ParseNote(raw, "my-note.md", nil)

	if note.ID != "my-note" {
		t.Errorf("ID: expected %q, got %q", "my-note", note.ID)
	}
	if note.Title != "My Note Title" {
		t.Errorf("Title: expected %q, got %q", "My Note Title", note.Title)
	}
	if note.Content != raw {
		t.Error("Content mismatch")
	}
	if note.Path != "my-note.md" {
		t.Errorf("Path: expected %q, got %q", "my-note.md", note.Path)
	}
	if len(note.Tags) != 2 {
		t.Errorf("expected 2 tags, got %d: %v", len(note.Tags), note.Tags)
	}
	if len(note.Links) != 1 {
		t.Errorf("expected 1 link, got %d", len(note.Links))
	}
}

func TestParseNoteNoTitle(t *testing.T) {
	raw := "Just content without a heading.\n"
	note := ParseNote(raw, "no-heading.md", nil)

	if note.Title != "no-heading" {
		t.Errorf("Title fallback: expected %q, got %q", "no-heading", note.Title)
	}
}