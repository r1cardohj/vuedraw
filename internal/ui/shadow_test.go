package ui

import "testing"

func TestParseBoxShadow(t *testing.T) {
	shadows := parseBoxShadow("0 12px 40px #00000040")
	if len(shadows) != 1 {
		t.Fatalf("shadows = %+v", shadows)
	}
	s := shadows[0]
	if s.OffsetX != 0 || s.OffsetY != 12 || s.Blur != 40 || s.Spread != 0 || s.Color != "#00000040" {
		t.Fatalf("shadow = %+v", s)
	}
	shadows = parseBoxShadow("0 10px 30px 2px #00000029, 0 2px 8px #00000014")
	if len(shadows) != 2 || shadows[0].Spread != 2 || shadows[1].Blur != 8 {
		t.Fatalf("layers = %+v", shadows)
	}
	if len(parseBoxShadow("inset 0 1px 2px #000000")) != 0 {
		t.Fatal("inset shadow was not skipped")
	}
	if len(parseBoxShadow("garbage")) != 0 {
		t.Fatal("invalid shadow parsed")
	}
}

func TestBoxShadowEmitsShadowCommand(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 200})
	root := &Node{ID: 1, Type: "view", Style: Style{
		Width: 100, Height: 60, BorderRadius: 12,
		BackgroundColor: "#ffffff", BoxShadow: "0 6px 16px #00000033",
	}}
	frame := engine.Render([]*Node{root}, 0)
	if len(frame.Commands) < 2 {
		t.Fatalf("commands = %+v", frame.Commands)
	}
	shadow := frame.Commands[0]
	if shadow.Kind != "shadow" || shadow.Shadow != [4]float64{0, 6, 16, 0} || shadow.Color != "#00000033" || shadow.Radius != 12 {
		t.Fatalf("shadow command = %+v", shadow)
	}
	if frame.Commands[1].Kind != "rect" {
		t.Fatalf("fill did not follow shadow: %+v", frame.Commands[1])
	}
}

func TestBoxShadowWithoutBackground(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 200})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 100, Height: 60, BoxShadow: "0 6px 16px #00000033"}}
	frame := engine.Render([]*Node{root}, 0)
	if len(frame.Commands) != 1 || frame.Commands[0].Kind != "shadow" {
		t.Fatalf("commands = %+v", frame.Commands)
	}
}