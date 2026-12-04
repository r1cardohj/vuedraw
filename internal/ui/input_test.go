package ui

import (
	"strings"
	"testing"
)

func TestInputPointerOffsetSnapsToGraphemes(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	input := &Node{ID: 1, Type: "input", Value: "A👨‍👩‍👧B", Cursor: 0, Style: Style{Width: 200.0, Height: 30.0, FontSize: 16}}
	engine.Render([]*Node{input}, 1)
	box := engine.FindBox(1)

	for _, test := range []struct {
		x    float64
		want int
	}{
		{x: 20, want: 1},
		{x: 30, want: 9},
		{x: 100, want: 10},
	} {
		if offset, ok := engine.InputPointerOffset(box, "pointerdown", test.x, 0); !ok || offset != test.want {
			t.Fatalf("pointerdown at %v offset = %d, %v; want %d, true", test.x, offset, ok, test.want)
		}
	}
}

func TestInputPointerOffsetAndCapture(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	input := &Node{ID: 1, Type: "input", Value: "A😀B", Cursor: 0, Style: Style{Width: 200.0, Height: 30.0, FontSize: 16}}
	engine.Render([]*Node{input}, 1)
	box := engine.FindBox(1)

	if offset, ok := engine.InputPointerOffset(box, "pointerdown", 4, 0); !ok || offset != 1 {
		t.Fatalf("pointerdown offset = %d, %v; want 1, true", offset, ok)
	}
	if offset, ok := engine.InputPointerOffset(nil, "pointermove", 3, 0); !ok || offset != 0 {
		t.Fatalf("captured move offset = %d, %v; want 0, true", offset, ok)
	}
	if offset, ok := engine.InputPointerOffset(nil, "pointermove", 100, 0); !ok || offset != 4 {
		t.Fatalf("move beyond text offset = %d, %v; want 4, true", offset, ok)
	}
	if offset, ok := engine.InputPointerOffset(nil, "pointerup", 0, 0); !ok || offset != 0 {
		t.Fatalf("captured up offset = %d, %v; want 0, true", offset, ok)
	}
	if _, ok := engine.InputPointerOffset(nil, "pointermove", 20, 0); ok {
		t.Fatal("released input retained pointer capture")
	}
}

func TestInputCaretVisibleAtEndOfLongText(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	input := &Node{ID: 1, Type: "input", Value: "AAAAAAAAAA", Cursor: 10, Style: Style{Width: 40.0, Height: 30.0, FontSize: 16}}
	frame := engine.Render([]*Node{input}, 1)
	var caret, text *Command
	for index := range frame.Commands {
		command := &frame.Commands[index]
		if command.Kind == "rect" && command.Color == "#007aff" {
			caret = command
		}
		if command.Kind == "text" {
			text = command
		}
	}
	if caret == nil || text == nil || caret.Clip == nil {
		t.Fatalf("long input commands = %+v, want caret and text", frame.Commands)
	}
	clip := caret.Clip
	if caret.X < clip.X || caret.X+caret.Width > clip.X+clip.Width {
		t.Fatalf("caret outside visible clip: caret %+v clip %+v", caret, clip)
	}
	if text.X > clip.X {
		t.Fatalf("scrolled text shifted past left clip edge: x %v clip %v", text.X, clip.X)
	}
	if !strings.HasSuffix(text.Text, "A") {
		t.Fatalf("visible text lost the last character: %q", text.Text)
	}
	if text.X+engine.measurer.Measure(text.Text, 16, 400, 0).Width < caret.X {
		t.Fatalf("visible text does not reach the caret: text %+v caret %+v", text, caret)
	}
}

func TestInputPointerOffsetIncludesHorizontalScroll(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	input := &Node{ID: 1, Type: "input", Value: "A😀B", Cursor: 4, Style: Style{Width: 8.0, Height: 30.0, FontSize: 16}}
	engine.Render([]*Node{input}, 1)
	if offset, ok := engine.InputPointerOffset(engine.FindBox(1), "pointerdown", 0, 0); !ok || offset != 3 {
		t.Fatalf("scrolled pointer offset = %d, %v; want 3, true", offset, ok)
	}
	if offset, ok := engine.InputPointerOffset(nil, "pointermove", 8, 0); !ok || offset != 4 {
		t.Fatalf("scrolled drag offset = %d, %v; want 4, true", offset, ok)
	}
}
