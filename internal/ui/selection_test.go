package ui

import (
	"testing"

	"github.com/r1cardohj/vuedraw/internal/text"
)

func selectionFlag(value bool) *bool { return &value }

// ascentMeasurer mirrors stub/browser fonts: line Baseline is ~0.8×size, not fontSize.
type ascentMeasurer struct{}

func (ascentMeasurer) Measure(content string, size float64, _ any, _ float64) Size {
	return Size{Width: float64(len([]rune(content))) * size / 2, Height: size}
}

func (ascentMeasurer) Layout(content string, width float64, size float64, _ any, _ string, _ float64) *text.Layout {
	runes := []rune(content)
	ascent := float32(size * 0.8)
	layout := &text.Layout{Runes: runes, Width: float32(len(runes)) * float32(size) / 2, Height: float32(size)}
	line := text.Line{
		X: 0, Y: 0, Width: layout.Width, Height: float32(size), Baseline: ascent,
		Start: 0, End: len(runes),
	}
	for i := range runes {
		line.Glyphs = append(line.Glyphs, text.Glyph{X: float32(i) * float32(size) / 2, Advance: float32(size) / 2, Cluster: i, Runes: 1})
	}
	layout.Lines = []text.Line{line}
	return layout
}

func TestSelectableTextPointerSelection(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	text := &Node{
		ID: 1, Type: "text", Text: "A😀B", Selectable: selectionFlag(true),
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
	text := &Node{ID: 1, Type: "text", Text: "select me", Selectable: selectionFlag(true), Style: Style{Width: 200.0, Height: 30.0, FontSize: 16, Wrap: true}}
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
		ID: 1, Type: "text", Text: "hello\nworld", Selectable: selectionFlag(true),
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

func TestScopedSelectionKeepsNonWrapTextBaseline(t *testing.T) {
	engine := NewEngine(ascentMeasurer{})
	const size = 14.0
	first := &Node{ID: 1, Type: "text", Text: "可选区第一段", Style: Style{Width: 200.0, FontSize: size}}
	second := &Node{ID: 2, Type: "text", Text: "可选区第二段", Style: Style{Width: 200.0, FontSize: size}}
	root := &Node{ID: 3, Type: "view", Selectable: selectionFlag(true), Style: Style{Width: 200.0, Height: 60.0}, Children: []*Node{first, second}}
	roots := []*Node{root}

	idleY := map[int]float64{}
	for _, command := range engine.Render(roots, 0).Commands {
		if command.Kind == "text" {
			idleY[command.Owner] = command.Y
		}
	}
	if len(idleY) != 2 {
		t.Fatalf("idle text commands = %d, want 2", len(idleY))
	}

	first.SelectionStart, first.SelectionEnd = 0, len([]rune(first.Text))
	second.SelectionStart, second.SelectionEnd = 0, len([]rune(second.Text))
	var highlights int
	for _, command := range engine.Render(roots, 0).Commands {
		if command.Kind == "rect" && command.Color == "#007aff66" {
			highlights++
		}
		if command.Kind == "text" {
			if command.Y != idleY[command.Owner] {
				t.Fatalf("text owner %d Y shifted on select: idle %v selected %v (layout ascent would be %v)",
					command.Owner, idleY[command.Owner], command.Y, idleY[command.Owner]-size*0.2)
			}
		}
	}
	if highlights < 2 {
		t.Fatalf("selection highlights = %d, want >= 2", highlights)
	}
}

func TestContainerTextSelectionAcrossNodes(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	first := &Node{ID: 1, Type: "text", Text: "first", Style: Style{Width: 200.0, FontSize: 16, Wrap: true}}
	second := &Node{ID: 2, Type: "text", Text: "second", Style: Style{Width: 200.0, FontSize: 16, Wrap: true}}
	third := &Node{ID: 3, Type: "text", Text: "third", Style: Style{Width: 200.0, FontSize: 16, Wrap: true}}
	root := &Node{ID: 4, Type: "view", Selectable: selectionFlag(true), Style: Style{Width: 200.0, Height: 100.0}, Children: []*Node{first, second, third}}
	roots := []*Node{root}
	engine.Render(roots, 0)
	startX, startY := textBoxCoordinate(engine, 1, 16)
	endX, endY := textBoxCoordinate(engine, 2, 24)
	engine.Pointer(engine.HitTest(startX, startY), "pointerdown", startX, startY)
	engine.Pointer(nil, "pointermove", endX, endY)
	frame := engine.Render(roots, 0)

	if got := engine.SelectedText(); got != "rst\nsec" {
		t.Fatalf("cross-node selected text = %q, want rst\\nsec", got)
	}
	if first.SelectionStart != 2 || first.SelectionEnd != 5 || second.SelectionStart != 0 || second.SelectionEnd != 3 {
		t.Fatalf("cross-node ranges = first [%d, %d), second [%d, %d)", first.SelectionStart, first.SelectionEnd, second.SelectionStart, second.SelectionEnd)
	}
	if third.SelectionStart != 0 || third.SelectionEnd != 0 {
		t.Fatalf("unselected third node = [%d, %d)", third.SelectionStart, third.SelectionEnd)
	}
	var highlights int
	for _, command := range frame.Commands {
		if command.Kind == "rect" && command.Color == "#007aff66" {
			highlights++
		}
	}
	if highlights != 2 {
		t.Fatalf("cross-node highlights = %d, want 2", highlights)
	}

	engine.Pointer(nil, "pointerup", endX, endY)
	engine.Pointer(engine.HitTest(endX, endY), "pointerdown", endX, endY)
	startX, startY = textBoxCoordinate(engine, 1, 16)
	engine.Pointer(nil, "pointermove", startX, startY)
	if got := engine.SelectedText(); got != "rst\nsec" {
		t.Fatalf("backward cross-node selected text = %q, want rst\\nsec", got)
	}
}

func textBoxCoordinate(engine *Engine, id int, x float64) (float64, float64) {
	box := engine.FindBox(id)
	return box.X + x, box.Y + 1
}

func TestContainerSelectionHonorsOptOutAndNestedScopes(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	included := &Node{ID: 1, Type: "text", Text: "include", Style: Style{Width: 200.0, FontSize: 16, Wrap: true}}
	excluded := &Node{ID: 2, Type: "text", Text: "excluded", Selectable: selectionFlag(false), Style: Style{Width: 200.0, FontSize: 16, Wrap: true}}
	nestedText := &Node{ID: 3, Type: "text", Text: "nested", Style: Style{Width: 200.0, FontSize: 16, Wrap: true}}
	nested := &Node{ID: 4, Type: "view", Selectable: selectionFlag(true), Children: []*Node{nestedText}}
	after := &Node{ID: 5, Type: "text", Text: "after", Style: Style{Width: 200.0, FontSize: 16, Wrap: true}}
	root := &Node{ID: 6, Type: "view", Selectable: selectionFlag(true), Style: Style{Width: 200.0, Height: 150.0}, Children: []*Node{included, excluded, nested, after}}
	engine.Render([]*Node{root}, 0)
	startX, startY := textBoxCoordinate(engine, 1, 0)
	endX, endY := textBoxCoordinate(engine, 5, 40)
	engine.Pointer(engine.HitTest(startX, startY), "pointerdown", startX, startY)
	engine.Pointer(nil, "pointermove", endX, endY)
	if got := engine.SelectedText(); got != "include\nafter" {
		t.Fatalf("scoped selected text = %q, want include\\nafter", got)
	}
	if excluded.SelectionStart != 0 || excluded.SelectionEnd != 0 || nestedText.SelectionStart != 0 || nestedText.SelectionEnd != 0 {
		t.Fatal("excluded or nested text joined the outer selection")
	}

	startX, startY = textBoxCoordinate(engine, 3, 0)
	endX, endY = textBoxCoordinate(engine, 3, 24)
	engine.Pointer(engine.HitTest(startX, startY), "pointerdown", startX, startY)
	engine.Pointer(nil, "pointermove", endX, endY)
	if got := engine.SelectedText(); got != "nes" {
		t.Fatalf("nested selected text = %q, want nes", got)
	}
	if included.SelectionStart != 0 || included.SelectionEnd != 0 || after.SelectionStart != 0 || after.SelectionEnd != 0 {
		t.Fatal("nested selection retained the outer selection")
	}
}

func TestTextSelectionClearsWhenContentChanges(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	first := &Node{ID: 1, Type: "text", Text: "first", Style: Style{Width: 200.0, FontSize: 16, Wrap: true}}
	second := &Node{ID: 2, Type: "text", Text: "second", Style: Style{Width: 200.0, FontSize: 16, Wrap: true}}
	root := &Node{ID: 3, Type: "view", Selectable: selectionFlag(true), Children: []*Node{first, second}}
	roots := []*Node{root}
	engine.Render(roots, 0)
	startX, startY := textBoxCoordinate(engine, 1, 0)
	endX, endY := textBoxCoordinate(engine, 2, 24)
	engine.Pointer(engine.HitTest(startX, startY), "pointerdown", startX, startY)
	engine.Pointer(nil, "pointermove", endX, endY)
	if got := engine.SelectedText(); got != "first\nsec" {
		t.Fatalf("initial selected text = %q", got)
	}
	first.Text = "changed"
	engine.Render(roots, 0)
	if got := engine.SelectedText(); got != "" {
		t.Fatalf("changed content retained selection %q", got)
	}
	if first.SelectionStart != 0 || first.SelectionEnd != 0 || second.SelectionStart != 0 || second.SelectionEnd != 0 {
		t.Fatal("changed content retained selection ranges")
	}
}
