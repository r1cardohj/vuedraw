package text

import (
	"strings"
	"testing"
)

func BenchmarkChunkedDocumentCold(b *testing.B) {
	benchChunkedDocument(b, 3000, false)
}

func BenchmarkChunkedDocumentEditMiss(b *testing.B) {
	benchChunkedDocument(b, 3000, true)
}

func BenchmarkWholeDocumentCold(b *testing.B) {
	was := chunkRunes
	chunkRunes = 1 << 30
	b.Cleanup(func() { chunkRunes = was })
	benchChunkedDocument(b, 3000, false)
}

func BenchmarkWholeDocumentEditMiss(b *testing.B) {
	was := chunkRunes
	chunkRunes = 1 << 30
	b.Cleanup(func() { chunkRunes = was })
	benchChunkedDocument(b, 3000, true)
}

func benchChunkedDocument(b *testing.B, lines int, edit bool) {
	s := newSystem()
	doc := markdownFixture(lines)
	orig := Params{Text: doc, Style: Style{Size: 16}, Width: 480, KeepSpaces: true}
	p := orig
	if edit {
		runes := []rune(doc)
		at := len(runes) / 2
		for at > 0 && runes[at] != '\n' {
			at--
		}
		p.Text = string(runes[:at]) + "x" + string(runes[at:])
	}
	b.ReportAllocs()
	var laid uint64
	for b.Loop() {
		b.StopTimer()
		s.mu.Lock()
		s.clearLayouts()
		s.mu.Unlock()
		if edit {
			s.Layout(orig)
			s.EndFrame()
		}
		before := s.LayoutsMade()
		b.StartTimer()
		s.Layout(p)
		laid += s.LayoutsMade() - before
	}
	b.ReportMetric(float64(len(splitDocumentChunks(p.Text, chunkRunes))), "chunks")
	b.ReportMetric(float64(laid)/float64(b.N), "layouts/op")
}

func BenchmarkChunkedDocumentCacheHit(b *testing.B) {
	s := newSystem()
	p := Params{Text: markdownFixture(3000), Style: Style{Size: 16}, Width: 480, KeepSpaces: true}
	s.Layout(p)
	s.EndFrame()
	b.ReportAllocs()
	for b.Loop() {
		s.Layout(p)
		s.EndFrame()
	}
}

func BenchmarkChunkedDocumentScrollReuse(b *testing.B) {
	BenchmarkChunkedDocumentCacheHit(b)
}

func TestMarkdownFixtureSize(t *testing.T) {
	doc := markdownFixture(3000)
	if strings.Count(doc, "\n") < 3000 {
		t.Fatalf("fixture lines %d", strings.Count(doc, "\n"))
	}
	if len(doc) < 50_000 {
		t.Fatalf("fixture too small: %d bytes", len(doc))
	}
}
