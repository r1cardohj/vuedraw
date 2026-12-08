package ui

import "testing"

func TestFocusRevealScrollsOnlyWhenFocusChanges(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 100, Height: 50})
	roots := []*Node{scrollFixture()}
	engine.Render(roots, 0)

	engine.Render(roots, 4)
	if got := engine.FindBox(1).ScrollTop; got != 40 {
		t.Fatalf("scroll after focusing last row = %v, want 40", got)
	}
	if box := engine.FindBox(4); box.Y != 20 || box.Y+box.Height != 50 {
		t.Fatalf("last row after reveal = %+v", box)
	}

	engine.WheelImmediate(engine.FindBox(1), -20)
	engine.Render(roots, 4)
	if got := engine.FindBox(1).ScrollTop; got != 20 {
		t.Fatalf("unchanged focus snapped scrolling back to %v", got)
	}

	engine.Render(roots, 2)
	if got := engine.FindBox(1).ScrollTop; got != 0 {
		t.Fatalf("scroll after focusing first row = %v, want 0", got)
	}
}

func TestFocusRevealAcrossRetainedRenderPaths(t *testing.T) {
	tests := []struct {
		name   string
		render func(*Engine, []*Node) Frame
	}{
		{name: "paint", render: func(engine *Engine, roots []*Node) Frame {
			return engine.RenderPaint(roots, 4)
		}},
		{name: "partial", render: func(engine *Engine, roots []*Node) Frame {
			return engine.RenderPartial(roots, 4, []int{2})
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine(testMeasurer{})
			engine.SetViewport(Size{Width: 100, Height: 50})
			roots := []*Node{scrollFixture()}
			engine.Render(roots, 0)
			test.render(engine, roots)
			if got := engine.FindBox(1).ScrollTop; got != 40 {
				t.Fatalf("scroll after focus reveal = %v, want 40", got)
			}
		})
	}
}

func TestKeyboardFocusRing(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "button", Text: "Save", Style: Style{Width: 100.0, Height: 40.0, BorderRadius: 6}}
	engine.SetFocusVisible(1)
	frame := engine.Render([]*Node{root}, 1)
	var ring *Command
	for index := range frame.Commands {
		command := &frame.Commands[index]
		if command.Owner == 1 && command.BorderColor == "#2563eb" {
			ring = command
			break
		}
	}
	if ring == nil {
		t.Fatalf("missing focus ring: %+v", frame.Commands)
	}
	if ring.X != -2 || ring.Y != -2 || ring.Width != 104 || ring.Height != 44 || ring.Radius != 8 || ring.BorderWidth != 2 {
		t.Fatalf("focus ring = %+v", ring)
	}

	engine.SetFocusVisible(0)
	frame = engine.RenderPaint([]*Node{root}, 1)
	for _, command := range frame.Commands {
		if command.BorderColor == "#2563eb" {
			t.Fatalf("pointer focus retained a keyboard ring: %+v", command)
		}
	}
}
