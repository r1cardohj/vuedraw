package ui

import "testing"

func TestInputTextRanges(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 60})
	root := &Node{ID: 1, Type: "input", Value: "A😀B", Style: Style{Width: 100.0, Height: 30.0, FontSize: 16}}
	engine.Render([]*Node{root}, 1)

	bounds := engine.InputRangeBounds(1, 1, 3)
	if len(bounds) != 1 {
		t.Fatalf("range bounds = %+v", bounds)
	}
	if bounds[0].X != 8 || bounds[0].Width != 8 || bounds[0].Height != 19.2 {
		t.Fatalf("surrogate range = %+v", bounds[0])
	}
	if collapsed := engine.InputRangeBounds(1, 2, 2); len(collapsed) != 0 {
		t.Fatalf("collapsed range = %+v", collapsed)
	}
	if offset, ok := engine.InputOffsetAtPoint(1, 20, 10); !ok || offset != 4 {
		t.Fatalf("offset at point = %d, %v; want 4, true", offset, ok)
	}
}
