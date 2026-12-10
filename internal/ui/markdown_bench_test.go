package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/r1cardohj/vuedraw/internal/text"
)

// These benchmarks model the two native trees the Markdown component can
// produce, so the JS-side A/B in packages/components/test/markdown.perf.bench.ts
// can be paired with the layout work the host actually pays:
//
//   - flat:     scroll view > column view(gap 12) > every paragraph
//   - windowed: scroll view > content-tall column view > top spacer + the
//     visible row wrappers + bottom spacer (VirtualList's output)
//
// A single-block edit marks the text node layout-dirty in internal/host, whose
// RenderPartial boundary is the scroll view in both shapes. The edit benchmark
// therefore relayouts the whole scroll content for flat and only the window for
// windowed, which is exactly the trade the optimization claims.

const (
	markdownBenchWidth  = 800.0
	markdownBenchHeight = 600.0
	markdownBenchRows   = 8
	markdownBenchRowEst = 72.0
)

func markdownBenchParagraph(index int) *Node {
	text := fmt.Sprintf(
		"Paragraph %d. Markdown preview with bold text, a code span, and enough prose to wrap across several lines of the viewport at this width. ",
		index,
	) + strings.Repeat("More words to make the paragraph wrap. ", index%3)
	return &Node{
		ID:   100 + index,
		Type: "text",
		Text: text,
		Style: Style{
			Color:      "#111827",
			FontSize:   14,
			FontWeight: 400,
		},
	}
}

func markdownBenchParagraphs(count int) []*Node {
	paragraphs := make([]*Node, count)
	for i := range paragraphs {
		paragraphs[i] = markdownBenchParagraph(i)
	}
	return paragraphs
}

func markdownBenchScroll(children []*Node) *Node {
	return &Node{
		ID:   1,
		Type: "scrollview",
		Style: Style{
			Width:         markdownBenchWidth,
			Height:        markdownBenchHeight,
			OverflowY:     "scroll",
			FlexDirection: "column",
		},
		Children: children,
	}
}

func markdownBenchFlat(paragraphs []*Node) *Node {
	content := &Node{
		ID:       2,
		Type:     "view",
		Style:    Style{Width: 760, FlexDirection: "column", Gap: 12},
		Children: paragraphs,
	}
	return markdownBenchScroll([]*Node{content})
}

func markdownBenchWindowed(paragraphs []*Node, first, count int) *Node {
	first = max(0, min(first, len(paragraphs)))
	end := min(len(paragraphs), first+count)
	children := make([]*Node, 0, end-first+2)
	children = append(children, &Node{
		ID:    900000,
		Type:  "view",
		Style: Style{Width: 760, Height: float64(first) * markdownBenchRowEst},
	})
	for i := first; i < end; i++ {
		children = append(children, &Node{
			ID:       500000 + i,
			Type:     "view",
			Style:    Style{Width: 760, FlexDirection: "column"},
			Children: []*Node{paragraphs[i]},
		})
	}
	children = append(children, &Node{
		ID:    900001,
		Type:  "view",
		Style: Style{Width: 760, Height: float64(len(paragraphs)-end) * markdownBenchRowEst},
	})
	content := &Node{
		ID:       2,
		Type:     "view",
		Style:    Style{Width: 760, FlexDirection: "column"},
		Children: children,
	}
	return markdownBenchScroll([]*Node{content})
}

// realMeasurer drives the internal/text engine the host uses, so these numbers
// include line breaking and shaping through text's own LRU. The testMeasurer
// variants isolate flex layout and paint from that cost.
type realMeasurer struct{}

func (realMeasurer) Measure(content string, fontSize float64, weight any, lineHeight float64) Size {
	layout := text.Shared().Layout(text.Params{
		Text:       content,
		Style:      realTextStyle(fontSize, weight, lineHeight),
		Width:      1 << 20,
		KeepSpaces: true,
	})
	return Size{Width: float64(layout.Width), Height: float64(layout.Height)}
}

func (realMeasurer) Layout(content string, width float64, fontSize float64, weight any, spans string, lineHeight float64) *text.Layout {
	return text.Shared().Layout(text.Params{
		Text:       content,
		Style:      realTextStyle(fontSize, weight, lineHeight),
		Width:      float32(width),
		KeepSpaces: true,
	})
}

func realTextStyle(fontSize float64, weight any, lineHeight float64) text.Style {
	value := 400
	switch w := weight.(type) {
	case float64:
		value = int(w)
	case int:
		value = w
	}
	return text.Style{
		Family:     "system-ui",
		Size:       float32(fontSize),
		Weight:     value,
		LineHeight: float32(lineHeight),
	}
}

func benchmarkMarkdownFirstLayout(b *testing.B, measurer Measurer, blocks int, windowed bool) {
	paragraphs := markdownBenchParagraphs(blocks)
	root := markdownBenchFlat(paragraphs)
	if windowed {
		root = markdownBenchWindowed(paragraphs, 0, markdownBenchRows)
	}
	engine := NewEngine(measurer)
	engine.SetViewport(Size{Width: markdownBenchWidth, Height: markdownBenchHeight})
	roots := []*Node{root}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		engine.Render(roots, 0)
	}
}

func benchmarkMarkdownEditRelayout(b *testing.B, measurer Measurer, blocks int, windowed bool) {
	paragraphs := markdownBenchParagraphs(blocks)
	root := markdownBenchFlat(paragraphs)
	if windowed {
		root = markdownBenchWindowed(paragraphs, 0, markdownBenchRows)
	}
	engine := NewEngine(measurer)
	engine.SetViewport(Size{Width: markdownBenchWidth, Height: markdownBenchHeight})
	roots := []*Node{root}
	engine.Render(roots, 0)
	target := paragraphs[0]
	base := target.Text
	dirty := []int{target.ID}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			target.Text = base + " edited"
		} else {
			target.Text = base
		}
		engine.RenderPartial(roots, 0, dirty)
	}
}

// benchmarkMarkdownScroll is the native scroll path (internal/host calls
// RenderScroll when no layout is dirty). It shifts every retained box and
// rebuilds every command, so its cost scales with the mounted tree, while the
// windowed list only keeps the visible rows mounted.
func benchmarkMarkdownScroll(b *testing.B, measurer Measurer, blocks int, windowed bool) {
	paragraphs := markdownBenchParagraphs(blocks)
	root := markdownBenchFlat(paragraphs)
	if windowed {
		root = markdownBenchWindowed(paragraphs, 0, markdownBenchRows)
	}
	engine := NewEngine(measurer)
	engine.SetViewport(Size{Width: markdownBenchWidth, Height: markdownBenchHeight})
	roots := []*Node{root}
	engine.Render(roots, 0)
	// WheelImmediate seeds the scroll state RenderScroll shifts from; setting
	// Node.ScrollTop alone has no state entry and falls back to a full Render.
	box := engine.FindBox(root.ID)
	if box == nil {
		b.Fatal("scroll box was not laid out")
	}
	engine.WheelImmediate(box, 1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		delta := 1.0
		if i%2 == 1 {
			delta = -1
		}
		engine.WheelImmediate(box, delta)
		engine.RenderScroll()
	}
}

func BenchmarkMarkdownFirstLayout_Flat_512(b *testing.B) {
	benchmarkMarkdownFirstLayout(b, testMeasurer{}, 512, false)
}

func BenchmarkMarkdownFirstLayout_Flat_2048(b *testing.B) {
	benchmarkMarkdownFirstLayout(b, testMeasurer{}, 2048, false)
}

func BenchmarkMarkdownFirstLayout_Windowed_512(b *testing.B) {
	benchmarkMarkdownFirstLayout(b, testMeasurer{}, 512, true)
}

func BenchmarkMarkdownFirstLayout_Windowed_2048(b *testing.B) {
	benchmarkMarkdownFirstLayout(b, testMeasurer{}, 2048, true)
}

func BenchmarkMarkdownFirstLayoutReal_Flat_512(b *testing.B) {
	benchmarkMarkdownFirstLayout(b, realMeasurer{}, 512, false)
}

func BenchmarkMarkdownFirstLayoutReal_Flat_2048(b *testing.B) {
	benchmarkMarkdownFirstLayout(b, realMeasurer{}, 2048, false)
}

func BenchmarkMarkdownFirstLayoutReal_Windowed_512(b *testing.B) {
	benchmarkMarkdownFirstLayout(b, realMeasurer{}, 512, true)
}

func BenchmarkMarkdownFirstLayoutReal_Windowed_2048(b *testing.B) {
	benchmarkMarkdownFirstLayout(b, realMeasurer{}, 2048, true)
}

func BenchmarkMarkdownEditRelayout_Flat_512(b *testing.B) {
	benchmarkMarkdownEditRelayout(b, testMeasurer{}, 512, false)
}

func BenchmarkMarkdownEditRelayout_Flat_2048(b *testing.B) {
	benchmarkMarkdownEditRelayout(b, testMeasurer{}, 2048, false)
}

func BenchmarkMarkdownEditRelayout_Windowed_512(b *testing.B) {
	benchmarkMarkdownEditRelayout(b, testMeasurer{}, 512, true)
}

func BenchmarkMarkdownEditRelayout_Windowed_2048(b *testing.B) {
	benchmarkMarkdownEditRelayout(b, testMeasurer{}, 2048, true)
}

func BenchmarkMarkdownEditRelayoutReal_Flat_512(b *testing.B) {
	benchmarkMarkdownEditRelayout(b, realMeasurer{}, 512, false)
}

func BenchmarkMarkdownEditRelayoutReal_Flat_2048(b *testing.B) {
	benchmarkMarkdownEditRelayout(b, realMeasurer{}, 2048, false)
}

func BenchmarkMarkdownEditRelayoutReal_Windowed_512(b *testing.B) {
	benchmarkMarkdownEditRelayout(b, realMeasurer{}, 512, true)
}

func BenchmarkMarkdownEditRelayoutReal_Windowed_2048(b *testing.B) {
	benchmarkMarkdownEditRelayout(b, realMeasurer{}, 2048, true)
}

func BenchmarkMarkdownScroll_Flat_512(b *testing.B) {
	benchmarkMarkdownScroll(b, testMeasurer{}, 512, false)
}

func BenchmarkMarkdownScroll_Flat_2048(b *testing.B) {
	benchmarkMarkdownScroll(b, testMeasurer{}, 2048, false)
}

func BenchmarkMarkdownScroll_Windowed_512(b *testing.B) {
	benchmarkMarkdownScroll(b, testMeasurer{}, 512, true)
}

func BenchmarkMarkdownScroll_Windowed_2048(b *testing.B) {
	benchmarkMarkdownScroll(b, testMeasurer{}, 2048, true)
}
