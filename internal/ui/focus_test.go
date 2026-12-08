package ui

import "testing"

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
