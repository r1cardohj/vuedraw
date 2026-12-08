package ui

import "testing"

func TestSelectedText(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	input := &Node{ID: 1, Type: "input", Value: "A😀B", Cursor: 1, SelectionStart: 3, SelectionEnd: 1}
	engine.Render([]*Node{input}, 1)
	if got := engine.SelectedText(); got != "😀" {
		t.Fatalf("selected text = %q, want 😀", got)
	}
	if engine.HasTextSelection() {
		t.Fatal("input selection reported as scoped text selection")
	}
	input.SelectionEnd = input.SelectionStart
	engine.Render([]*Node{input}, 1)
	if got := engine.SelectedText(); got != "" {
		t.Fatalf("collapsed selection = %q, want empty", got)
	}
	input.SelectionEnd = 3
	engine.Render([]*Node{input}, 0)
	if got := engine.SelectedText(); got != "" {
		t.Fatalf("unfocused selection = %q, want empty", got)
	}
}

func TestHasTextSelectionBlocksCut(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	text := &Node{
		ID: 1, Type: "text", Text: "copy only", Selectable: selectionFlag(true),
		Style: Style{Width: 200.0, Height: 30.0, FontSize: 16, Wrap: true},
	}
	engine.Render([]*Node{text}, 0)
	engine.Pointer(engine.HitTest(0, 0), "pointerdown", 0, 0)
	engine.Pointer(nil, "pointermove", 40, 0)
	if got := engine.SelectedText(); got == "" {
		t.Fatal("expected scoped text selection")
	}
	if !engine.HasTextSelection() {
		t.Fatal("scoped text selection should block cut/Backspace")
	}

	input := &Node{ID: 2, Type: "input", Value: "edit me", Cursor: 4, SelectionStart: 0, SelectionEnd: 4}
	engine.Render([]*Node{input}, 2)
	if engine.HasTextSelection() {
		t.Fatal("input-only selection reported as scoped text selection")
	}
	if got := engine.SelectedText(); got != "edit" {
		t.Fatalf("input selection = %q, want edit", got)
	}
}

func caretCommand(frame Frame) (Command, bool) {
	for _, command := range frame.Commands {
		if command.Kind == "rect" && command.Color == "#007aff" {
			return command, true
		}
	}
	return Command{}, false
}

func TestCaretStyleBlinkAndReset(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	input := &Node{ID: 1, Type: "input", Value: "234234", Cursor: 6, Style: Style{Width: 200.0, Height: 30.0, FontSize: 16}}
	frame := engine.Render([]*Node{input}, 1)
	caret, ok := caretCommand(frame)
	if !ok || caret.Width != 2 || caret.Radius != 1 {
		t.Fatalf("visible caret = %+v, %v", caret, ok)
	}
	scheduler.advance(0)
	scheduler.advance(529)
	if _, ok := caretCommand(engine.Render([]*Node{input}, 1)); !ok {
		t.Fatal("caret hid before a complete blink period")
	}
	scheduler.advance(530)
	if _, ok := caretCommand(engine.Render([]*Node{input}, 1)); ok {
		t.Fatal("caret did not blink off")
	}
	scheduler.advance(1060)
	if _, ok := caretCommand(engine.Render([]*Node{input}, 1)); !ok {
		t.Fatal("caret did not blink on")
	}
	input.Cursor = 4
	if _, ok := caretCommand(engine.Render([]*Node{input}, 1)); !ok {
		t.Fatal("moving the caret did not make it visible")
	}
	scheduler.advance(1061)
	scheduler.advance(1590)
	if _, ok := caretCommand(engine.Render([]*Node{input}, 1)); !ok {
		t.Fatal("moving the caret did not restart its visible period")
	}
	scheduler.advance(1591)
	if _, ok := caretCommand(engine.Render([]*Node{input}, 1)); ok {
		t.Fatal("caret did not blink after being moved")
	}
	input.Value = "23423"
	input.Cursor = 5
	if _, ok := caretCommand(engine.Render([]*Node{input}, 1)); !ok {
		t.Fatal("typing did not make the caret visible")
	}
	engine.Render([]*Node{input}, 0)
	if len(engine.Render([]*Node{input}, 0).Commands) != 1 {
		t.Fatal("unfocused input retained a caret")
	}
	scheduler.advance(2200)
	if len(scheduler.callbacks) != 0 {
		t.Fatal("unfocused caret kept an animation frame")
	}
}
