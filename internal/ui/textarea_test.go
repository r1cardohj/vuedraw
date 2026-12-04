package ui

import "testing"

func TestTextWrapFillsAndWraps(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 80, Height: 100})
	node := &Node{ID: 1, Type: "text", Text: "aaaa bbbb cccc", Style: Style{FontSize: 16, Wrap: true}}
	frame := engine.Render([]*Node{node}, 0)
	box := engine.FindBox(1)
	if box.Width != 80 {
		t.Fatalf("width = %v, want 80 (fill)", box.Width)
	}
	if box.Height < 38.39 || box.Height > 38.41 {
		t.Fatalf("height = %v, want ~38.4 (two lines at 80 wide)", box.Height)
	}
	if len(frame.Commands) == 0 || frame.Commands[0].Width != 80 {
		t.Fatalf("commands = %+v, want wrap width 80", frame.Commands)
	}
}

func TestTextSpansPassThrough(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	node := &Node{ID: 1, Type: "text", Text: "bold rest", Spans: `[{"end":4,"weight":700}]`, Style: Style{FontSize: 16}}
	frame := engine.Render([]*Node{node}, 0)
	if len(frame.Commands) == 0 || frame.Commands[0].Spans != node.Spans {
		t.Fatalf("commands = %+v, want spans pass-through", frame.Commands)
	}
}

func TestTextareaMeasuresWrappedHeight(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 20})
	area := &Node{ID: 1, Type: "textarea", Value: "hello\nworld", Style: Style{FontSize: 16, Width: "100%"}}
	engine.Render([]*Node{area}, 0)
	box := engine.FindBox(1)
	if box.Width != 200 {
		t.Fatalf("width = %v, want 200 (fill)", box.Width)
	}
	if box.Height < 38.39 || box.Height > 38.41 {
		t.Fatalf("height = %v, want ~38.4 (two lines)", box.Height)
	}
}

func TestTextareaMeasuresContentWidthWithoutStyle(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 20})
	area := &Node{ID: 1, Type: "textarea", Value: "hello\nworld", Style: Style{FontSize: 16}}
	engine.Render([]*Node{area}, 0)
	if box := engine.FindBox(1); box.Width != 40 {
		t.Fatalf("width = %v, want 40 (longest line, not the viewport)", box.Width)
	}
}

func TestTextareaFillsAvailableHeight(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 100})
	area := &Node{ID: 1, Type: "textarea", Value: "hi", Style: Style{FontSize: 16, Width: "100%"}}
	engine.Render([]*Node{area}, 0)
	if box := engine.FindBox(1); box.Height != 100 {
		t.Fatalf("height = %v, want 100 (fill pane)", box.Height)
	}
}

func TestTextareaCaretOnSecondLine(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	area := &Node{ID: 1, Type: "textarea", Value: "hello\nworld", Cursor: 8, Style: Style{FontSize: 16}}
	frame := engine.Render([]*Node{area}, 1)
	if frame.Caret == nil {
		t.Fatal("focused textarea has no caret")
	}
	if frame.Caret.X != 16 || frame.Caret.Y < 19.19 || frame.Caret.Y > 19.21 {
		t.Fatalf("caret = (%v, %v), want (16, ~19.2)", frame.Caret.X, frame.Caret.Y)
	}
}

func TestTextareaPointerOffsetUsesY(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	area := &Node{ID: 1, Type: "textarea", Value: "hello\nworld", Style: Style{FontSize: 16}}
	engine.Render([]*Node{area}, 1)
	box := engine.FindBox(1)
	if offset, ok := engine.InputPointerOffset(box, "pointerdown", 16, 25); !ok || offset != 8 {
		t.Fatalf("pointerdown offset = %d, %v; want 8, true", offset, ok)
	}
	if offset, ok := engine.InputPointerOffset(nil, "pointermove", 8, 5); !ok || offset != 1 {
		t.Fatalf("captured move offset = %d, %v; want 1, true", offset, ok)
	}
	engine.InputPointerOffset(nil, "pointerup", 0, 0)
	if _, ok := engine.InputPointerOffset(nil, "pointermove", 8, 5); ok {
		t.Fatal("released textarea retained pointer capture")
	}
}

func TestTextareaSelectionAndWrapCommands(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	area := &Node{
		ID: 1, Type: "textarea", Value: "hello\nworld", Cursor: 8,
		SelectionStart: 2, SelectionEnd: 8,
		Style: Style{FontSize: 16, Width: 100.0},
	}
	frame := engine.Render([]*Node{area}, 1)
	selections := 0
	var textCommand *Command
	for i := range frame.Commands {
		command := &frame.Commands[i]
		if command.Kind == "rect" && command.Color == "#007aff66" {
			selections++
		}
		if command.Kind == "text" {
			textCommand = command
		}
	}
	if selections < 2 {
		t.Fatalf("selection rects = %d, want >= 2 (cross-line)", selections)
	}
	if textCommand == nil || textCommand.Width != 100 {
		t.Fatalf("text command = %+v, want wrap width 100", textCommand)
	}
}

func TestTextareaSelectionBlendsBackground(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{BackgroundColor: "#ffffff", Width: 200.0, Height: 100.0}, Children: []*Node{
		{ID: 2, Type: "textarea", Value: "hello\nworld", Cursor: 8, SelectionStart: 2, SelectionEnd: 8, Style: Style{FontSize: 16, Width: "100%"}},
	}}
	frame := engine.Render([]*Node{root}, 2)
	var textCommand *Command
	for i := range frame.Commands {
		if frame.Commands[i].Kind == "text" {
			textCommand = &frame.Commands[i]
		}
	}
	if textCommand == nil || !textCommand.Opaque || textCommand.Background != "#ffffff" || textCommand.SelectionBackground != "#99caff" {
		t.Fatalf("text command = %+v, want opaque on #ffffff with selection #99caff", textCommand)
	}
}

func TestTextareaUTF16OffsetConversion(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	area := &Node{ID: 1, Type: "textarea", Value: "A😀B\nC", Cursor: 3, Style: Style{FontSize: 16}}
	frame := engine.Render([]*Node{area}, 1)
	if frame.Caret == nil {
		t.Fatal("no caret")
	}
	if frame.Caret.X != 16 {
		t.Fatalf("caret x = %v, want 16 (A + emoji = 2 runes * 8)", frame.Caret.X)
	}
	box := engine.FindBox(1)
	if offset, ok := engine.InputPointerOffset(box, "pointerdown", 16, 5); !ok || offset != 3 {
		t.Fatalf("offset = %d, %v; want 3 (UTF-16 after emoji)", offset, ok)
	}
}
