package ui

import (
	"fmt"
	"testing"
)

func paintBenchTree(items int) *Node {
	rows := make([]*Node, items)
	for i := 0; i < items; i++ {
		rows[i] = &Node{
			ID: 100 + i,
			Type: "view",
			Style: Style{
				Width: 760.0, Height: 36.0,
				BackgroundColor: "#ffffff",
				FlexDirection:   "row",
				AlignItems:      "center",
				Gap:             8,
			},
			Children: []*Node{
				{
					ID: 1000 + i, Type: "text",
					Text:  fmt.Sprintf("Item %d — some longer label to mimic real UI copy", i),
					Style: Style{Color: "#111827", FontSize: 14, FontWeight: 400},
				},
				{
					ID: 2000 + i, Type: "view",
					Style: Style{Width: 64.0, Height: 28.0, BackgroundColor: "#2563eb", BorderRadius: 6},
				},
			},
		}
	}
	return &Node{
		ID: 1, Type: "view",
		Style: Style{Width: 800.0, Height: 600.0, FlexDirection: "column", BackgroundColor: "#f3f4f6"},
		Children: []*Node{
			{ID: 2, Type: "text", Text: "Todo Demo", Style: Style{Color: "#111827", FontSize: 28, FontWeight: 600}},
			{
				ID: 3, Type: "scrollview",
				Style:    Style{Width: 800.0, Height: 520.0, OverflowY: "scroll", FlexDirection: "column", Gap: 4},
				Children: rows,
			},
		},
	}
}

func benchmarkPaintColorChange(b *testing.B, items int, paintOnly bool) {
	b.Helper()
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 800, Height: 600})
	root := paintBenchTree(items)
	engine.Render([]*Node{root}, 0)
	target := root.Children[1].Children[0]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			target.Style.BackgroundColor = "#dbeafe"
		} else {
			target.Style.BackgroundColor = "#ffffff"
		}
		if paintOnly {
			engine.RenderPaint([]*Node{root}, 0)
		} else {
			engine.Render([]*Node{root}, 0)
		}
	}
}

func BenchmarkRenderFull_ColorChange_50(b *testing.B) {
	benchmarkPaintColorChange(b, 50, false)
}

func BenchmarkRenderPaint_ColorChange_50(b *testing.B) {
	benchmarkPaintColorChange(b, 50, true)
}

func BenchmarkRenderFull_ColorChange_100(b *testing.B) {
	benchmarkPaintColorChange(b, 100, false)
}

func BenchmarkRenderPaint_ColorChange_100(b *testing.B) {
	benchmarkPaintColorChange(b, 100, true)
}

func BenchmarkRenderFull_ColorChange_200(b *testing.B) {
	benchmarkPaintColorChange(b, 200, false)
}

func BenchmarkRenderPaint_ColorChange_200(b *testing.B) {
	benchmarkPaintColorChange(b, 200, true)
}

func benchmarkTextChange(b *testing.B, items int, partial bool) {
	b.Helper()
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 800, Height: 600})
	root := paintBenchTree(items)
	engine.Render([]*Node{root}, 0)
	label := root.Children[1].Children[0].Children[0]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			label.Text = "Item 0 — edited label with new content"
		} else {
			label.Text = "Item 0 — some longer label to mimic real UI copy"
		}
		if partial {
			engine.RenderPartial([]*Node{root}, 0, []int{label.ID})
		} else {
			engine.Render([]*Node{root}, 0)
		}
	}
}

func BenchmarkRenderFull_TextChange_100(b *testing.B) {
	benchmarkTextChange(b, 100, false)
}

func BenchmarkRenderPartial_TextChange_100(b *testing.B) {
	benchmarkTextChange(b, 100, true)
}

func BenchmarkRenderFull_TextChange_200(b *testing.B) {
	benchmarkTextChange(b, 200, false)
}

func BenchmarkRenderPartial_TextChange_200(b *testing.B) {
	benchmarkTextChange(b, 200, true)
}
