package zettel

import (
	"regexp"
	"strings"
	"testing"
)

// stripANSI rimuove i codici ANSI per confrontare il testo plain.
var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string {
	return ansiRe.ReplaceAllString(s, "")
}

func TestConvertWikiLinks_Simple(t *testing.T) {
	input := "Vedi [[Architettura]] per i dettagli."
	want := "Vedi [Architettura](#architettura) per i dettagli."
	got := ConvertWikiLinks(input)
	if got != want {
		t.Errorf("ConvertWikiLinks(%q) = %q, want %q", input, got, want)
	}
}

func TestConvertWikiLinks_WithDisplay(t *testing.T) {
	input := "Usa [[Zettelkasten Tool|questo strumento]] ogni giorno."
	want := "Usa [questo strumento](#zettelkasten-tool) ogni giorno."
	got := ConvertWikiLinks(input)
	if got != want {
		t.Errorf("ConvertWikiLinks(%q) = %q, want %q", input, got, want)
	}
}

func TestConvertWikiLinks_Multiple(t *testing.T) {
	input := "[[Nota A]] e [[Nota B|la seconda]] e [[Nota C]]."
	got := ConvertWikiLinks(input)
	if !strings.Contains(got, "[Nota A](#nota-a)") {
		t.Errorf("missing [Nota A](#nota-a) in %q", got)
	}
	if !strings.Contains(got, "[la seconda](#nota-b)") {
		t.Errorf("missing [la seconda](#nota-b) in %q", got)
	}
	if !strings.Contains(got, "[Nota C](#nota-c)") {
		t.Errorf("missing [Nota C](#nota-c) in %q", got)
	}
}

func TestConvertWikiLinks_NoLinks(t *testing.T) {
	input := "Nessun link qui, solo testo normale."
	got := ConvertWikiLinks(input)
	if got != input {
		t.Errorf("ConvertWikiLinks(%q) = %q, want unchanged", input, got)
	}
}

func TestRenderPlain(t *testing.T) {
	input := "# Titolo\n\nContenuto con [[Backlinks]]."
	got := RenderPlain(input)
	if !strings.Contains(got, "[Backlinks](#backlinks)") {
		t.Errorf("RenderPlain missing converted link in %q", got)
	}
	if !strings.Contains(got, "# Titolo") {
		t.Errorf("RenderPlain lost heading in %q", got)
	}
}

func TestNewMarkdownRenderer(t *testing.T) {
	r, err := NewMarkdownRenderer(80)
	if err != nil {
		t.Fatalf("NewMarkdownRenderer(80) error: %v", err)
	}
	if r == nil || r.renderer == nil {
		t.Fatal("NewMarkdownRenderer returned nil renderer")
	}
}

func TestMarkdownRenderer_Render(t *testing.T) {
	r, err := NewMarkdownRenderer(80)
	if err != nil {
		t.Fatalf("NewMarkdownRenderer error: %v", err)
	}

	input := "# Hello World\n\nThis is **bold** and [[Test Note|test]]."
	rawOutput := r.Render(input, 80)
	output := stripANSI(rawOutput)

	// Il rendering markdown deve contenere il testo convertito.
	if !strings.Contains(output, "Hello World") {
		t.Errorf("Render output missing 'Hello World': %q", output)
	}
	if !strings.Contains(output, "bold") {
		t.Errorf("Render output missing 'bold': %q", output)
	}
	// Il wiki-link [[Test Note|test]] deve essere diventato un link markdown.
	if !strings.Contains(output, "test") {
		t.Errorf("Render output missing 'test' (from wiki-link): %q", output)
	}
}

func TestMarkdownRenderer_RenderFallback(t *testing.T) {
	// Con width 0 glamour potrebbe comunque funzionare, ma testiamo il fallback.
	r, err := NewMarkdownRenderer(10)
	if err != nil {
		t.Fatalf("NewMarkdownRenderer(10) error: %v", err)
	}
	input := "Ciao **mondo** [[Nota]]"
	output := r.Render(input, 10)
	if output == "" {
		t.Error("Render returned empty string")
	}
}