package ui

import "testing"

func TestIconCommandUsesStyleColor(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{
		ID: 1, Type: "view",
		Style: Style{Width: 100.0, Height: 40.0},
		Children: []*Node{{
			ID: 2, Type: "icon", Src: "7",
			Style: Style{Width: 18.0, Height: 18.0, Color: "#1d4ed8"},
		}},
	}
	frame := engine.Render([]*Node{root}, 0)
	var icon *Command
	for i := range frame.Commands {
		if frame.Commands[i].Kind == "icon" {
			icon = &frame.Commands[i]
			break
		}
	}
	if icon == nil {
		t.Fatal("missing icon command")
	}
	if icon.Src != "7" || icon.Color != "#1d4ed8" {
		t.Fatalf("icon = %+v", icon)
	}
	if icon.Width != 18 || icon.Height != 18 {
		t.Fatalf("size = %vx%v", icon.Width, icon.Height)
	}
}
