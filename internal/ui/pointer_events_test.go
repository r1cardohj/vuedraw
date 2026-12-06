package ui

import "testing"

func TestPointerEventsNonePassesThrough(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 100})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200, Height: 100}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 100, Height: 100, BackgroundColor: "#ff0000"}},
		{ID: 3, Type: "view", Style: Style{Position: "absolute", Top: 0, Left: 0, Width: 200, Height: 100, PointerEvents: "none"}},
	}}
	engine.Render([]*Node{root}, 0)
	if box := engine.HitTest(50, 50); box == nil || box.Node.ID != 2 {
		t.Fatalf("pointer-events:none overlay blocked the hit: %+v", box)
	}
}

func TestPointerEventsNoneChildAutoReceivesHit(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 100})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200, Height: 100}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 100, Height: 100}},
		{ID: 3, Type: "view", Style: Style{Position: "absolute", Top: 0, Left: 0, Width: 200, Height: 100, PointerEvents: "none"}, Children: []*Node{
			{ID: 4, Type: "view", Style: Style{Width: 60, Height: 40, PointerEvents: "auto"}, Children: []*Node{
				{ID: 5, Type: "view", Style: Style{Width: 30, Height: 20}},
			}},
		}},
	}}
	engine.Render([]*Node{root}, 0)
	if box := engine.HitTest(10, 10); box == nil || box.Node.ID != 5 {
		t.Fatalf("auto child of a none parent did not receive the hit: %+v", box)
	}
	if box := engine.HitTest(80, 60); box == nil || box.Node.ID != 2 {
		t.Fatalf("none region outside the auto child blocked the hit: %+v", box)
	}
	if box := engine.HitTest(50, 30); box == nil || box.Node.ID != 4 {
		t.Fatalf("auto child area outside its own children did not hit: %+v", box)
	}
}

func TestPointerEventsNoneInherits(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 100})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200, Height: 100}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 100, Height: 100}},
		{ID: 3, Type: "view", Style: Style{Position: "absolute", Top: 0, Left: 0, Width: 200, Height: 100, PointerEvents: "none"}, Children: []*Node{
			{ID: 4, Type: "view", Style: Style{Width: 60, Height: 40}},
		}},
	}}
	engine.Render([]*Node{root}, 0)
	if box := engine.HitTest(10, 10); box == nil || box.Node.ID != 2 {
		t.Fatalf("child without explicit pointerEvents did not inherit none: %+v", box)
	}
}