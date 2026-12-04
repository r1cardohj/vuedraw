package host

import (
	"testing"

	"github.com/r1cardohj/vuedraw/internal/text"
)

func TestSpansRenderStyledRuns(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	spans := spansFromJSON(`[{"end":4,"weight":700},{"end":11,"italic":true}]`)
	if spans == "" {
		t.Fatal("spans not encoded")
	}
	layout := renderer.native.Layout(text.Params{Text: "bold italic rest", Style: textStyle(16, 400, 0), Spans: spans})
	if len(layout.Lines) == 0 || len(layout.Lines[0].Glyphs) < 13 {
		t.Fatalf("layout lines = %d", len(layout.Lines))
	}
	g := layout.Lines[0].Glyphs
	if g[0].Font == g[12].Font {
		t.Fatal("bold run uses the regular face")
	}
	if g[5].Font == g[12].Font {
		t.Fatal("italic run uses the regular face")
	}
	if g[0].Font == g[5].Font {
		t.Fatal("bold and italic runs share a face")
	}
	italicStyle := textStyle(16, 400, 0)
	italicStyle.Italic = true
	allItalic := renderer.native.Layout(text.Params{Text: "bold italic rest", Style: italicStyle})
	if g[5].Font != allItalic.Lines[0].Glyphs[5].Font {
		t.Fatal("italic span falls back to a different face than the system italic")
	}
	allBold := renderer.native.Layout(text.Params{Text: "bold italic rest", Style: textStyle(16, 700, 0)})
	if g[0].Font != allBold.Lines[0].Glyphs[0].Font {
		t.Fatal("bold span does not use the system bold face")
	}
	if spansFromJSON("not json") != "" {
		t.Fatal("invalid span json accepted")
	}
}
