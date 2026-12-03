package ui

import "testing"

func TestInputPointerOffsetAndCapture(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	input := &Node{ID: 1, Type: "input", Value: "A😀B", Cursor: 0, Style: Style{Width: 200.0, Height: 30.0, FontSize: 16}}
	engine.Render([]*Node{input}, 1)
	box := engine.FindBox(1)

	if offset, ok := engine.InputPointerOffset(box, "pointerdown", 4); !ok || offset != 1 {
		t.Fatalf("pointerdown offset = %d, %v; want 1, true", offset, ok)
	}
	if offset, ok := engine.InputPointerOffset(nil, "pointermove", 3); !ok || offset != 0 {
		t.Fatalf("captured move offset = %d, %v; want 0, true", offset, ok)
	}
	if offset, ok := engine.InputPointerOffset(nil, "pointermove", 100); !ok || offset != 4 {
		t.Fatalf("move beyond text offset = %d, %v; want 4, true", offset, ok)
	}
	if offset, ok := engine.InputPointerOffset(nil, "pointerup", 0); !ok || offset != 0 {
		t.Fatalf("captured up offset = %d, %v; want 0, true", offset, ok)
	}
	if _, ok := engine.InputPointerOffset(nil, "pointermove", 20); ok {
		t.Fatal("released input retained pointer capture")
	}
}

func TestInputPointerOffsetIncludesHorizontalScroll(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	input := &Node{ID: 1, Type: "input", Value: "A😀B", Cursor: 4, Style: Style{Width: 8.0, Height: 30.0, FontSize: 16}}
	engine.Render([]*Node{input}, 1)
	if offset, ok := engine.InputPointerOffset(engine.FindBox(1), "pointerdown", 0); !ok || offset != 3 {
		t.Fatalf("scrolled pointer offset = %d, %v; want 3, true", offset, ok)
	}
	if offset, ok := engine.InputPointerOffset(nil, "pointermove", 8); !ok || offset != 4 {
		t.Fatalf("scrolled drag offset = %d, %v; want 4, true", offset, ok)
	}
}
