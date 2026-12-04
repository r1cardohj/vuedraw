package ui

import "testing"

func buttonFixture() *Node {
	return &Node{
		ID: 1, Type: "button", Text: "Save",
		Style: Style{Width: 100, Height: 40, BackgroundColor: "#2563eb", BorderRadius: 8},
	}
}

func TestButtonHoverPressAndReleaseTransitions(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	engine.Render([]*Node{buttonFixture()}, 0)
	if got := len(engine.Render([]*Node{buttonFixture()}, 0).Commands); got != 2 {
		t.Fatalf("resting button commands = %d, want background and text", got)
	}

	engine.Pointer(engine.HitTest(10, 10), "pointermove", 10, 10)
	scheduler.advance(0)
	scheduler.advance(120)
	commands := engine.Render(engine.roots, 0).Commands
	if len(commands) != 3 || commands[1].Color != "#00000009" {
		t.Fatalf("hover commands = %+v, want subtle overlay", commands)
	}

	engine.Pointer(engine.HitTest(10, 10), "pointerdown", 10, 10)
	commands = engine.Render(engine.roots, 0).Commands
	if len(commands) != 3 || commands[1].Color != "#00000028" {
		t.Fatalf("pressed commands = %+v, want immediate pressed overlay", commands)
	}

	engine.Pointer(engine.HitTest(10, 10), "pointerup", 10, 10)
	scheduler.advance(190)
	scheduler.advance(240)
	commands = engine.Render(engine.roots, 0).Commands
	if len(commands) != 3 || commands[1].Color == "#00000028" || commands[1].Color == "#00000009" {
		t.Fatalf("release did not interpolate: %+v", commands)
	}
	scheduler.advance(400)
	commands = engine.Render(engine.roots, 0).Commands
	if len(commands) != 3 || commands[1].Color != "#00000009" {
		t.Fatalf("release did not return to hover: %+v", commands)
	}

	engine.Pointer(nil, "pointermove", 200, 100)
	scheduler.advance(520)
	scheduler.advance(640)
	if got := len(engine.Render(engine.roots, 0).Commands); got != 2 {
		t.Fatalf("hover exit left overlay commands: %d, want 2", got)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("settled button kept an animation frame")
	}
}

func TestButtonPressLeavesAndReenters(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	engine.Render([]*Node{buttonFixture()}, 0)

	engine.Pointer(engine.HitTest(10, 10), "pointerdown", 10, 10)
	engine.Pointer(nil, "pointermove", 200, 100)
	scheduler.advance(0)
	scheduler.advance(120)
	if got := len(engine.Render(engine.roots, 0).Commands); got != 2 {
		t.Fatalf("outside press left overlay commands: %d, want 2", got)
	}

	engine.Pointer(engine.HitTest(10, 10), "pointermove", 10, 10)
	scheduler.advance(240)
	scheduler.advance(360)
	commands := engine.Render(engine.roots, 0).Commands
	if len(commands) != 3 || commands[1].Color != "#00000028" {
		t.Fatalf("reentered press commands = %+v", commands)
	}
	engine.Pointer(nil, "pointerup", 200, 100)
	if engine.buttonPressID != 0 {
		t.Fatal("pointer release retained button capture")
	}
}

func TestButtonStatesPrunedWithNode(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.Render([]*Node{buttonFixture()}, 0)
	engine.Pointer(engine.HitTest(10, 10), "pointerdown", 10, 10)
	engine.Render(nil, 0)
	if len(engine.buttonStates) != 0 || engine.buttonHoverID != 0 || engine.buttonPressID != 0 {
		t.Fatal("removed button retained interaction state")
	}
}

func TestHoverBlendsSubpixelBackground(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	engine.Render([]*Node{buttonFixture()}, 0)
	engine.Pointer(engine.HitTest(10, 10), "pointermove", 10, 10)
	scheduler.advance(0)
	scheduler.advance(120)
	for _, c := range engine.Render(engine.roots, 0).Commands {
		if c.Kind == "text" && c.Background != "#2460e3" {
			t.Fatalf("hover text background = %s, want #2460e3 (overlay blended)", c.Background)
		}
	}
}
