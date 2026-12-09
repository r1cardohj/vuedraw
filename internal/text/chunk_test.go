package text

import (
	"fmt"
	"strings"
	"testing"
)

func markdownFixture(lines int) string {
	var b strings.Builder
	for i := 0; i < lines; i++ {
		switch i % 5 {
		case 0:
			fmt.Fprintf(&b, "## Heading %d\n\n", i)
		case 1:
			fmt.Fprintf(&b, "Paragraph %d with enough words to wrap at a typical editor width for markdown source.\n\n", i)
		case 2:
			fmt.Fprintf(&b, "- list item %d one\n- list item %d two\n\n", i, i)
		case 3:
			fmt.Fprintf(&b, "```\ncode block line %d\nmore code\n```\n\n", i)
		default:
			fmt.Fprintf(&b, "Plain line %d trailing text for measure.\n", i)
		}
	}
	return b.String()
}

func withChunkRunes(t *testing.T, n int) {
	t.Helper()
	was := chunkRunes
	chunkRunes = n
	t.Cleanup(func() { chunkRunes = was })
}

func linesDigest(l *Layout) string {
	var b strings.Builder
	for _, ln := range l.Lines {
		fmt.Fprintf(&b, "%d-%d@%.2f/%.2f ", ln.Start, ln.End, ln.Y, ln.Height)
	}
	return b.String()
}

func TestSplitDocumentChunks(t *testing.T) {
	text := strings.Repeat("abcd\n", 1000) // 5000 runes
	parts := splitDocumentChunks(text, 2048)
	if len(parts) < 2 {
		t.Fatalf("expected multiple chunks, got %d", len(parts))
	}
	joined := strings.Join(parts, "")
	if joined != text {
		t.Fatalf("chunks do not rejoin: %d vs %d bytes", len(joined), len(text))
	}
	runes := 0
	for i, p := range parts {
		n := len([]rune(p))
		runes += n
		if i+1 < len(parts) && !strings.HasSuffix(p, "\n") {
			t.Fatalf("chunk %d does not end on a paragraph boundary", i)
		}
		if i+1 < len(parts) && n > 2048+10 {
			// Allow a long paragraph to overrun; short lines should not.
			t.Fatalf("chunk %d has %d runes", i, n)
		}
	}
	if runes != len([]rune(text)) {
		t.Fatalf("rune count %d != %d", runes, len([]rune(text)))
	}
}

func TestSplitDocumentChunksKeepsLongParagraph(t *testing.T) {
	para := strings.Repeat("word ", 3000) // no newlines
	text := para + "\n" + "tail\n"
	parts := splitDocumentChunks(text, 2048)
	if len(parts) < 2 {
		t.Fatalf("expected split after long paragraph, got %d", len(parts))
	}
	if parts[0] != para+"\n" {
		t.Fatalf("long paragraph was split mid-wrap: first chunk %d runes", len([]rune(parts[0])))
	}
}

func TestChunkedDocumentMatchesWholeLayout(t *testing.T) {
	withChunkRunes(t, 512)
	s := newSystem()
	doc := markdownFixture(400)
	p := Params{Text: doc, Style: Style{Size: 16}, Width: 480, KeepSpaces: true}
	if !documentChunks(p) {
		t.Fatal("fixture should document-chunk")
	}
	parts := splitDocumentChunks(doc, chunkRunes)
	if len(parts) < 2 {
		t.Fatalf("expected chunks, got %d", len(parts))
	}

	chunked := s.Layout(p)
	whole := s.Shape(p)
	if len(chunked.Lines) != len(whole.Lines) {
		t.Fatalf("line count chunked %d whole %d", len(chunked.Lines), len(whole.Lines))
	}
	for i := range chunked.Lines {
		c, w := chunked.Lines[i], whole.Lines[i]
		if c.Start != w.Start || c.End != w.End || !near32(c.Y, w.Y) || !near32(c.Height, w.Height) || !near32(c.Width, w.Width) || !near32(c.X, w.X) || !near32(c.Baseline, w.Baseline) {
			t.Fatalf("line %d chunked %d-%d@%.4f/%.4f x=%.4f w=%.4f bl=%.4f\nwhole   %d-%d@%.4f/%.4f x=%.4f w=%.4f bl=%.4f",
				i, c.Start, c.End, c.Y, c.Height, c.X, c.Width, c.Baseline,
				w.Start, w.End, w.Y, w.Height, w.X, w.Width, w.Baseline)
		}
		if len(c.Glyphs) != len(w.Glyphs) {
			t.Fatalf("line %d glyph count chunked %d whole %d", i, len(c.Glyphs), len(w.Glyphs))
		}
		for j := range c.Glyphs {
			cg, wg := c.Glyphs[j], w.Glyphs[j]
			if cg.Cluster != wg.Cluster || !near32(cg.X, wg.X) || !near32(cg.Y, wg.Y) || !near32(cg.Advance, wg.Advance) {
				t.Fatalf("line %d glyph %d chunked c=%d (%.4f,%.4f)+%.4f whole c=%d (%.4f,%.4f)+%.4f",
					i, j, cg.Cluster, cg.X, cg.Y, cg.Advance, wg.Cluster, wg.X, wg.Y, wg.Advance)
			}
		}
	}
	if !near32(chunked.Width, whole.Width) || !near32(chunked.Height, whole.Height) {
		t.Fatalf("size chunked (%v,%v) whole (%v,%v)", chunked.Width, chunked.Height, whole.Width, whole.Height)
	}
	n := len(chunked.Runes)
	for i := 0; i <= n; i += max(1, n/40) {
		cx, cy, ch := chunked.Caret(i)
		wx, wy, wh := whole.Caret(i)
		if !near32(cx, wx) || !near32(cy, wy) || !near32(ch, wh) {
			t.Fatalf("caret at %d: chunked (%v,%v,%v) whole (%v,%v,%v)", i, cx, cy, ch, wx, wy, wh)
		}
	}
	for y := float32(1); y < whole.Height; y += 47 {
		for _, x := range []float32{0, 40, 200, 470} {
			if c, w := chunked.IndexAt(x, y), whole.IndexAt(x, y); c != w {
				t.Fatalf("IndexAt(%v,%v): chunked %d whole %d", x, y, c, w)
			}
		}
	}
	for _, r := range [][2]int{{0, n}, {n / 4, n / 4}, {n / 3, n/3 + 80}, {n - 50, n}} {
		cs := fmt.Sprint(chunked.Selection(r[0], r[1]))
		ws := fmt.Sprint(whole.Selection(r[0], r[1]))
		if cs != ws {
			t.Fatalf("selection %v differs:\n%s\n%s", r, cs, ws)
		}
	}
}

func TestChunkedDocumentEditReusesPieces(t *testing.T) {
	withChunkRunes(t, 512)
	s := newSystem()
	doc := markdownFixture(400)
	p := Params{Text: doc, Style: Style{Size: 16}, Width: 480, KeepSpaces: true}
	s.Layout(p)
	s.EndFrame()
	made := s.LayoutsMade()

	// Insert in the middle of the document.
	runes := []rune(doc)
	at := len(runes) / 2
	for at > 0 && runes[at] != '\n' {
		at--
	}
	edited := string(runes[:at]) + "X" + string(runes[at:])
	p.Text = edited
	s.Layout(p)
	laid := s.LayoutsMade() - made
	parts := splitDocumentChunks(edited, chunkRunes)
	if laid >= uint64(len(parts)) {
		t.Fatalf("edit reshaped %d layouts for %d chunks; expected a dirty subset", laid, len(parts))
	}
	if laid == 0 {
		t.Fatal("edit reshaped nothing")
	}

	whole := s.Shape(p)
	chunked := s.Layout(p)
	if linesDigest(chunked) != linesDigest(whole) {
		t.Fatal("after edit, chunked lines differ from whole")
	}
}

func TestChunkedDocumentSmallTextUnchanged(t *testing.T) {
	s := newSystem()
	p := Params{Text: "hello\nworld\n", Style: Style{Size: 16}, Width: 200, KeepSpaces: true}
	if documentChunks(p) {
		t.Fatal("small text should not chunk")
	}
	a := s.Layout(p)
	b := s.Shape(p)
	if linesDigest(a) != linesDigest(b) {
		t.Fatal("small layout diverged")
	}
}

func near32(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < 0.02
}
