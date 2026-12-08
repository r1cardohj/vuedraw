package ui

import "testing"

func TestSelectableTextPointerSelection(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	text := &Node{
		ID: 1, Type: "text", Text: "A😀B", Selectable: true,
		Style: Style{Width: 200.0, Height: 30.0, FontSize: 16, Wrap: true},
	}
	roots := []*Node{text}
	engine.Render(roots, 0)
	engine.Pointer(engine.HitTest(8, 0), "pointerdown", 8, 0)
	engine.Pointer(nil, "pointermove", 24, 0)
	frame := engine.Render(roots, 0)

	if text.SelectionStart != 1 || text.SelectionEnd != 3 {
		t.Fatalf("selection = [%d, %d), want [1, 3)", text.SelectionStart, text.SelectionEnd)
	}
	if got := engine.SelectedText(); got != "😀B" {
		t.Fatalf("selected text = %q, want 😀B", got)
	}
	var highlights int
	var command *Command
	for index := range frame.Commands {
		candidate := &frame.Commands[index]
		if candidate.Kind == "rect" && candidate.Color == "#007aff66" {
			highlights++
		}
		if candidate.Kind == "text" {
			command = candidate
		}
	}
	if highlights != 1 {
		t.Fatalf("selection highlights = %d, want 1", highlights)
	}
	if command == nil || command.SelStart != 1 || command.SelEnd != 3 {
		t.Fatalf("text command = %+v, want selected rune range [1, 3)", command)
	}

	engine.Pointer(nil, "pointerup", 24, 0)
	if !engine.ConsumeTextSelectionClick() {
		t.Fatal("drag selection did not suppress the following click")
	}
	if engine.ConsumeTextSelectionClick() {
		t.Fatal("selection click suppression was consumed more than once")
	}
	engine.Pointer(nil, "pointermove", 0, 0)
	if text.SelectionEnd != 3 {
		t.Fatalf("released selection moved to %d", text.SelectionEnd)
	}
}

func TestSelectableTextBackwardSelectionAndClear(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	text := &Node{ID: 1, Type: "text", Text: "select me", Selectable: true, Style: Style{Width: 200.0, Height: 30.0, FontSize: 16, Wrap: true}}
	other := &Node{ID: 2, Type: "text", Text: "ordinary", Style: Style{Width: 200.0, Height: 30.0, FontSize: 16}}
	roots := []*Node{&Node{ID: 3, Type: "view", Style: Style{Width: 200.0, Height: 60.0}, Children: []*Node{text, other}}}
	engine.Render(roots, 0)
	engine.Pointer(engine.HitTest(24, 0), "pointerdown", 24, 0)
	engine.Pointer(nil, "pointermove", 0, 0)
	if got := engine.SelectedText(); got != "sel" {
		t.Fatalf("backward selected text = %q, want sel", got)
	}
	engine.Pointer(nil, "pointerup", 0, 0)
	engine.Pointer(engine.HitTest(0, 30), "pointerdown", 0, 30)
	if got := engine.SelectedText(); got != "" {
		t.Fatalf("ordinary text retained selection %q", got)
	}
	if text.SelectionStart != 0 || text.SelectionEnd != 0 {
		t.Fatalf("cleared selection = [%d, %d)", text.SelectionStart, text.SelectionEnd)
	}
}

func TestSelectableTextMultilineHighlight(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	text := &Node{
		ID: 1, Type: "text", Text: "hello\nworld", Selectable: true,
		SelectionStart: 2, SelectionEnd: 9,
		Style: Style{Width: 200.0, FontSize: 16, Wrap: true},
	}
	frame := engine.Render([]*Node{text}, 0)
	var highlights int
	for _, command := range frame.Commands {
		if command.Kind == "rect" && command.Color == "#007aff66" {
			highlights++
		}
	}
	if highlights != 2 {
		t.Fatalf("multiline selection highlights = %d, want 2", highlights)
	}
}

func TestOrdinaryTextIsNotSelectable(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	text := &Node{ID: 1, Type: "text", Text: "ordinary", Style: Style{Width: 200.0, Height: 30.0, FontSize: 16}}
	engine.Render([]*Node{text}, 0)
	engine.Pointer(engine.HitTest(0, 0), "pointerdown", 0, 0)
	engine.Pointer(nil, "pointermove", 24, 0)
	engine.Pointer(nil, "pointerup", 24, 0)
	if got := engine.SelectedText(); got != "" {
		t.Fatalf("ordinary text selected %q", got)
	}
	if engine.ConsumeTextSelectionClick() {
		t.Fatal("ordinary text suppressed a click")
	}
}
