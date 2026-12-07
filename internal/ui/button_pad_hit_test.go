package ui

import "testing"

func TestPaddedButtonHitMatchesPaintRect(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	btn := &Node{ID: 1, Type: "button", Text: "Open", Style: Style{
		PaddingTop: number(8), PaddingRight: number(14), PaddingBottom: number(8), PaddingLeft: number(14),
		BackgroundColor: "#2563eb", BorderRadius: 8, Color: "#ffffff", FontSize: 14,
	}}
	frame := engine.Render([]*Node{btn}, 0)
	box := frame.Boxes[0]
	var rect *Command
	var textCmd *Command
	for i := range frame.Commands {
		c := &frame.Commands[i]
		if c.Kind == "rect" && c.Owner == 1 {
			rect = c
		}
		if c.Kind == "text" && c.Owner == 1 {
			textCmd = c
		}
	}
	if rect == nil || textCmd == nil {
		t.Fatalf("missing commands: rect=%v text=%v cmds=%+v", rect != nil, textCmd != nil, frame.Commands)
	}
	t.Logf("box=%.1f,%.1f %.1fx%.1f", box.X, box.Y, box.Width, box.Height)
	t.Logf("rect=%.1f,%.1f %.1fx%.1f", rect.X, rect.Y, rect.Width, rect.Height)
	t.Logf("text=%.1f,%.1f", textCmd.X, textCmd.Y)
	if rect.X != box.X || rect.Y != box.Y || rect.Width != box.Width || rect.Height != box.Height {
		t.Fatalf("paint rect != hit box")
	}
	// Click in padding (outside text glyph area): right edge and bottom edge of button
	for _, p := range []struct{ name string; x, y float64 }{
		{"right pad", box.X + box.Width - 2, box.Y + box.Height/2},
		{"bottom pad", box.X + box.Width/2, box.Y + box.Height - 2},
		{"bottom-right pad", box.X + box.Width - 2, box.Y + box.Height - 2},
		{"left of text (pad)", box.X + 2, box.Y + box.Height/2},
		{"above text (pad)", box.X + box.Width/2, box.Y + 2},
	} {
		hit := engine.HitTest(p.x, p.y)
		if hit == nil || hit.Node.ID != 1 {
			t.Errorf("%s hit=%v want button", p.name, hit)
		}
	}
}
