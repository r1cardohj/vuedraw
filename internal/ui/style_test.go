package ui

import "testing"

func TestMarginInFlowAndIntrinsicSize(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 200.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 40.0, Height: 20.0, Margin: number(10)}},
		{ID: 3, Type: "view", Style: Style{Width: 40.0, Height: 20.0, MarginLeft: number(5), MarginTop: number(2)}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	first, second := frame.Boxes[0].Children[0], frame.Boxes[0].Children[1]
	if first.X != 10 || first.Y != 10 {
		t.Fatalf("first child: got (%v, %v), want (10, 10)", first.X, first.Y)
	}
	if second.X != 5 || second.Y != 42 {
		t.Fatalf("second child: got (%v, %v), want (5, 42)", second.X, second.Y)
	}

	intrinsic := &Node{ID: 1, Type: "view", Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 40.0, Height: 20.0, Margin: number(10)}},
	}}
	frame = engine.Render([]*Node{intrinsic}, 0)
	if frame.Boxes[0].Width != 60 || frame.Boxes[0].Height != 40 {
		t.Fatalf("intrinsic size: got %v×%v, want 60×40", frame.Boxes[0].Width, frame.Boxes[0].Height)
	}
}

func TestRootMarginOffsetsRoot(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 50.0, Height: 50.0, Margin: number(10)}}
	frame := engine.Render([]*Node{root}, 0)
	if frame.Boxes[0].X != 10 || frame.Boxes[0].Y != 10 {
		t.Fatalf("root: got (%v, %v), want (10, 10)", frame.Boxes[0].X, frame.Boxes[0].Y)
	}
}

func TestMinMaxClamp(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 200.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 100.0, Height: 10.0, MaxWidth: 60.0}},
		{ID: 3, Type: "view", Style: Style{Width: 50.0, Height: 10.0, MinWidth: 80.0}},
		{ID: 4, Type: "view", Style: Style{Width: 150.0, Height: 10.0, MaxWidth: "50%"}},
		{ID: 5, Type: "view", Style: Style{Width: 10.0, Height: 10.0, MinWidth: 90.0, MaxWidth: 50.0}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	children := frame.Boxes[0].Children
	if children[0].Width != 60 {
		t.Fatalf("maxWidth: got %v, want 60", children[0].Width)
	}
	if children[1].Width != 80 {
		t.Fatalf("minWidth: got %v, want 80", children[1].Width)
	}
	if children[2].Width != 100 {
		t.Fatalf("percent maxWidth: got %v, want 100", children[2].Width)
	}
	if children[3].Width != 90 {
		t.Fatalf("min over max: got %v, want 90", children[3].Width)
	}
}

func TestFlexGrowRedistributesAroundMaxWidth(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 50.0, FlexDirection: "row"}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Height: 10.0, FlexGrow: number(1), MaxWidth: 80.0}},
		{ID: 3, Type: "view", Style: Style{Height: 10.0, FlexGrow: number(1)}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	first, second := frame.Boxes[0].Children[0], frame.Boxes[0].Children[1]
	if first.Width != 80 {
		t.Fatalf("clamped child: got %v, want 80", first.Width)
	}
	if second.Width != 120 || second.X != 80 {
		t.Fatalf("redistributed child: got %v at %v, want 120 at 80", second.Width, second.X)
	}
}

func TestFlexGrowZeroBasisIgnoresPercentContent(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	panel := &Node{ID: 4, Type: "view", Style: Style{Width: 64.0, Height: 20.0}}
	stage := &Node{ID: 3, Type: "view", Style: Style{Width: "100%", Height: 40.0, FlexDirection: "row"}, Children: []*Node{panel}}
	right := &Node{ID: 2, Type: "view", Style: Style{FlexGrow: number(1)}, Children: []*Node{stage}}
	left := &Node{ID: 1, Type: "view", Style: Style{FlexGrow: number(1)}, Children: []*Node{{ID: 5, Type: "text", Text: "hi"}}}
	root := &Node{ID: 0, Type: "view", Style: Style{Width: 400.0, Height: 100.0, FlexDirection: "row"}, Children: []*Node{left, right}}
	engine.Render([]*Node{root}, 0)
	l0, r0 := engine.FindBox(1), engine.FindBox(2)
	panel.Style.Width = 220.0
	engine.Render([]*Node{root}, 0)
	l1, r1 := engine.FindBox(1), engine.FindBox(2)
	if l0.Width != l1.Width || r0.Width != r1.Width || r0.X != r1.X {
		t.Fatalf("grow split shifted: left %v->%v right %v@%v->%v@%v", l0.Width, l1.Width, r0.Width, r0.X, r1.Width, r1.X)
	}
	if l1.Width != 200 || r1.Width != 200 {
		t.Fatalf("equal split = %v/%v, want 200/200", l1.Width, r1.Width)
	}
}

func TestFlexShrinkRespectsMinWidth(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 100.0, Height: 50.0, FlexDirection: "row"}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 80.0, Height: 10.0, MinWidth: 60.0}},
		{ID: 3, Type: "view", Style: Style{Width: 80.0, Height: 10.0}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	first, second := frame.Boxes[0].Children[0], frame.Boxes[0].Children[1]
	if first.Width != 60 {
		t.Fatalf("clamped child: got %v, want 60", first.Width)
	}
	if second.Width != 40 || second.X != 60 {
		t.Fatalf("shrunk child: got %v at %v, want 40 at 60", second.Width, second.X)
	}
}

func TestAbsoluteInsetsAndOutOfFlow(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 100.0, Padding: number(10)}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 40.0, Height: 20.0}},
		{ID: 3, Type: "view", Style: Style{Width: 30.0, Height: 10.0, Position: "absolute", Left: 5.0, Top: 6.0}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	flow, overlay := frame.Boxes[0].Children[0], frame.Boxes[0].Children[1]
	if flow.X != 10 || flow.Y != 10 {
		t.Fatalf("flow child: got (%v, %v), want (10, 10)", flow.X, flow.Y)
	}
	if overlay.X != 15 || overlay.Y != 16 {
		t.Fatalf("absolute child: got (%v, %v), want (15, 16)", overlay.X, overlay.Y)
	}

	intrinsic := &Node{ID: 1, Type: "view", Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 40.0, Height: 20.0}},
		{ID: 3, Type: "view", Style: Style{Width: 100.0, Height: 100.0, Position: "absolute"}},
	}}
	frame = engine.Render([]*Node{intrinsic}, 0)
	if frame.Boxes[0].Width != 40 || frame.Boxes[0].Height != 20 {
		t.Fatalf("absolute contributes to intrinsic size: got %v×%v, want 40×20", frame.Boxes[0].Width, frame.Boxes[0].Height)
	}
}

func TestAbsoluteStretchBetweenInsets(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 100.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Position: "absolute", Left: 10.0, Right: 20.0, Top: 5.0, Bottom: 15.0}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	overlay := frame.Boxes[0].Children[0]
	if overlay.X != 10 || overlay.Y != 5 || overlay.Width != 170 || overlay.Height != 80 {
		t.Fatalf("stretched absolute: got (%v, %v) %v×%v, want (10, 5) 170×80", overlay.X, overlay.Y, overlay.Width, overlay.Height)
	}

	rightOnly := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 100.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 30.0, Height: 10.0, Position: "absolute", Right: 10.0, Bottom: 10.0}},
	}}
	frame = engine.Render([]*Node{rightOnly}, 0)
	overlay = frame.Boxes[0].Children[0]
	if overlay.X != 160 || overlay.Y != 80 {
		t.Fatalf("right/bottom anchored: got (%v, %v), want (160, 80)", overlay.X, overlay.Y)
	}
}

func TestAbsoluteInsetShorthand(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 100.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Position: "absolute", Inset: 10.0}},
		{ID: 3, Type: "view", Style: Style{Width: 5.0, Height: 5.0, Position: "absolute", Inset: 10.0, Left: 30.0}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	stretched, overridden := frame.Boxes[0].Children[0], frame.Boxes[0].Children[1]
	if stretched.X != 10 || stretched.Y != 10 || stretched.Width != 180 || stretched.Height != 80 {
		t.Fatalf("inset stretch: got (%v, %v) %v×%v, want (10, 10) 180×80", stretched.X, stretched.Y, stretched.Width, stretched.Height)
	}
	if overridden.X != 30 {
		t.Fatalf("explicit side over inset: got x=%v, want 30", overridden.X)
	}
}

func TestZIndexPaintAndHitOrder(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 100.0, Height: 100.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 100.0, Height: 100.0, BackgroundColor: "#111111", ZIndex: 2}},
		{ID: 3, Type: "view", Style: Style{Width: 100.0, Height: 100.0, BackgroundColor: "#222222", ZIndex: 1}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	var rects []Command
	for _, command := range frame.Commands {
		if command.Kind == "rect" {
			rects = append(rects, command)
		}
	}
	if len(rects) != 2 || rects[0].Color != "#222222" || rects[1].Color != "#111111" {
		t.Fatalf("paint order: got %+v, want #222222 then #111111", rects)
	}
	if hit := engine.HitTest(5, 5); hit == nil || hit.Node.ID != 2 {
		t.Fatalf("hit test: got %+v, want node 2", hit)
	}
}

func TestOpacityMultipliesColors(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 100.0, Height: 100.0, BackgroundColor: "#ff0000", Opacity: number(0.5)}, Children: []*Node{
		{ID: 2, Type: "text", Text: "hi", Style: Style{Color: "#000000", FontSize: 16}},
		{ID: 3, Type: "view", Style: Style{Width: 10.0, Height: 10.0, BackgroundColor: "#00ff00", Opacity: number(0.5)}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	var bg, nested, textColor string
	opaque := true
	for _, command := range frame.Commands {
		switch {
		case command.Kind == "rect" && command.Color != "" && command.Width == 100:
			bg = command.Color
		case command.Kind == "rect" && command.Width == 10:
			nested = command.Color
		case command.Kind == "text":
			textColor = command.Color
			opaque = command.Opaque
		}
	}
	if bg != "#ff000080" {
		t.Fatalf("root background: got %v, want #ff000080", bg)
	}
	if nested != "#00ff0040" {
		t.Fatalf("nested background: got %v, want #00ff0040", nested)
	}
	if textColor != "#00000080" {
		t.Fatalf("text color: got %v, want #00000080", textColor)
	}
	if opaque {
		t.Fatal("translucent text must not use subpixel rendering")
	}
}

func TestTransformTranslate(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 100.0, Height: 100.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 40.0, Height: 20.0, Transform: "translate(10px, 5px)"}},
		{ID: 3, Type: "view", Style: Style{Width: 40.0, Height: 20.0}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	first, second := frame.Boxes[0].Children[0], frame.Boxes[0].Children[1]
	if first.X != 10 || first.Y != 5 {
		t.Fatalf("translated child: got (%v, %v), want (10, 5)", first.X, first.Y)
	}
	if second.Y != 20 {
		t.Fatalf("sibling flow: got y=%v, want 20", second.Y)
	}
	if hit := engine.HitTest(15, 10); hit == nil || hit.Node.ID != 2 {
		t.Fatalf("hit inside translated box: got %+v, want node 2", hit)
	}
	if hit := engine.HitTest(5, 2); hit == nil || hit.Node.ID != 1 {
		t.Fatalf("hit at vacated origin: got %+v, want node 1", hit)
	}
}

func TestTransformScale(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 200.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 40.0, Height: 20.0, Transform: "scale(2)"}, Children: []*Node{
			{ID: 3, Type: "text", Text: "ab", Style: Style{FontSize: 16}},
		}},
		{ID: 4, Type: "view", Style: Style{Width: 40.0, Height: 20.0}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	scaled, sibling := frame.Boxes[0].Children[0], frame.Boxes[0].Children[1]
	if scaled.Width != 80 || scaled.Height != 40 {
		t.Fatalf("scaled size: got %v×%v, want 80×40", scaled.Width, scaled.Height)
	}
	if scaled.X != -20 || scaled.Y != -10 {
		t.Fatalf("center origin: got (%v, %v), want (-20, -10)", scaled.X, scaled.Y)
	}
	if sibling.Y != 20 {
		t.Fatalf("sibling flow: got y=%v, want 20", sibling.Y)
	}
	var fontSize float64
	for _, command := range frame.Commands {
		if command.Kind == "text" {
			fontSize = command.FontSize
		}
	}
	if fontSize != 32 {
		t.Fatalf("scaled text: got fontSize %v, want 32", fontSize)
	}
}

func TestTransformNestedCompose(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 100.0, Height: 100.0, Transform: "scale(2)"}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 10.0, Height: 10.0, Transform: "translate(10px, 0px)"}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	child := frame.Boxes[0].Children[0]
	if child.X != -30 || child.Y != -50 {
		t.Fatalf("nested translate under scale: got (%v, %v), want (-30, -50)", child.X, child.Y)
	}
	if child.Width != 20 || child.Height != 20 {
		t.Fatalf("nested scale: got %v×%v, want 20×20", child.Width, child.Height)
	}
}

func TestWithOpacity(t *testing.T) {
	cases := []struct {
		color   string
		opacity float64
		want    string
	}{
		{"#ffffff", 1, "#ffffff"},
		{"#ffffff", 0.5, "#ffffff80"},
		{"#fff", 0.5, "#ffffff80"},
		{"#ff000080", 0.5, "#ff000040"},
		{"#ff0000", 0, "#ff000000"},
		{"", 0.5, ""},
	}
	for _, c := range cases {
		if got := withOpacity(c.color, c.opacity); got != c.want {
			t.Fatalf("withOpacity(%q, %v): got %q, want %q", c.color, c.opacity, got, c.want)
		}
	}
}