package ui

import "testing"

func TestOverflowVisibleChildHitOutsideParent(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 100})
	// Parent is shorter than its flex-shrink:0 button child; the bottom sticks out.
	button := &Node{ID: 2, Type: "button", Text: "Open", Style: Style{
		Width: 80, Height: 40, BackgroundColor: "#2563eb", FlexShrink: number(0),
	}}
	toolbar := &Node{ID: 1, Type: "view", Style: Style{
		Width: 200, Height: 24, FlexDirection: "column",
	}, Children: []*Node{button}}
	engine.Render([]*Node{toolbar}, 0)
	got := engine.FindBox(2)
	if got == nil || got.Height != 40 {
		t.Fatalf("button box = %+v, want height 40 overflowing parent", got)
	}
	if hit := engine.HitTest(20, 35); hit == nil || hit.Node.ID != 2 {
		t.Fatalf("overflowing button bottom: got %+v, want button#2", hit)
	}
}

func TestToolbarZIndexWinsOverOverlappingPanes(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 400, Height: 200})
	button := &Node{ID: 10, Type: "button", Text: "Open", Style: Style{
		PaddingTop: number(8), PaddingRight: number(14), PaddingBottom: number(8), PaddingLeft: number(14),
		BackgroundColor: "#2563eb", FontSize: 14, FlexShrink: number(0),
	}}
	toolbar := &Node{ID: 2, Type: "view", Style: Style{
		FlexDirection: "row", Width: "100%", FlexShrink: number(0), ZIndex: 1,
	}, Children: []*Node{button}}
	// Panes deliberately cover the full window, including the toolbar band.
	panes := &Node{ID: 3, Type: "scrollview", Style: Style{
		Position: "absolute", Top: 0.0, Left: 0.0, Width: "100%", Height: "100%",
		OverflowY: "scroll", BackgroundColor: "#ffffff",
	}}
	root := &Node{ID: 1, Type: "view", Style: Style{
		Width: "100%", Height: "100%",
	}, Children: []*Node{toolbar, panes}}
	engine.Render([]*Node{root}, 0)
	open := engine.FindBox(10)
	if open == nil {
		t.Fatal("open button missing")
	}
	pts := []struct{ name string; x, y float64 }{
		{"center", open.X + open.Width/2, open.Y + open.Height/2},
		{"bottom-right", open.X + open.Width - 2, open.Y + open.Height - 2},
		{"top-right", open.X + open.Width - 2, open.Y + 2},
	}
	for _, p := range pts {
		hit := engine.HitTest(p.x, p.y)
		if hit == nil || buttonBox(hit) == nil || buttonBox(hit).Node.ID != 10 {
			t.Fatalf("%s: hit %+v, want toolbar button", p.name, hit)
		}
	}
}

func TestPathPointerEventsNonePassesToButton(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 400, Height: 80})
	button := &Node{ID: 10, Type: "button", Text: "Open", Style: Style{
		Width: 60, Height: 30, BackgroundColor: "#2563eb",
	}}
	// Path overlaps the button but is pointer-events:none.
	path := &Node{ID: 11, Type: "text", Text: "status", Style: Style{
		Position: "absolute", Left: 0.0, Top: 0.0, Width: 200, Height: 30, PointerEvents: "none",
	}}
	toolbar := &Node{ID: 1, Type: "view", Style: Style{Width: 400, Height: 40}, Children: []*Node{button, path}}
	engine.Render([]*Node{toolbar}, 0)
	hit := engine.HitTest(20, 15)
	if hit == nil || buttonBox(hit) == nil || buttonBox(hit).Node.ID != 10 {
		t.Fatalf("path overlay blocked button: %+v", hit)
	}
}
