package ui

import "testing"

// scale() remasures FontSize every frame; translate does not. Dialog enter must
// avoid animating scale on label-bearing cards or flex-centered text jitters.
func TestTranslateTransformKeepsTextFontSize(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	label := func(transform string) float64 {
		root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 80.0, Transform: transform}, Children: []*Node{
			{ID: 2, Type: "view", Style: Style{Width: 100.0, Height: 30.0, AlignItems: "center", JustifyContent: "center"}, Children: []*Node{
				{ID: 3, Type: "text", Text: "删除", Style: Style{FontSize: 13, FontWeight: 600}},
			}},
		}}
		frame := engine.Render([]*Node{root}, 0)
		for _, c := range frame.Commands {
			if c.Kind == "text" {
				return c.FontSize
			}
		}
		t.Fatal("missing text command")
		return 0
	}
	if got := label("translate(0px, 12px)"); got != 13 {
		t.Fatalf("translate fontSize = %v, want 13", got)
	}
	if got := label("scale(0.92)"); got == 13 {
		t.Fatal("scale(0.92) should remasure FontSize away from 13")
	}
	if got := label("scale(0.92)"); got < 11.9 || got > 12.1 {
		t.Fatalf("scale(0.92) fontSize = %v, want ~11.96", got)
	}
}

// Style Lab mounts Dialog as a sibling of the scrolled page (not a descendant),
// so translucent card fills never inherit an opaque ancestor for ClearType.
func TestDialogCardOpaqueSurfaceForText(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 800, Height: 600})
	zero, one := 0.0, 1.0
	pad := 20.0
	grow := 1.0

	page := &Node{
		ID: 1, Type: "view",
		Style: Style{Width: 800.0, Height: 600.0, BackgroundColor: "#f3f4f6"},
		Children: []*Node{{
			ID: 2, Type: "view",
			Style: Style{Width: 200.0, Height: 6.0, BackgroundColor: "#0A84FF"},
		}},
	}

	makeDialog := func(cardBg string) *Node {
		return &Node{
			ID: 10, Type: "view",
			Style: Style{Position: "absolute", Top: &zero, Left: &zero, Right: &zero, Bottom: &zero, ZIndex: 90},
			Children: []*Node{{
				ID: 13, Type: "view",
				Style: Style{
					Width: 300.0, BorderRadius: 16, BackgroundColor: cardBg,
					PaddingTop: &pad, PaddingBottom: &pad, PaddingLeft: &pad, PaddingRight: &pad,
					Opacity: &one,
				},
				Children: []*Node{
					{ID: 14, Type: "text", Text: "title", Style: Style{FontSize: 15, Color: "#1D1D1F"}},
					{ID: 15, Type: "text", Text: "message", Style: Style{FontSize: 13, Color: "#6E6E73"}},
					{ID: 17, Type: "view", Style: Style{FlexGrow: &grow, Height: 30.0, BackgroundColor: "#78788033"}, Children: []*Node{
						{ID: 18, Type: "text", Text: "cancel", Style: Style{FontSize: 13, Color: "#1D1D1F"}},
					}},
					{ID: 19, Type: "view", Style: Style{FlexGrow: &grow, Height: 30.0, BackgroundColor: "#0A84FF"}, Children: []*Node{
						{ID: 20, Type: "text", Text: "ok", Style: Style{FontSize: 13, Color: "#FFFFFF"}},
					}},
				},
			}},
		}
	}

	shell := &Node{
		ID: 100, Type: "view",
		Style:    Style{Width: 800.0, Height: 600.0, Position: "relative"},
		Children: []*Node{page, makeDialog("#F5F5F7F2")},
	}
	frame := engine.Render([]*Node{shell}, 0)
	for _, c := range frame.Commands {
		if c.Kind != "text" || c.Text == "ok" {
			continue
		}
		if c.Opaque || c.Background != "" {
			t.Fatalf("translucent card text %q: opaque=%v bg=%q, want grayscale (no opaque ancestor)", c.Text, c.Opaque, c.Background)
		}
	}

	shell.Children[1] = makeDialog("#F5F5F7")
	frame = engine.Render([]*Node{shell}, 0)
	got := map[string]Command{}
	for _, c := range frame.Commands {
		if c.Kind == "text" {
			got[c.Text] = c
		}
	}
	if c := got["title"]; !c.Opaque || c.Background != "#F5F5F7" {
		t.Fatalf("title over opaque card = opaque=%v bg=%q", c.Opaque, c.Background)
	}
	if c := got["message"]; !c.Opaque || c.Background != "#F5F5F7" {
		t.Fatalf("message over opaque card = opaque=%v bg=%q", c.Opaque, c.Background)
	}
	if c := got["cancel"]; !c.Opaque || c.Background != "#dcdcdf" {
		t.Fatalf("cancel over translucent button on opaque card = opaque=%v bg=%q, want composed #dcdcdf", c.Opaque, c.Background)
	}
	if c := got["ok"]; !c.Opaque || c.Background != "#0A84FF" {
		t.Fatalf("confirm = opaque=%v bg=%q", c.Opaque, c.Background)
	}
}
