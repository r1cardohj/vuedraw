package ui

import "testing"

func TestReattachFollowsAnchor(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 400, Height: 300})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 400, Height: 300}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 80, Height: 28, MarginTop: ptr(50)}},
		{ID: 3, Type: "view", Style: Style{Position: "absolute", Left: 0, Top: 0, Width: 120, Height: 90},
			Attach: &AttachConfig{Target: 2, Placement: "bottom-start", Offset: 6, EdgeMargin: 4, Flip: true, Shift: true},
			Children: []*Node{{ID: 4, Type: "text", Text: "item", Style: Style{FontSize: 13}}}},
	}}
	engine.Render([]*Node{root}, 0)
	anchor := engine.FindBox(2)
	panel := engine.FindBox(3)
	if panel.X != 4 || panel.Y != anchor.Y+34 {
		t.Fatalf("panel = (%v,%v), want (4,%v)", panel.X, panel.Y, anchor.Y+34)
	}
	item := engine.FindBox(4)
	if item.Y != panel.Y {
		t.Fatalf("child not translated with panel: item.Y=%v panel.Y=%v", item.Y, panel.Y)
	}

	root.Children[0].Style.MarginTop = ptr(150)
	engine.Render([]*Node{root}, 0)
	anchor = engine.FindBox(2)
	panel = engine.FindBox(3)
	if panel.Y != anchor.Y+34 {
		t.Fatalf("panel did not follow anchor scroll: panel.Y=%v anchor.Y=%v", panel.Y, anchor.Y)
	}
}
