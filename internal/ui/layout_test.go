package ui

import (
	"reflect"
	"testing"

	"github.com/r1cardohj/vuedraw/internal/text"
)

type testMeasurer struct{}

func (testMeasurer) Measure(text string, size float64, _ any, _ float64) Size {
	return Size{Width: float64(len([]rune(text))) * size / 2, Height: size * 1.2}
}

func (testMeasurer) Layout(content string, width float64, size float64, _ any, _ string, _ float64) *text.Layout {
	layout := &text.Layout{Runes: []rune(content)}
	runes := layout.Runes
	sz := float32(size)
	perLine := int(width / (size / 2))
	if perLine < 1 {
		perLine = 1
	}
	start := 0
	longest := float32(0)
	for start < len(runes) || len(layout.Lines) == 0 {
		end := start
		for end < len(runes) && runes[end] != '\n' && end-start < perLine {
			end++
		}
		line := text.Line{
			X: 0, Y: float32(len(layout.Lines)) * sz * 1.2,
			Width: float32(end-start) * sz / 2, Height: sz * 1.2,
			Baseline: sz, Start: start, End: end,
		}
		for i := start; i < end; i++ {
			line.Glyphs = append(line.Glyphs, text.Glyph{X: float32(i-start) * sz / 2, Advance: sz / 2, Cluster: i, Runes: 1})
		}
		layout.Lines = append(layout.Lines, line)
		longest = max(longest, line.Width)
		if end < len(runes) && runes[end] == '\n' {
			end++
		}
		start = end
		if start >= len(runes) {
			break
		}
	}
	layout.Width = longest
	layout.Height = float32(len(layout.Lines)) * sz * 1.2
	return layout
}

type testScheduler struct {
	callbacks map[int]func(float64)
	nextID    int
	current   float64
}

func newTestScheduler() *testScheduler {
	return &testScheduler{callbacks: make(map[int]func(float64)), nextID: 1}
}

func (s *testScheduler) request(callback func(float64)) (int, error) {
	id := s.nextID
	s.nextID++
	s.callbacks[id] = callback
	return id, nil
}

func (s *testScheduler) cancel(id int) {
	delete(s.callbacks, id)
}

func (s *testScheduler) now() float64 {
	return s.current
}

func (s *testScheduler) advance(timestamp float64) {
	s.current = timestamp
	callbacks := s.callbacks
	s.callbacks = make(map[int]func(float64))
	for _, callback := range callbacks {
		callback(timestamp)
	}
}

type countingMeasurer struct {
	testMeasurer
	measures int
	layouts  int
}

func (m *countingMeasurer) Measure(content string, size float64, weight any, lineHeight float64) Size {
	m.measures++
	return m.testMeasurer.Measure(content, size, weight, lineHeight)
}

func (m *countingMeasurer) Layout(content string, width float64, size float64, weight any, spans string, lineHeight float64) *text.Layout {
	m.layouts++
	return m.testMeasurer.Layout(content, width, size, weight, spans, lineHeight)
}

func number(value float64) *float64 { return &value }

func scrollFixture() *Node {
	return &Node{ID: 1, Type: "scrollview", Style: Style{Width: 100.0, Height: 50.0, OverflowY: "scroll"}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 100.0, Height: 30.0, BackgroundColor: "#100000"}},
		{ID: 3, Type: "view", Style: Style{Width: 100.0, Height: 30.0, BackgroundColor: "#200000"}},
		{ID: 4, Type: "view", Style: Style{Width: 100.0, Height: 30.0, BackgroundColor: "#300000"}},
	}}
}

func TestFlexLayout(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 100.0, FlexDirection: "row", Gap: 10, AlignItems: "center"}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 40.0, Height: 20.0}},
		{ID: 3, Type: "view", Style: Style{Width: 60.0, Height: 30.0}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	if len(frame.Boxes) != 1 || len(frame.Boxes[0].Children) != 2 {
		t.Fatalf("unexpected boxes: %+v", frame.Boxes)
	}
	first, second := frame.Boxes[0].Children[0], frame.Boxes[0].Children[1]
	if first.X != 0 || first.Y != 40 || second.X != 50 || second.Y != 35 {
		t.Fatalf("unexpected flex positions: %+v %+v", first, second)
	}
}

func TestRenderScrollReusesLayoutAndPaintsNewContent(t *testing.T) {
	measurer := &countingMeasurer{}
	engine := NewEngine(measurer)
	root := scrollFixture()
	for i, child := range root.Children {
		child.Children = []*Node{{ID: 20 + i, Type: "text", Text: "row", Style: Style{FontSize: 16}}}
	}
	engine.Render([]*Node{root}, 0)
	measures, layouts := measurer.measures, measurer.layouts

	engine.WheelImmediate(engine.FindBox(2), 30)
	frame := engine.RenderScroll()
	if measurer.measures != measures || measurer.layouts != layouts {
		t.Fatalf("scroll remeasured text: measures %d -> %d, layouts %d -> %d", measures, measurer.measures, layouts, measurer.layouts)
	}
	if got := frame.Boxes[0].ScrollTop; got != 30 {
		t.Fatalf("scroll top = %v, want 30", got)
	}
	if got := frame.Boxes[0].Children[2].Y; got != 30 {
		t.Fatalf("new row y = %v, want 30", got)
	}
	foundNewRow := false
	for _, command := range frame.Commands {
		if command.Owner == 4 && command.Kind == "rect" {
			foundNewRow = true
		}
	}
	if !foundNewRow {
		t.Fatal("row entering the viewport was not painted")
	}
	want := engine.Render([]*Node{root}, 0)
	if !reflect.DeepEqual(frame.Commands, want.Commands) {
		t.Fatalf("scroll commands differ from full render\ngot:  %#v\nwant: %#v", frame.Commands, want.Commands)
	}
}

func TestRenderScrollNestedMatchesFullRender(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	nested := &Node{ID: 2, Type: "scrollview", Style: Style{Width: 100.0, Height: 30.0, OverflowY: "scroll"}, Children: []*Node{
		{ID: 4, Type: "view", Style: Style{Width: 100.0, Height: 30.0, BackgroundColor: "#100000"}},
		{ID: 5, Type: "view", Style: Style{Width: 100.0, Height: 30.0, BackgroundColor: "#200000"}},
		{ID: 6, Type: "view", Style: Style{Width: 100.0, Height: 30.0, BackgroundColor: "#300000"}},
	}}
	root := &Node{ID: 1, Type: "scrollview", Style: Style{Width: 100.0, Height: 50.0, OverflowY: "scroll"}, Children: []*Node{
		nested,
		{ID: 3, Type: "view", Style: Style{Width: 100.0, Height: 60.0}},
	}}
	engine.Render([]*Node{root}, 0)
	engine.WheelImmediate(engine.FindBox(1), 20)
	engine.WheelImmediate(engine.FindBox(2), 20)
	frame := engine.RenderScroll()
	if got := engine.FindBox(2).Y; got != -20 {
		t.Fatalf("nested scroll y = %v, want -20", got)
	}
	if got := engine.FindBox(4).Y; got != -40 {
		t.Fatalf("nested content y = %v, want -40", got)
	}
	want := engine.Render([]*Node{root}, 0)
	if !reflect.DeepEqual(frame.Commands, want.Commands) {
		t.Fatalf("nested scroll commands differ from full render\ngot:  %#v\nwant: %#v", frame.Commands, want.Commands)
	}
}

func TestScrollAnimationAndReverse(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	changes := 0
	engine.SetOnChange(func() {
		changes++
		engine.Render(engine.roots, engine.focusedID)
	})
	engine.Render([]*Node{scrollFixture()}, 0)
	scheduler.current = 1000
	box := engine.FindBox(1)
	if box.MaxScrollY != 40 {
		t.Fatalf("max scroll = %v, want 40", box.MaxScrollY)
	}
	engine.Wheel(engine.FindBox(2), 120)
	if len(scheduler.callbacks) != 1 {
		t.Fatalf("pending frames = %d, want 1", len(scheduler.callbacks))
	}
	scheduler.advance(1000)
	if got := engine.FindBox(1).ScrollTop; got != 0 {
		t.Fatalf("first frame scroll = %v, want 0", got)
	}
	scheduler.advance(1050)
	if got := engine.FindBox(1).ScrollTop; got <= 0 || got >= 40 {
		t.Fatalf("ease-out scroll = %v, want between ends", got)
	}
	engine.Wheel(engine.FindBox(1), -120)
	scheduler.advance(1100)
	scheduler.advance(1250)
	if got := engine.FindBox(1).ScrollTop; got != 0 {
		t.Fatalf("reverse scroll = %v, want 0", got)
	}
	if changes == 0 {
		t.Fatal("scroll changes were not reported")
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("settled scroll kept an animation frame")
	}
}

func TestWheelStartsAtEventTimestamp(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	engine.Render([]*Node{scrollFixture()}, 0)
	scheduler.current = 500
	engine.Wheel(engine.FindBox(1), 120)
	scheduler.advance(516)
	if got := engine.FindBox(1).ScrollTop; got <= 0 {
		t.Fatalf("first wheel frame scroll = %v, want visible movement", got)
	}
}

func TestImmediateScrollTracksContinuousDeltas(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	changes := 0
	engine.SetOnChange(func() {
		changes++
		engine.Render(engine.roots, engine.focusedID)
	})
	engine.Render([]*Node{scrollFixture()}, 0)

	engine.WheelImmediate(engine.FindBox(2), 12.5)
	if got := engine.FindBox(1).ScrollTop; got != 12.5 {
		t.Fatalf("immediate scroll = %v, want 12.5", got)
	}
	engine.WheelImmediate(engine.FindBox(1), 3.25)
	if got := engine.FindBox(1).ScrollTop; got != 15.75 {
		t.Fatalf("accumulated scroll = %v, want 15.75", got)
	}
	engine.WheelImmediate(engine.FindBox(1), -4.75)
	if got := engine.FindBox(1).ScrollTop; got != 11 {
		t.Fatalf("reverse scroll = %v, want 11", got)
	}
	engine.WheelImmediate(engine.FindBox(1), 100)
	if got := engine.FindBox(1).ScrollTop; got != 40 {
		t.Fatalf("clamped scroll = %v, want 40", got)
	}
	if changes != 4 {
		t.Fatalf("change notifications = %d, want 4", changes)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("immediate scroll scheduled an ease-out frame")
	}
}

func TestImmediateScrollInterruptsWheelAnimation(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	engine.Render([]*Node{scrollFixture()}, 0)

	engine.Wheel(engine.FindBox(1), 120)
	scheduler.advance(0)
	engine.WheelImmediate(engine.FindBox(1), 5)
	scheduler.advance(16)
	if got := engine.FindBox(1).ScrollTop; got != 5 {
		t.Fatalf("scroll returned to stale animation target: %v, want 5", got)
	}
}

func nestedScrollFixture() *Node {
	return &Node{ID: 10, Type: "scrollview", Style: Style{Width: 100, Height: 50, OverflowY: "scroll"}, Children: []*Node{
		{ID: 11, Type: "scrollview", Style: Style{Width: 100, Height: 20, OverflowY: "scroll"}, Children: []*Node{
			{ID: 12, Type: "view", Style: Style{Width: 100, Height: 40}},
		}},
		{ID: 13, Type: "view", Style: Style{Width: 100, Height: 60}},
	}}
}

func TestImmediateScrollFallsThroughAtInnerBoundary(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	root := nestedScrollFixture()
	root.Children[0].ScrollTop = 20
	engine.Render([]*Node{root}, 0)

	engine.WheelImmediate(engine.FindBox(12), 10)
	if got := engine.FindBox(11).ScrollTop; got != 20 {
		t.Fatalf("inner scroll moved past its boundary: %v", got)
	}
	if got := engine.FindBox(10).ScrollTop; got != 10 {
		t.Fatalf("outer scroll = %v, want 10", got)
	}
}

func TestWheelFallsThroughAtInnerBoundary(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	root := nestedScrollFixture()
	root.Children[0].ScrollTop = 20
	engine.Render([]*Node{root}, 0)

	engine.Wheel(engine.FindBox(12), 120)
	scheduler.advance(0)
	scheduler.advance(150)
	if got := engine.FindBox(11).ScrollTop; got != 20 {
		t.Fatalf("inner scroll moved past its boundary: %v", got)
	}
	if got := engine.FindBox(10).ScrollTop; got != 30 {
		t.Fatalf("outer scroll = %v, want 30", got)
	}
}

func TestScrollbarTrackAndDrag(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	root := scrollFixture()
	root.ScrollTop = 20
	engine.Render([]*Node{root}, 0)
	bar := engine.FindBox(1)
	engine.Pointer(bar, "pointerdown", 95, 45)
	scheduler.advance(0)
	scheduler.advance(150)
	if got := engine.FindBox(1).ScrollTop; got != 40 {
		t.Fatalf("track page scroll = %v, want 40", got)
	}

	engine.Render([]*Node{root}, 0)
	bar = engine.FindBox(1)
	engine.Pointer(bar, "pointerdown", 95, 45)
	engine.Pointer(bar, "pointermove", 95, 55)
	scheduler.advance(200)
	if got := engine.FindBox(1).ScrollTop; got != 40 {
		t.Fatalf("drag beyond end = %v, want 40", got)
	}
	engine.Pointer(bar, "pointerup", 95, 55)
	if got := engine.FindBox(1).ScrollTop; got != 40 {
		t.Fatalf("pointerup scroll = %v, want 40", got)
	}
}

func TestUTF16Prefix(t *testing.T) {
	value := "A😀B"
	if got := utf16Prefix(value, 3); got != "A😀" {
		t.Fatalf("UTF-16 prefix = %q, want A😀", got)
	}
	if got := utf16Prefix(value, 2); got != "A" {
		t.Fatalf("split surrogate prefix = %q, want A", got)
	}
}

func TestInputSelectionHighlight(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	input := &Node{
		ID: 1, Type: "input", Value: "A😀B", Cursor: 3, SelectionStart: 1, SelectionEnd: 3,
		Style: Style{Width: 200.0, Height: 30.0, FontSize: 16},
	}
	commands := engine.Render([]*Node{input}, 1).Commands
	if len(commands) != 2 {
		t.Fatalf("selected input commands = %+v, want highlight and text without caret", commands)
	}
	highlight := commands[0]
	if highlight.Kind != "rect" || highlight.Color != "#007aff66" {
		t.Fatalf("selection highlight = %+v", highlight)
	}
	if highlight.X != 8 || highlight.Width != 8 || highlight.Height != 19.2 {
		t.Fatalf("selection geometry = x %v width %v height %v", highlight.X, highlight.Width, highlight.Height)
	}
	if highlight.Clip == nil || highlight.Clip.Width != 200 {
		t.Fatalf("selection clip = %+v", highlight.Clip)
	}
	if commands := engine.Render([]*Node{input}, 0).Commands; len(commands) != 1 || commands[0].Kind != "text" {
		t.Fatalf("unfocused input retained selection highlight: %+v", commands)
	}
}

func TestTranslucentBackgroundComposesTextBase(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 100.0, BackgroundColor: "#ffffff"}}
	button := &Node{ID: 2, Type: "view", Style: Style{Width: 200.0, Height: 40.0, BackgroundColor: "#78788024"}}
	label := &Node{ID: 3, Type: "text", Style: Style{Width: 100.0, Height: 20.0}, Text: "apple"}
	root.Children = []*Node{button}
	button.Children = []*Node{label}
	frame := engine.Render([]*Node{root}, 0)
	var found *Command
	for i := range frame.Commands {
		if frame.Commands[i].Kind == "text" {
			found = &frame.Commands[i]
		}
	}
	if found == nil {
		t.Fatal("no text command emitted")
	}
	if found.Background != "#ececed" {
		t.Fatalf("text background = %q, want translucent button composed over white (#ececed)", found.Background)
	}
	if !found.Opaque {
		t.Fatal("composed opaque surface should keep subpixel rendering")
	}
}

func TestTranslucentBackgroundWithoutOpaqueAncestor(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	button := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 40.0, BackgroundColor: "#78788024"}}
	label := &Node{ID: 2, Type: "text", Style: Style{Width: 100.0, Height: 20.0}, Text: "apple"}
	button.Children = []*Node{label}
	frame := engine.Render([]*Node{button}, 0)
	for _, command := range frame.Commands {
		if command.Kind == "text" && (command.Background != "" || command.Opaque) {
			t.Fatalf("text over unknown surface = background %q opaque %v, want grayscale", command.Background, command.Opaque)
		}
	}
}

func TestBackgroundWithoutClip(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "button", Style: Style{Width: 100.0, Height: 40.0, BackgroundColor: "#2563eb"}}
	frame := engine.Render([]*Node{root}, 0)
	if len(frame.Commands) == 0 || frame.Commands[0].Clip != nil {
		t.Fatalf("unclipped background commands = %+v", frame.Commands)
	}
}

func TestBorderWithoutBackground(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 100.0, Height: 40.0, BorderColor: "#d0d7de", BorderTopWidth: number(1)}}
	frame := engine.Render([]*Node{root}, 0)
	if len(frame.Commands) == 0 || frame.Commands[0].Kind != "rect" {
		t.Fatalf("border-only view commands = %+v", frame.Commands)
	}
	rect := frame.Commands[0]
	if rect.BorderWidths != [4]float64{1, 0, 0, 0} || rect.BorderColor != "#d0d7de" {
		t.Fatalf("border fields = %+v", rect)
	}
	if rect.Color != "#00000000" {
		t.Fatalf("border-only fill = %q, want transparent", rect.Color)
	}
}

func TestScrollbarPressFeedback(t *testing.T) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	root := scrollFixture()
	engine.Render([]*Node{root}, 0)
	if got := engine.FindBox(1).Scrollbar.Width; got != 8 {
		t.Fatalf("idle scrollbar width = %v, want 8", got)
	}
	engine.Pointer(engine.FindBox(1), "pointerdown", 95, 10)
	scheduler.advance(0)
	scheduler.advance(50)
	if got := engine.FindBox(1).Scrollbar.Width; got != 8 {
		t.Fatalf("pressed transition width = %v, want fixed 8", got)
	}
	scheduler.advance(100)
	bar := engine.FindBox(1).Scrollbar
	if bar.Width != 8 || bar.Color != "#0000008c" {
		t.Fatalf("pressed scrollbar = width %v color %q", bar.Width, bar.Color)
	}
	engine.Pointer(engine.FindBox(1), "pointermove", 95, 20)
	scheduler.advance(150)
	bar = engine.FindBox(1).Scrollbar
	if bar.Color != "#0000008c" {
		t.Fatalf("moving restarted the press transition: %q", bar.Color)
	}
	engine.Pointer(engine.FindBox(1), "pointerup", 95, 20)
	scheduler.advance(200)
	scheduler.advance(300)
	bar = engine.FindBox(1).Scrollbar
	if bar.Width != 8 || bar.Color != "#00000059" {
		t.Fatalf("released scrollbar = width %v color %q", bar.Width, bar.Color)
	}
}

func TestScrollClippingAndPrune(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := scrollFixture()
	root.ScrollTop = 40
	frame := engine.Render([]*Node{root}, 0)
	if len(frame.Commands) == 0 || frame.Commands[0].Clip == nil || frame.Commands[0].Clip.Height != 20 {
		t.Fatalf("visible child was not clipped: %+v", frame.Commands)
	}
	if engine.HitTest(10, 60) != nil {
		t.Fatal("clipped content accepted a pointer hit")
	}
	engine.Render(nil, 0)
	if len(engine.states) != 0 || len(engine.active) != 0 {
		t.Fatal("removed nodes retained scroll state")
	}
}

func TestRowStretchEqualizesCellHeights(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 200, Height: 100})
	row := &Node{ID: 1, Type: "view", Style: Style{FlexDirection: "row", AlignItems: "stretch", Width: "100%"}, Children: []*Node{
		{ID: 2, Type: "text", Text: "one", Style: Style{FontSize: 16}},
		{ID: 3, Type: "text", Text: "two\nlines", Style: Style{FontSize: 16}},
	}}
	frame := engine.Render([]*Node{row}, 0)
	boxes := frame.Boxes[0].Children
	if boxes[0].Height != boxes[1].Height {
		t.Fatalf("stretch heights = %v, %v", boxes[0].Height, boxes[1].Height)
	}
}
