package host

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

func paintBenchHostTree(items int) []*ui.Node {
	rows := make([]*ui.Node, items)
	for i := 0; i < items; i++ {
		rows[i] = &ui.Node{
			ID: 100 + i, Type: "view",
			Style: ui.Style{
				Width: 760.0, Height: 36.0, BackgroundColor: "#ffffff",
				FlexDirection: "row", AlignItems: "center", Gap: 8,
			},
			Children: []*ui.Node{
				{
					ID: 1000 + i, Type: "text",
					Text:  fmt.Sprintf("Item %d — some longer label to mimic real UI copy", i),
					Style: ui.Style{Color: "#111827", FontSize: 14, FontWeight: 400},
				},
				{
					ID: 2000 + i, Type: "view",
					Style: ui.Style{Width: 64.0, Height: 28.0, BackgroundColor: "#2563eb", BorderRadius: 6},
				},
			},
		}
	}
	return []*ui.Node{{
		ID: 1, Type: "view",
		Style: ui.Style{Width: 800.0, Height: 600.0, FlexDirection: "column", BackgroundColor: "#f3f4f6"},
		Children: []*ui.Node{
			{ID: 2, Type: "text", Text: "Todo Demo", Style: ui.Style{Color: "#111827", FontSize: 28, FontWeight: 600}},
			{
				ID: 3, Type: "scrollview",
				Style:    ui.Style{Width: 800.0, Height: 520.0, OverflowY: "scroll", FlexDirection: "column", Gap: 4},
				Children: rows,
			},
		},
	}}
}

func patchColor(app *application, color string) {
	patch := nativeTreePatch{
		FocusedID: 0,
		Upserts: []nativeNodePatch{{
			ID: 100, Type: "view",
			Style: ui.Style{
				Width: 760.0, Height: 36.0, BackgroundColor: color,
				FlexDirection: "row", AlignItems: "center", Gap: 8,
			},
		}},
		Children: map[string][]int{},
	}
	source, err := json.Marshal(patch)
	if err != nil {
		panic(err)
	}
	if err := app.patchNativeTree(string(source)); err != nil {
		panic(err)
	}
}

func benchmarkHostPaintPatch(b *testing.B, items int, forceLayout bool) {
	b.Helper()
	app, err := newApplicationFromSource("app.js", `
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}, layout() {}
};
`)
	if err != nil {
		b.Fatal(err)
	}
	source, err := json.Marshal(map[string]any{"roots": paintBenchHostTree(items), "focusedId": 0})
	if err != nil {
		b.Fatal(err)
	}
	if err := app.renderNativeTree(string(source)); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		color := "#ffffff"
		if i%2 == 0 {
			color = "#dbeafe"
		}
		if forceLayout {
			// Width toggle forces layoutDirty classification.
			width := 760.0
			if i%2 == 0 {
				width = 761.0
			}
			patch := nativeTreePatch{
				FocusedID: 0,
				Upserts: []nativeNodePatch{{
					ID: 100, Type: "view",
					Style: ui.Style{
						Width: width, Height: 36.0, BackgroundColor: color,
						FlexDirection: "row", AlignItems: "center", Gap: 8,
					},
				}},
				Children: map[string][]int{},
			}
			raw, err := json.Marshal(patch)
			if err != nil {
				b.Fatal(err)
			}
			if err := app.patchNativeTree(string(raw)); err != nil {
				b.Fatal(err)
			}
			continue
		}
		patchColor(app, color)
	}
}

func BenchmarkHostPatch_PaintOnly_100(b *testing.B) {
	benchmarkHostPaintPatch(b, 100, false)
}

func BenchmarkHostPatch_ForceLayout_100(b *testing.B) {
	benchmarkHostPaintPatch(b, 100, true)
}

func BenchmarkHostPatch_PaintOnly_200(b *testing.B) {
	benchmarkHostPaintPatch(b, 200, false)
}

func BenchmarkHostPatch_ForceLayout_200(b *testing.B) {
	benchmarkHostPaintPatch(b, 200, true)
}
