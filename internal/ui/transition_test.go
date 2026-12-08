package ui

import "testing"

func transitionEngine() (*Engine, *testScheduler) {
	scheduler := newTestScheduler()
	engine := NewEngine(testMeasurer{})
	engine.SetFrameScheduler(scheduler.request, scheduler.cancel, scheduler.now)
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	return engine, scheduler
}

func transitionFixture() *Node {
	return &Node{
		ID: 1, Type: "view",
		Style: Style{Width: 100.0, Height: 100.0, BackgroundColor: "#ff0000", Transition: "opacity 200ms linear"},
	}
}

func TestTransitionOpacityInterpolates(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := transitionFixture()
	if got := engine.Render([]*Node{node}, 0).Commands[0].Color; got != "#ff0000" {
		t.Fatalf("initial color = %q, want #ff0000", got)
	}
	node.Style.Opacity = number(0)
	if got := engine.Render([]*Node{node}, 0).Commands[0].Color; got != "#ff0000" {
		t.Fatalf("target change jumped to %q, want held #ff0000", got)
	}
	scheduler.advance(0)
	scheduler.advance(100)
	if got := engine.Render(engine.roots, 0).Commands[0].Color; got != "#ff000080" {
		t.Fatalf("midpoint color = %q, want #ff000080", got)
	}
	scheduler.advance(200)
	if got := engine.Render(engine.roots, 0).Commands[0].Color; got != "#ff000000" {
		t.Fatalf("final color = %q, want #ff000000", got)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("settled transition kept an animation frame")
	}
}

func TestTransitionTransformTranslate(t *testing.T) {
	engine, scheduler := transitionEngine()
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 100.0, Height: 100.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 40.0, Height: 20.0, Transform: "translate(0px, 0px)", Transition: "transform 200ms linear"}},
	}}
	engine.Render([]*Node{root}, 0)
	root.Children[0].Style.Transform = "translate(100px, 0px)"
	engine.Render([]*Node{root}, 0)
	scheduler.advance(0)
	scheduler.advance(100)
	engine.Render(engine.roots, 0)
	if got := engine.FindBox(2).X; got != 50 {
		t.Fatalf("midpoint X = %v, want 50", got)
	}
	scheduler.advance(200)
	engine.Render(engine.roots, 0)
	if got := engine.FindBox(2).X; got != 100 {
		t.Fatalf("final X = %v, want 100", got)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("settled transition kept an animation frame")
	}
}

func TestIndeterminateProgressUsesNativeFrames(t *testing.T) {
	engine, scheduler := transitionEngine()
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 6.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: "30%", Height: 6.0, Indeterminate: true}},
	}}
	engine.Render([]*Node{root}, 0)
	if got := engine.FindBox(2).X; got != -60 {
		t.Fatalf("initial X = %v, want -60", got)
	}
	scheduler.advance(600)
	if got := engine.FindBox(2).X; got != 70 {
		t.Fatalf("midpoint X = %v, want 70", got)
	}
	scheduler.advance(1200)
	if got := engine.FindBox(2).X; got != -60 {
		t.Fatalf("looped X = %v, want -60", got)
	}
	if len(scheduler.callbacks) != 1 {
		t.Fatal("indeterminate progress did not keep its native frame")
	}
	root.Children[0].Style.Indeterminate = false
	engine.RenderPaint([]*Node{root}, 0)
	if got := engine.FindBox(2).X; got != 0 {
		t.Fatalf("stopped X = %v, want 0", got)
	}
	scheduler.advance(1800)
	if len(scheduler.callbacks) != 0 || len(engine.indeterminate) != 0 {
		t.Fatal("stopped indeterminate progress kept animation state")
	}
}

func TestIndeterminateProgressReduceMotion(t *testing.T) {
	engine, scheduler := transitionEngine()
	engine.SetReduceMotion(true)
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 200.0, Height: 6.0}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: "30%", Height: 6.0, Indeterminate: true}},
	}}
	engine.Render([]*Node{root}, 0)
	if got := engine.FindBox(2).X; got != 0 {
		t.Fatalf("reduced motion X = %v, want 0", got)
	}
	if len(scheduler.callbacks) != 0 || len(engine.indeterminate) != 0 {
		t.Fatal("reduced motion scheduled indeterminate progress")
	}
}

func TestTransitionColorMixesInOklab(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := transitionFixture()
	node.Style.Transition = "background-color 200ms linear"
	engine.Render([]*Node{node}, 0)
	node.Style.BackgroundColor = "#0000ff"
	engine.Render([]*Node{node}, 0)
	scheduler.advance(0)
	scheduler.advance(100)
	midpoint := engine.Render(engine.roots, 0).Commands[0].Color
	if midpoint == "#800080" || midpoint == "#7f007f" {
		t.Fatalf("midpoint %q is an sRGB mix, want Oklab", midpoint)
	}
	scheduler.advance(200)
	if got := engine.Render(engine.roots, 0).Commands[0].Color; got != "#0000ff" {
		t.Fatalf("final color = %q, want #0000ff", got)
	}
}

func TestTransitionFadeFromTransparentKeepsHue(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := transitionFixture()
	node.Style.BackgroundColor = ""
	node.Style.Transition = "background-color 200ms linear"
	engine.Render([]*Node{node}, 0)
	node.Style.BackgroundColor = "#ff0000"
	engine.Render([]*Node{node}, 0)
	scheduler.advance(0)
	scheduler.advance(100)
	if got := engine.Render(engine.roots, 0).Commands[0].Color; got != "#ff000080" {
		t.Fatalf("midpoint color = %q, want #ff000080", got)
	}
}

func TestTransitionDelayHoldsFrom(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := transitionFixture()
	node.Style.Transition = "opacity 100ms linear 100ms"
	engine.Render([]*Node{node}, 0)
	node.Style.Opacity = number(0)
	engine.Render([]*Node{node}, 0)
	scheduler.advance(0)
	scheduler.advance(50)
	if got := engine.Render(engine.roots, 0).Commands[0].Color; got != "#ff0000" {
		t.Fatalf("delay color = %q, want held #ff0000", got)
	}
	scheduler.advance(150)
	if got := engine.Render(engine.roots, 0).Commands[0].Color; got != "#ff000080" {
		t.Fatalf("midpoint color = %q, want #ff000080", got)
	}
	scheduler.advance(200)
	if got := engine.Render(engine.roots, 0).Commands[0].Color; got != "#ff000000" {
		t.Fatalf("final color = %q, want #ff000000", got)
	}
}

func TestTransitionRetargetKeepsCurrentValue(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := transitionFixture()
	engine.Render([]*Node{node}, 0)
	node.Style.Opacity = number(0)
	engine.Render([]*Node{node}, 0)
	scheduler.advance(0)
	scheduler.advance(100)
	node.Style.Opacity = number(1)
	engine.Render([]*Node{node}, 0)
	scheduler.advance(200)
	scheduler.advance(300)
	if got := engine.Render(engine.roots, 0).Commands[0].Color; got != "#ff0000bf" {
		t.Fatalf("retarget midpoint color = %q, want #ff0000bf", got)
	}
	scheduler.advance(400)
	if got := engine.Render(engine.roots, 0).Commands[0].Color; got != "#ff0000" {
		t.Fatalf("retarget final color = %q, want #ff0000", got)
	}
}

func TestTransitionNewElementStartsAtTarget(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := transitionFixture()
	node.Style.Opacity = number(0)
	if got := engine.Render([]*Node{node}, 0).Commands[0].Color; got != "#ff000000" {
		t.Fatalf("new element color = %q, want #ff000000", got)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("new element scheduled an animation frame")
	}
}

func TestTransitionUnlistedPropertyJumps(t *testing.T) {
	engine, _ := transitionEngine()
	node := transitionFixture()
	engine.Render([]*Node{node}, 0)
	node.Style.BackgroundColor = "#00ff00"
	if got := engine.Render([]*Node{node}, 0).Commands[0].Color; got != "#00ff00" {
		t.Fatalf("unlisted property color = %q, want immediate #00ff00", got)
	}
}

func TestTransitionPruneAndClose(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := transitionFixture()
	engine.Render([]*Node{node}, 0)
	node.Style.Opacity = number(0)
	engine.Render([]*Node{node}, 0)
	if len(engine.transitions) != 1 {
		t.Fatalf("transitions = %d, want 1", len(engine.transitions))
	}
	engine.Render([]*Node{}, 0)
	if len(engine.transitions) != 0 {
		t.Fatalf("removed element kept transition state: %d", len(engine.transitions))
	}
	engine.Render([]*Node{node}, 0)
	node.Style.Opacity = number(1)
	engine.Render([]*Node{node}, 0)
	engine.Close()
	if len(engine.transitions) != 0 || len(scheduler.callbacks) != 0 {
		t.Fatal("Close kept transition state or frames")
	}
}

func TestParseTransition(t *testing.T) {
	specs := parseTransition("opacity 200ms ease-out, transform 0.3s cubic-bezier(0.2, 0, 0, 1) 50ms, background-color 150ms")
	if len(specs) != 3 {
		t.Fatalf("specs = %d, want 3", len(specs))
	}
	opacity := specs["opacity"]
	if opacity.duration != 200 || opacity.delay != 0 || opacity.ease(0.5) <= 0.5 {
		t.Fatalf("opacity spec = %+v", opacity)
	}
	transform := specs["transform"]
	if transform.duration != 300 || transform.delay != 50 {
		t.Fatalf("transform spec = %+v", transform)
	}
	if transform.ease(0) != 0 || transform.ease(1) != 1 {
		t.Fatal("cubic-bezier endpoints not pinned")
	}
	if specs["backgroundColor"].duration != 150 {
		t.Fatalf("backgroundColor spec = %+v", specs["backgroundColor"])
	}
	all := parseTransition("all 100ms linear")
	if len(all) != len(transitionProperties) {
		t.Fatalf("all expanded to %d properties, want %d", len(all), len(transitionProperties))
	}
	if specs := parseTransition("margin 100ms"); len(specs) != 0 {
		t.Fatalf("unsupported property parsed: %+v", specs)
	}
	if specs := parseTransition(""); specs != nil {
		t.Fatalf("empty transition parsed: %+v", specs)
	}
}

func TestTransitionEndEvents(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := transitionFixture()
	engine.Render([]*Node{node}, 0)
	node.Style.Opacity = number(0)
	engine.Render([]*Node{node}, 0)
	if ends := engine.TakeTransitionEnds(); len(ends) != 0 {
		t.Fatalf("ends before flight = %v, want none", ends)
	}
	scheduler.advance(0)
	scheduler.advance(100)
	if ends := engine.TakeTransitionEnds(); len(ends) != 0 {
		t.Fatalf("ends mid-flight = %v, want none", ends)
	}
	scheduler.advance(200)
	ends := engine.TakeTransitionEnds()
	if len(ends) != 1 || ends[0] != 1 {
		t.Fatalf("settled ends = %v, want [1]", ends)
	}
	if ends := engine.TakeTransitionEnds(); len(ends) != 0 {
		t.Fatalf("ends not drained: %v", ends)
	}
}

func TestTransitionEndOnImmediateJump(t *testing.T) {
	engine, _ := transitionEngine()
	node := transitionFixture()
	node.Style.Transition = "opacity 0ms linear"
	engine.Render([]*Node{node}, 0)
	node.Style.Opacity = number(0)
	engine.Render([]*Node{node}, 0)
	ends := engine.TakeTransitionEnds()
	if len(ends) != 1 || ends[0] != 1 {
		t.Fatalf("zero-duration ends = %v, want [1]", ends)
	}
}

func TestSmoothScrollTo(t *testing.T) {
	engine, scheduler := transitionEngine()
	root := scrollFixture()
	root.Style.ScrollBehavior = "smooth"
	engine.Render([]*Node{root}, 0)
	root.ScrollTop = 40
	if got := engine.Render([]*Node{root}, 0).Boxes[0].ScrollTop; got != 0 {
		t.Fatalf("smooth scroll jumped to %v, want held 0", got)
	}
	scheduler.advance(0)
	scheduler.advance(75)
	if got := engine.FindBox(1).ScrollTop; got != 35 {
		t.Fatalf("midpoint scroll = %v, want 35", got)
	}
	scheduler.advance(150)
	if got := engine.FindBox(1).ScrollTop; got != 40 {
		t.Fatalf("final scroll = %v, want 40", got)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("settled scroll kept an animation frame")
	}
}

func TestTransitionHeightInterpolates(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := &Node{ID: 1, Type: "view", Style: Style{Width: 100.0, Height: 100.0, BackgroundColor: "#ff0000", Transition: "height 200ms linear"}}
	engine.Render([]*Node{node}, 0)
	node.Style.Height = 0.0
	engine.Render([]*Node{node}, 0)
	scheduler.advance(0)
	scheduler.advance(100)
	if got := engine.Render(engine.roots, 0).Boxes[0].Height; got != 50 {
		t.Fatalf("midpoint height = %v, want 50", got)
	}
	scheduler.advance(200)
	if got := engine.Render(engine.roots, 0).Boxes[0].Height; got != 0 {
		t.Fatalf("final height = %v, want 0", got)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("settled height kept an animation frame")
	}
}

func TestTransitionHeightAutoAndPercentJump(t *testing.T) {
	engine, scheduler := transitionEngine()
	node := &Node{ID: 1, Type: "view", Style: Style{Width: 100.0, BackgroundColor: "#ff0000", Transition: "all 200ms linear"}}
	engine.Render([]*Node{node}, 0)
	node.Style.Height = 80.0
	if got := engine.Render([]*Node{node}, 0).Boxes[0].Height; got != 80 {
		t.Fatalf("auto to px height = %v, want immediate 80", got)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("auto to px scheduled a frame")
	}
	node.Style.Height = "50%"
	if got := engine.Render([]*Node{node}, 0).Boxes[0].Height; got != 300 {
		t.Fatalf("percent height = %v, want 300", got)
	}
	node.Style.Height = 120.0
	if got := engine.Render([]*Node{node}, 0).Boxes[0].Height; got != 120 {
		t.Fatalf("percent to px height = %v, want immediate 120", got)
	}
	node.Style.Height = 200.0
	engine.Render([]*Node{node}, 0)
	scheduler.advance(0)
	scheduler.advance(100)
	if got := engine.FindBox(1).Height; got != 160 {
		t.Fatalf("px to px midpoint = %v, want 160", got)
	}
}

func TestOverflowHiddenClipsWithoutScrollbar(t *testing.T) {
	engine, _ := transitionEngine()
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 100.0, Height: 50.0, OverflowY: "hidden"}, Children: []*Node{
		{ID: 2, Type: "view", Style: Style{Width: 100.0, Height: 100.0, FlexShrink: number(0), BackgroundColor: "#00ff00"}},
	}}
	frame := engine.Render([]*Node{root}, 0)
	if len(frame.Commands) != 1 {
		t.Fatalf("commands = %d, want the clipped child only", len(frame.Commands))
	}
	clip := frame.Commands[0].Clip
	if clip == nil || clip.Height != 50 {
		t.Fatalf("clip = %+v, want height 50", clip)
	}
	if got := frame.Boxes[0].Children[0].Height; got != 100 {
		t.Fatalf("clipped child height = %v, want natural 100", got)
	}
	if frame.Boxes[0].Scrollbar != nil || frame.Boxes[0].MaxScrollY != 0 {
		t.Fatal("hidden overflow produced scroll mechanics")
	}
}

func TestReduceMotionJumpsTransitions(t *testing.T) {
	engine, scheduler := transitionEngine()
	engine.SetReduceMotion(true)
	node := transitionFixture()
	engine.Render([]*Node{node}, 0)
	node.Style.Opacity = number(0)
	engine.Render([]*Node{node}, 0)
	if got := engine.Render(engine.roots, 0).Commands[0].Color; got != "#ff000000" {
		t.Fatalf("reduced motion color = %q, want immediate #ff000000", got)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("reduced motion scheduled an animation frame")
	}
	ends := engine.TakeTransitionEnds()
	if len(ends) != 1 || ends[0] != 1 {
		t.Fatalf("reduced motion ends = %v, want [1]", ends)
	}
}

func TestReduceMotionScrollImmediate(t *testing.T) {
	engine, scheduler := transitionEngine()
	engine.SetReduceMotion(true)
	root := scrollFixture()
	root.Style.ScrollBehavior = "smooth"
	engine.Render([]*Node{root}, 0)
	root.ScrollTop = 40
	if got := engine.Render([]*Node{root}, 0).Boxes[0].ScrollTop; got != 40 {
		t.Fatalf("reduced motion scroll = %v, want immediate 40", got)
	}
	if len(scheduler.callbacks) != 0 {
		t.Fatal("reduced motion scroll scheduled a frame")
	}
}

func TestMixColorEndpoints(t *testing.T) {
	red, _ := parseColor("#ff0000")
	blue, _ := parseColor("#0000ff")
	if got := formatColor(mixColor(red, blue, 0)); got != "#ff0000" {
		t.Fatalf("mix at 0 = %q, want #ff0000", got)
	}
	if got := formatColor(mixColor(red, blue, 1)); got != "#0000ff" {
		t.Fatalf("mix at 1 = %q, want #0000ff", got)
	}
}
