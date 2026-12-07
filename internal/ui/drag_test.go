package ui

import "testing"

func dragFixture() *Node {
	return &Node{
		ID: 1, Type: "view",
		Style: Style{Width: 100.0, Height: 40.0, BackgroundColor: "#ff0000"},
		Drag:  &DragConfig{Axis: "x", Snap: [][2]float64{{0, 0}}, Duration: 200},
	}
}

func TestDragOffsetsBoxAndSettlesToSnap(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := dragFixture()
	engine.Render([]*Node{node}, 0)
	engine.Pointer(engine.HitTest(10, 10), "pointerdown", 10, 10)
	scheduler.current = 16
	engine.Pointer(nil, "pointermove", 60, 10)
	if got := engine.FindBox(1).X; got != 50 {
		t.Fatalf("dragged X = %v, want 50 repainted on move", got)
	}
	engine.Render(engine.roots, 0)
	if got := engine.FindBox(1).X; got != 50 {
		t.Fatalf("dragged X = %v, want 50", got)
	}
	types := []string{}
	for _, event := range engine.TakeDragEvents() {
		types = append(types, event.Type)
	}
	if len(types) < 2 || types[0] != "start" {
		t.Fatalf("drag events = %v, want start then move", types)
	}
	engine.Pointer(nil, "pointerup", 60, 10)
	timestamp := 16.0
	for len(scheduler.callbacks) > 0 && timestamp < 2000 {
		scheduler.advance(timestamp)
		timestamp += 16
	}
	engine.Render(engine.roots, 0)
	if got := engine.FindBox(1).X; got != 0 {
		t.Fatalf("settled X = %v, want snap 0", got)
	}
	sawSettle := false
	for _, event := range engine.TakeDragEvents() {
		if event.Type == "settle" {
			sawSettle = true
		}
	}
	if !sawSettle {
		t.Fatal("no settle event")
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("settled drag kept an animation frame")
	}
}

func TestDragBelowThresholdIsNotDrag(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := dragFixture()
	engine.Render([]*Node{node}, 0)
	engine.Pointer(engine.HitTest(10, 10), "pointerdown", 10, 10)
	engine.Pointer(nil, "pointermove", 12, 10)
	engine.Pointer(nil, "pointerup", 12, 10)
	engine.Render(engine.roots, 0)
	if got := engine.FindBox(1).X; got != 0 {
		t.Fatalf("sub-threshold move displaced box to %v", got)
	}
	if len(engine.TakeDragEvents()) != 0 {
		t.Fatal("sub-threshold gesture emitted drag events")
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("sub-threshold gesture scheduled frames")
	}
}

func TestDragReduceMotionJumpsToSnap(t *testing.T) {
	engine, scheduler := transitionEngine()
	engine.SetReduceMotion(true)
	node := dragFixture()
	engine.Render([]*Node{node}, 0)
	engine.Pointer(engine.HitTest(10, 10), "pointerdown", 10, 10)
	engine.Pointer(nil, "pointermove", 60, 10)
	engine.Pointer(nil, "pointerup", 60, 10)
	engine.Render(engine.roots, 0)
	if got := engine.FindBox(1).X; got != 0 {
		t.Fatalf("reduced motion drag X = %v, want immediate 0", got)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("reduced motion drag scheduled frames")
	}
}

func TestDragReposePaintsWithoutRelayout(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	node := dragFixture()
	engine.Render([]*Node{node}, 0)
	baseX := engine.lastCommands[0].X
	engine.Pointer(engine.HitTest(10, 10), "pointerdown", 10, 10)
	engine.Pointer(nil, "pointermove", 60, 10)
	if !engine.TakeDragPaint() {
		t.Fatal("move did not request a paint-only repaint")
	}
	frame := engine.ReposeDrag()
	if got := frame.Boxes[0].X; got != 50 {
		t.Fatalf("reposed box X = %v, want 50", got)
	}
	if got := frame.Commands[0].X; got != baseX+50 {
		t.Fatalf("reposed command X = %v, want %v", got, baseX+50)
	}
	if frame.Commands[0].Owner != 1 {
		t.Fatalf("command owner = %v, want 1", frame.Commands[0].Owner)
	}
}

func TestDragMapsThroughParentScale(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	child := dragFixture()
	root := &Node{ID: 9, Type: "view", Style: Style{Width: 400.0, Height: 200.0, Transform: "scale(2)"}, Children: []*Node{child}}
	engine.Render([]*Node{root}, 0)
	box := engine.FindBox(1)
	cx, cy := box.X+10, box.Y+10
	wantX := box.X + 50
	engine.Pointer(engine.HitTest(cx, cy), "pointerdown", cx, cy)
	engine.Pointer(nil, "pointermove", cx+100, cy)
	engine.Render(engine.roots, 0)
	if got := engine.FindBox(1).X; got != wantX {
		t.Fatalf("scaled-parent drag X = %v, want %v (100 window / scale 2)", got, wantX)
	}
}

func TestDragLiftsOutOfScrollClip(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	ball := &Node{ID: 2, Type: "view", Style: Style{Width: 48.0, Height: 48.0, BackgroundColor: "#ef4444"}, Drag: &DragConfig{Axis: "both"}}
	page := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 100.0, OverflowY: "scroll"}, Children: []*Node{
		{ID: 3, Type: "view", Style: Style{Width: 200.0, Height: 300.0}},
		ball,
	}}
	engine.Render([]*Node{page}, 0)
	box := engine.FindBox(2)
	cx, cy := box.X+10, box.Y+10
	engine.Pointer(engine.HitTest(cx, cy), "pointerdown", cx, cy)
	engine.Pointer(nil, "pointermove", cx+20, cy+200)
	frame := engine.Render(engine.roots, 0)
	for _, c := range frame.Commands {
		if c.Owner == 2 && c.Clip != nil {
			t.Fatalf("dragged ball still clipped: %+v", c.Clip)
		}
	}
}

func TestDragSettleEmitsMoveEvents(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := dragFixture()
	engine.Render([]*Node{node}, 0)
	engine.Pointer(engine.HitTest(10, 10), "pointerdown", 10, 10)
	scheduler.current = 16
	engine.Pointer(nil, "pointermove", 60, 10)
	engine.Pointer(nil, "pointerup", 60, 10)
	engine.TakeDragEvents()
	moves := 0
	timestamp := 16.0
	for len(scheduler.callbacks) > 0 && timestamp < 2000 {
		scheduler.advance(timestamp)
		timestamp += 16
		for _, event := range engine.TakeDragEvents() {
			if event.Type == "move" {
				moves++
			}
		}
	}
	if moves == 0 {
		t.Fatal("settle spring emitted no move events; followers would lag")
	}
}

func TestDragBoundsRubberband(t *testing.T) {
	engine, _ := transitionEngine()
	node := dragFixture()
	node.Drag.Bounds = &DragBounds{MinX: 0, MaxX: 40}
	node.Drag.Snap = nil
	node.Drag.Bounce = 0.35
	engine.Render([]*Node{node}, 0)
	engine.Pointer(engine.HitTest(10, 10), "pointerdown", 10, 10)
	engine.Pointer(nil, "pointermove", 200, 10)
	engine.Render(engine.roots, 0)
	got := engine.FindBox(1).X
	if got <= 40 || got >= 200 {
		t.Fatalf("rubberband X = %v, want between 40 and 200", got)
	}
}

func TestDragBounceZeroHardClampsWithoutFling(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := dragFixture()
	node.Drag = &DragConfig{
		Axis: "x",
		Bounds: &DragBounds{MinX: 0, MaxX: 80},
		Duration: 300,
		Bounce: 0,
	}
	engine.Render([]*Node{node}, 0)
	engine.Pointer(engine.HitTest(10, 10), "pointerdown", 10, 10)
	scheduler.current = 16
	engine.Pointer(nil, "pointermove", 500, 10)
	if got := engine.FindBox(1).X; got != 80 {
		t.Fatalf("bounce 0 drag X = %v, want hard clamp 80", got)
	}
	scheduler.current = 16.05
	engine.Pointer(nil, "pointermove", 900, 10)
	engine.Pointer(nil, "pointerup", 900, 10)
	if len(scheduler.callbacks) != 0 {
		t.Fatal("bounce 0 settle at rest should not start a spring frame")
	}
	sawSettle := false
	for _, event := range engine.TakeDragEvents() {
		if event.Type == "settle" {
			sawSettle = true
			if event.X != 80 {
				t.Fatalf("settle X = %v, want 80", event.X)
			}
		}
	}
	if !sawSettle {
		t.Fatal("expected an immediate settle at the clamped offset")
	}
}