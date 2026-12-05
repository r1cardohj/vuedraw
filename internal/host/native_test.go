package host

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

func newNativeTestApplication(t *testing.T) *application {
	t.Helper()
	app, err := newApplicationFromSource("app.js", `
globalThis.layoutEvents = [];
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {},
  layout(id, event) { globalThis.layoutEvents.push([id, JSON.parse(event)]); }
};
`)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func renderNativeFixture(t *testing.T, app *application, roots []*ui.Node) {
	t.Helper()
	source, err := json.Marshal(map[string]any{"roots": roots, "focusedId": 0})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.renderNativeTree(string(source)); err != nil {
		t.Fatal(err)
	}
}

func TestNativeTransitionEndReachesJavaScript(t *testing.T) {
	app, err := newApplicationFromSource("app.js", `
globalThis.transitionEnds = [];
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {},
  transitionEnd(id) { globalThis.transitionEnds.push(id); }
};
`)
	if err != nil {
		t.Fatal(err)
	}
	node := &ui.Node{ID: 7, Type: "view", Style: ui.Style{Width: 100.0, Height: 50.0, BackgroundColor: "#ff0000", Transition: "opacity 200ms linear"}}
	renderNativeFixture(t, app, []*ui.Node{node})
	timestamp := 0.0
	app.frameTimestamp = func() float64 { return timestamp }
	app.scheduleFrame = func(int) {}
	opacity := 0.0
	node.Style.Opacity = &opacity
	renderNativeFixture(t, app, []*ui.Node{node})
	for len(app.nativeAnimationFrames) > 0 {
		ids := make([]int, 0, len(app.nativeAnimationFrames))
		for id := range app.nativeAnimationFrames {
			ids = append(ids, id)
		}
		for _, id := range ids {
			if err := app.runAnimationFrame(id); err != nil {
				t.Fatal(err)
			}
		}
		timestamp += 100
	}
	ends := app.js.Get("transitionEnds").ToObject(app.js)
	if ends.Get("length").ToInteger() != 1 || ends.Get("0").ToInteger() != 7 {
		t.Fatalf("transitionEnds = %v, want [7]", ends)
	}
}

func TestNativeTreeSurvivesFullReload(t *testing.T) {
	app := newNativeTestApplication(t)
	renderNativeFixture(t, app, []*ui.Node{{ID: 1, Type: "text", Text: "Before"}})
	source, err := json.Marshal(map[string]any{
		"roots": []*ui.Node{{ID: 1, Type: "text", Text: "After"}}, "focusedId": 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	bundle := `//# vuedraw-hmr {"fullReload":true}
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}, layout() {}
};
globalThis.__vuedrawNative.renderTree(` + strconv.Quote(string(source)) + `);`
	if err := app.reloadFromSource(bundle); err != nil {
		t.Fatal(err)
	}
	commands := app.renderer.frame.Commands
	if len(commands) == 0 || commands[0].Text != "After" {
		t.Fatalf("native frame after reload = %+v", commands)
	}
}

func TestNativeTreeProducesDisplayList(t *testing.T) {
	app := newNativeTestApplication(t)
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "button", Text: "Run",
		Style: ui.Style{Width: 100.0, Height: 40.0, BackgroundColor: "#2563eb", Color: "#ffffff", FontSize: 16},
	}})
	commands := app.renderer.frame.Commands
	if len(commands) < 2 || commands[0].Kind != "rect" || commands[1].Text != "Run" {
		t.Fatalf("unexpected native commands: %+v", commands)
	}
}

func TestNativeVirtualListSkipsUnchangedRangeEvents(t *testing.T) {
	app := newNativeTestApplication(t)
	root := &ui.Node{
		ID: 1, Type: "scrollview", Layout: true, RangeItemHeight: 30, RangeOverscan: 2,
		Style: ui.Style{Width: 100.0, Height: 50.0, OverflowY: "scroll"},
	}
	for index := 0; index < 3; index++ {
		root.Children = append(root.Children, &ui.Node{ID: index + 2, Type: "text", Text: "Row", Style: ui.Style{Height: 30.0}})
	}
	renderNativeFixture(t, app, []*ui.Node{root})
	if got := app.js.Get("layoutEvents").ToObject(app.js).Get("length").ToInteger(); got != 1 {
		t.Fatalf("initial layout events = %d, want 1", got)
	}
	timestamp := 0.0
	app.frameTimestamp = func() float64 { return timestamp }
	app.scheduleFrame = func(int) {}
	app.nativeUI.Wheel(app.nativeUI.FindBox(1), 10)
	for len(app.nativeAnimationFrames) > 0 {
		ids := make([]int, 0, len(app.nativeAnimationFrames))
		for id := range app.nativeAnimationFrames {
			ids = append(ids, id)
		}
		for _, id := range ids {
			if err := app.runAnimationFrame(id); err != nil {
				t.Fatal(err)
			}
		}
		timestamp += 16
	}
	if got := app.js.Get("layoutEvents").ToObject(app.js).Get("length").ToInteger(); got != 1 {
		t.Fatalf("layout events within one range = %d, want 1", got)
	}
}

func TestNativeWheelRunsWithoutJavaScript(t *testing.T) {
	app := newNativeTestApplication(t)
	root := &ui.Node{ID: 1, Type: "scrollview", Layout: true, Style: ui.Style{Width: 100.0, Height: 50.0, OverflowY: "scroll"}}
	for index := 0; index < 3; index++ {
		root.Children = append(root.Children, &ui.Node{
			ID: index + 2, Type: "text", Text: "Row", Style: ui.Style{Width: 100.0, Height: 30.0},
		})
	}
	renderNativeFixture(t, app, []*ui.Node{root})
	timestamp := 0.0
	app.frameTimestamp = func() float64 { return timestamp }
	app.scheduleFrame = func(int) {}
	app.nativeUI.Wheel(app.nativeUI.HitTest(10, 10), 120)
	if len(app.nativeAnimationFrames) != 1 {
		t.Fatalf("native frames = %d, want 1", len(app.nativeAnimationFrames))
	}
	for id := range app.nativeAnimationFrames {
		if err := app.runAnimationFrame(id); err != nil {
			t.Fatal(err)
		}
	}
	timestamp = 150
	for id := range app.nativeAnimationFrames {
		if err := app.runAnimationFrame(id); err != nil {
			t.Fatal(err)
		}
	}
	if got := app.nativeUI.FindBox(1).ScrollTop; got != 40 {
		t.Fatalf("native scroll = %v, want 40", got)
	}
	if len(app.nativeAnimationFrames) != 0 {
		t.Fatal("settled native scroll kept a frame")
	}
}

func TestNativeFrameCarriesBorderAndRadiusFields(t *testing.T) {
	app := newNativeTestApplication(t)
	f64 := func(v float64) *float64 { return &v }
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "view",
		Style: ui.Style{
			Width: 100, Height: 40, BackgroundColor: "#ffffff",
			BorderWidth: 1, BorderColor: "#d0d7de", BorderTopWidth: f64(2),
			BorderRadius: 6, BorderTopLeftRadius: f64(5),
		},
		Children: []*ui.Node{{ID: 2, Type: "text", Text: "hi", Style: ui.Style{FontSize: 12, LineHeight: 1.2}}},
	}})
	var rect, text *renderCommand
	for i := range app.renderer.frame.Commands {
		c := &app.renderer.frame.Commands[i]
		if c.Kind == "rect" {
			rect = c
		}
		if c.Kind == "text" {
			text = c
		}
	}
	if rect == nil || text == nil {
		t.Fatal("missing rect or text command")
	}
	if rect.BorderWidth != 1 || rect.BorderColor != "#d0d7de" || rect.BorderWidths != [4]float64{2, 1, 1, 1} {
		t.Fatalf("border fields dropped: %+v", rect)
	}
	if rect.Radii != [4]float64{5, 6, 6, 6} {
		t.Fatalf("radii dropped: %+v", rect.Radii)
	}
	if text.LineHeight != 1.2 {
		t.Fatalf("lineHeight dropped: %v", text.LineHeight)
	}
}
