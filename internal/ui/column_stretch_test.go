package ui

import "testing"

func TestColumnStretchFillsInnerWidth(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 400, Height: 300})
	root := &Node{ID: 1, Type: "view", Style: Style{
		FlexDirection: "column", AlignItems: "stretch", MinWidth: 200,
		PaddingTop: ptr(6), PaddingBottom: ptr(6), PaddingLeft: ptr(6), PaddingRight: ptr(6),
	}, Children: []*Node{
		{ID: 2, Type: "text", Text: "short", Style: Style{FontSize: 13}},
		{ID: 3, Type: "text", Text: "a much longer label", Style: Style{FontSize: 13}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	panel := engine.FindBox(1)
	if panel.Width != 200 {
		t.Fatalf("panel width = %v, want 200 (minWidth)", panel.Width)
	}
	for _, id := range []int{2, 3} {
		box := engine.FindBox(id)
		if box.Width != 188 {
			t.Fatalf("child %d width = %v, want 188 (stretched to inner width)", id, box.Width)
		}
	}
	_ = frame
}

func ptr(v float64) *float64 { return &v }
