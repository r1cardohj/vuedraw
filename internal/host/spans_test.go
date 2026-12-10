package host

import (
	"testing"

	"github.com/r1cardohj/vuedraw/internal/text"
	"github.com/r1cardohj/vuedraw/internal/ui"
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

func TestJSONSpansDecodeDecorationFlags(t *testing.T) {
	js := jsonSpansOf(`[{"end":4},{"end":9,"underline":true},{"end":14,"strikethrough":true},{"end":20,"underline":true,"strikethrough":true}]`)
	if len(js) != 4 {
		t.Fatalf("spans = %d", len(js))
	}
	if js[0].Underline || js[0].Strikethrough {
		t.Fatalf("plain span decorated: %+v", js[0])
	}
	if !js[1].Underline || js[1].Strikethrough {
		t.Fatalf("underline span = %+v", js[1])
	}
	if js[2].Underline || !js[2].Strikethrough {
		t.Fatalf("strikethrough span = %+v", js[2])
	}
	if !js[3].Underline || !js[3].Strikethrough {
		t.Fatalf("both decorations = %+v", js[3])
	}
}

func TestTextPointerOffset(t *testing.T) {
	renderer, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	if renderer.native == nil {
		t.Skip("no native text engine available")
	}
	e := ui.NewEngine(nativeMeasurer{renderer: renderer})
	e.SetViewport(ui.Size{Width: 400, Height: 100})
	node := &ui.Node{ID: 1, Type: "text", Text: "see docs now", Style: ui.Style{Wrap: true, Width: 300.0}}
	frame := e.Render([]*ui.Node{node}, 0)
	box := frame.Boxes[0]
	a, okA := e.TextPointerOffset(box, box.X+2, box.Y+8)
	b, okB := e.TextPointerOffset(box, box.X+60, box.Y+8)
	if !okA || !okB || a >= b {
		t.Fatalf("offsets = %d,%d (ok %v,%v), want ascending rune hits", a, b, okA, okB)
	}
}
