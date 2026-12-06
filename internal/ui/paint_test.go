package ui

import "testing"

func TestRenderPaintKeepsGeometryUpdatesColor(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 320, Height: 200})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 100.0, BackgroundColor: "#ffffff"}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 80.0, Height: 40.0, BackgroundColor: "#2563eb"}},
	}}
	first := engine.Render([]*Node{root}, 0)
	if len(first.Boxes) != 1 || len(first.Boxes[0].Children) != 1 {
		t.Fatalf("boxes = %+v", first.Boxes)
	}
	child := first.Boxes[0].Children[0]
	x, y, w, h := child.X, child.Y, child.Width, child.Height

	root.Children[0].Style.BackgroundColor = "#dc2626"
	painted := engine.RenderPaint([]*Node{root}, 0)
	got := painted.Boxes[0].Children[0]
	if got.X != x || got.Y != y || got.Width != w || got.Height != h {
		t.Fatalf("geometry changed: got (%v,%v %v×%v), want (%v,%v %v×%v)", got.X, got.Y, got.Width, got.Height, x, y, w, h)
	}
	found := false
	for _, command := range painted.Commands {
		if command.Owner == 2 && command.Kind == "rect" && command.Color == "#dc2626" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing updated fill: %+v", painted.Commands)
	}
}

func TestRenderFallsBackWhenWidthChanges(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 320, Height: 200})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 100.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 80.0, Height: 40.0, BackgroundColor: "#2563eb"}},
	}}
	engine.Render([]*Node{root}, 0)
	root.Children[0].Style.Width = 120.0
	frame := engine.Render([]*Node{root}, 0)
	if frame.Boxes[0].Children[0].Width != 120 {
		t.Fatalf("width = %v, want 120", frame.Boxes[0].Children[0].Width)
	}
}

func TestRenderPaintFallsBackWhenChildAdded(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 320, Height: 200})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 100.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 40.0, Height: 20.0, BackgroundColor: "#111111"}},
	}}
	engine.Render([]*Node{root}, 0)
	root.Children = append(root.Children, &Node{ID: 3, Type: "view", Style: Style{Width: 40.0, Height: 20.0, BackgroundColor: "#222222"}})
	frame := engine.RenderPaint([]*Node{root}, 0)
	if len(frame.Boxes[0].Children) != 2 {
		t.Fatalf("children = %d, want 2 after fallback layout", len(frame.Boxes[0].Children))
	}
}
