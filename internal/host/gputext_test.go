package host

import (
	"testing"

	"github.com/r1cardohj/vuedraw/internal/text"
)

func TestGlyphBackgroundUsesInlineSpanBackground(t *testing.T) {
	command := renderCommand{Background: "#ffffff"}
	spans := []text.Span{{End: 5}, {End: 10, Background: "#eff0f1"}, {End: 20}}
	if got := glyphBackground(command, text.Glyph{Cluster: 6}, spans); got != "#eff0f1" {
		t.Fatalf("inline glyph background = %q, want #eff0f1", got)
	}
	if got := glyphBackground(command, text.Glyph{Cluster: 2}, spans); got != "#ffffff" {
		t.Fatalf("plain glyph background = %q, want #ffffff", got)
	}
}

func TestGlyphBackgroundBlendsSelectionOverInlineSpan(t *testing.T) {
	command := renderCommand{
		Background: "#ffffff", SelectionBackground: "#99caff", SelStart: 4, SelEnd: 8,
	}
	spans := []text.Span{{End: 5}, {End: 10, Background: "#eff0f1"}, {End: 20}}
	if got := glyphBackground(command, text.Glyph{Cluster: 6}, spans); got != "#8fc1f7" {
		t.Fatalf("selected inline glyph background = %q, want #8fc1f7", got)
	}
	if got := glyphBackground(command, text.Glyph{Cluster: 2}, spans); got != "#ffffff" {
		t.Fatalf("unselected plain glyph background = %q, want #ffffff", got)
	}
	command.SelStart = 0
	if got := glyphBackground(command, text.Glyph{Cluster: 2}, spans); got != "#99caff" {
		t.Fatalf("selected plain glyph background = %q, want #99caff", got)
	}
}
