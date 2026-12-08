package host

import (
	"encoding/json"
	"testing"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

func patchNativeFixture(t *testing.T, app *application, patch nativeTreePatch) {
	t.Helper()
	source, err := json.Marshal(patch)
	if err != nil {
		t.Fatal(err)
	}
	if err := app.patchNativeTree(string(source)); err != nil {
		t.Fatal(err)
	}
}

func TestPatchNativeTreeUpsertsText(t *testing.T) {
	app := newNativeTestApplication(t)
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "view", Style: ui.Style{Width: 100.0, Height: 40.0},
		Children: []*ui.Node{{ID: 2, Type: "text", Text: "Before", Style: ui.Style{FontSize: 16}}},
	}})
	patchNativeFixture(t, app, nativeTreePatch{
		FocusedID: 0,
		Upserts: []nativeNodePatch{{
			ID: 2, Type: "text", Text: "After", Style: ui.Style{FontSize: 16},
		}},
		Children: map[string][]int{},
		Removes:  nil,
	})
	if app.nativeNodes[2].Text != "After" {
		t.Fatalf("text = %q, want After", app.nativeNodes[2].Text)
	}
	found := false
	for _, command := range app.renderer.frame.Commands {
		if command.Text == "After" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("display list missing updated text: %+v", app.renderer.frame.Commands)
	}
}

func TestPatchNativeTreeUpsertsAccessibility(t *testing.T) {
	app := newNativeTestApplication(t)
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "button", Text: "Save", Accessibility: &ui.Accessibility{Role: "button", Label: "Save", Focusable: true, TabStop: true},
	}})
	checked := false
	patchNativeFixture(t, app, nativeTreePatch{
		FocusedID: 0,
		Upserts: []nativeNodePatch{{
			ID: 1, Type: "button", Text: "Save", Accessibility: &ui.Accessibility{
				Role: "checkbox", Label: "Accept terms", Checked: &checked, Focusable: true, TabStop: true,
			},
		}},
	})
	got := app.nativeNodes[1].Accessibility
	if got == nil || got.Role != "checkbox" || got.Label != "Accept terms" || got.Checked == nil || *got.Checked || !got.Focusable || !got.TabStop {
		t.Fatalf("accessibility = %+v", got)
	}
}

func TestPatchNativeTreeRebindsChildrenAndRemoves(t *testing.T) {
	app := newNativeTestApplication(t)
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "view", Style: ui.Style{Width: 200.0, Height: 80.0, FlexDirection: "row"},
		Children: []*ui.Node{
			{ID: 2, Type: "text", Text: "A", Style: ui.Style{FontSize: 16}},
			{ID: 3, Type: "text", Text: "B", Style: ui.Style{FontSize: 16}},
		},
	}})
	patchNativeFixture(t, app, nativeTreePatch{
		FocusedID: 0,
		Upserts:   nil,
		Children:  map[string][]int{"1": {3, 2}},
		Removes:   nil,
	})
	ids := make([]int, len(app.nativeRoots[0].Children))
	for index, child := range app.nativeRoots[0].Children {
		ids[index] = child.ID
	}
	if len(ids) != 2 || ids[0] != 3 || ids[1] != 2 {
		t.Fatalf("children = %v, want [3 2]", ids)
	}

	patchNativeFixture(t, app, nativeTreePatch{
		FocusedID: 0,
		Upserts:   nil,
		Children:  map[string][]int{"1": {2}},
		Removes:   []int{3},
	})
	if len(app.nativeRoots[0].Children) != 1 || app.nativeRoots[0].Children[0].ID != 2 {
		t.Fatalf("children after remove = %+v", app.nativeRoots[0].Children)
	}
	if _, ok := app.nativeNodes[3]; ok {
		t.Fatal("removed node still indexed")
	}
}

func TestPatchNativeTreePreservesCanvasPayload(t *testing.T) {
	app := newNativeTestApplication(t)
	payload := `{"w":10,"h":10,"ops":[]}`
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "canvas", Canvas: "", Style: ui.Style{Width: 10.0, Height: 10.0},
	}})
	app.setCanvas(1, payload)
	if app.nativeNodes[1].Canvas != payload {
		t.Fatalf("canvas after setCanvas = %q", app.nativeNodes[1].Canvas)
	}
	patchNativeFixture(t, app, nativeTreePatch{
		FocusedID: 0,
		Upserts: []nativeNodePatch{{
			ID: 1, Type: "canvas", Canvas: "", Style: ui.Style{Width: 12.0, Height: 10.0},
		}},
		Children: map[string][]int{},
		Removes:  nil,
	})
	if app.nativeNodes[1].Canvas != payload {
		t.Fatalf("canvas after patch = %q, want preserved payload", app.nativeNodes[1].Canvas)
	}
	if got := app.nativeNodes[1].Style.Width; got != 12.0 {
		t.Fatalf("width = %v, want 12", got)
	}
}

func TestPatchNativeTreeRejectsUnknownChild(t *testing.T) {
	app := newNativeTestApplication(t)
	renderNativeFixture(t, app, []*ui.Node{{ID: 1, Type: "text", Text: "Only"}})
	err := app.patchNativeTree(`{"focusedId":0,"upserts":[],"children":{"0":[1,99]},"removes":[]}`)
	if err == nil {
		t.Fatal("expected unknown child error")
	}
}

func TestPatchNativeTreeBeforeRenderTree(t *testing.T) {
	app := newNativeTestApplication(t)
	err := app.patchNativeTree(`{"focusedId":0,"upserts":[],"children":{},"removes":[]}`)
	if err == nil {
		t.Fatal("expected patch before renderTree to fail")
	}
}

func TestPatchNativeTreePaintOnlyKeepsGeometry(t *testing.T) {
	app := newNativeTestApplication(t)
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "view", Style: ui.Style{Width: 200.0, Height: 100.0, BackgroundColor: "#ffffff"},
		Children: []*ui.Node{{
			ID: 2, Type: "view", Style: ui.Style{Width: 80.0, Height: 40.0, BackgroundColor: "#2563eb"},
		}},
	}})
	before := app.nativeUI.FindBox(2)
	if before == nil {
		t.Fatal("missing box before paint patch")
	}
	x, y, w, h := before.X, before.Y, before.Width, before.Height
	patchNativeFixture(t, app, nativeTreePatch{
		FocusedID: 0,
		Upserts: []nativeNodePatch{{
			ID: 2, Type: "view",
			Style: ui.Style{Width: 80.0, Height: 40.0, BackgroundColor: "#dc2626"},
		}},
		Children: map[string][]int{},
	})
	after := app.nativeUI.FindBox(2)
	if after == nil {
		t.Fatal("missing box after paint patch")
	}
	if after.X != x || after.Y != y || after.Width != w || after.Height != h {
		t.Fatalf("geometry changed on paint patch: got (%v,%v %v×%v) want (%v,%v %v×%v)",
			after.X, after.Y, after.Width, after.Height, x, y, w, h)
	}
	found := false
	for _, command := range app.renderer.frame.Commands {
		if command.Owner == 2 && command.Color == "#dc2626" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing painted color: %+v", app.renderer.frame.Commands)
	}
}

func TestPatchNativeTreeFocusOnlyIsPaint(t *testing.T) {
	app := newNativeTestApplication(t)
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "input", Value: "hi", Cursor: 2,
		Style: ui.Style{Width: 120.0, Height: 30.0, FontSize: 16},
	}})
	before := app.nativeUI.FindBox(1)
	if before == nil {
		t.Fatal("missing input box")
	}
	x, y, w, h := before.X, before.Y, before.Width, before.Height
	patchNativeFixture(t, app, nativeTreePatch{
		FocusedID: 1, FocusVisibleID: 1,
		Upserts:   nil,
		Children:  map[string][]int{},
	})
	after := app.nativeUI.FindBox(1)
	if after == nil {
		t.Fatal("missing input box after focus patch")
	}
	if after.X != x || after.Y != y || after.Width != w || after.Height != h {
		t.Fatalf("geometry changed on focus patch")
	}
	if app.nativeFocusedID != 1 {
		t.Fatalf("focusedId = %d", app.nativeFocusedID)
	}
	if app.nativeFocusVisibleID != 1 {
		t.Fatalf("focusVisibleId = %d", app.nativeFocusVisibleID)
	}
}

func TestPatchNativeTreeLayoutDirtyChangesWidth(t *testing.T) {
	app := newNativeTestApplication(t)
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "view", Style: ui.Style{Width: 80.0, Height: 40.0, BackgroundColor: "#111111"},
	}})
	patchNativeFixture(t, app, nativeTreePatch{
		FocusedID: 0,
		Upserts: []nativeNodePatch{{
			ID: 1, Type: "view",
			Style: ui.Style{Width: 160.0, Height: 40.0, BackgroundColor: "#111111"},
		}},
		Children: map[string][]int{},
	})
	box := app.nativeUI.FindBox(1)
	if box == nil || box.Width != 160 {
		t.Fatalf("box = %+v, want width 160", box)
	}
}

func TestPatchNativeTreePartialTextKeepsChrome(t *testing.T) {
	app := newNativeTestApplication(t)
	rows := make([]*ui.Node, 20)
	for i := 0; i < 20; i++ {
		rows[i] = &ui.Node{
			ID: 100 + i, Type: "view",
			Style: ui.Style{Width: 760.0, Height: 36.0, BackgroundColor: "#ffffff"},
			Children: []*ui.Node{{
				ID: 1000 + i, Type: "text", Text: "Item",
				Style: ui.Style{Color: "#111827", FontSize: 14},
			}},
		}
	}
	renderNativeFixture(t, app, []*ui.Node{{
		ID: 1, Type: "view",
		Style: ui.Style{Width: 800.0, Height: 600.0, FlexDirection: "column"},
		Children: []*ui.Node{
			{ID: 2, Type: "text", Text: "Header", Style: ui.Style{FontSize: 28, Color: "#111827"}},
			{
				ID: 3, Type: "scrollview",
				Style:    ui.Style{Width: 800.0, Height: 520.0, OverflowY: "scroll", FlexDirection: "column", Gap: 4},
				Children: rows,
			},
		},
	}})
	header := app.nativeUI.FindBox(2)
	scroll := app.nativeUI.FindBox(3)
	if header == nil || scroll == nil {
		t.Fatal("missing chrome boxes")
	}
	hx, hy := header.X, header.Y
	sx, sy, sw, sh := scroll.X, scroll.Y, scroll.Width, scroll.Height
	patchNativeFixture(t, app, nativeTreePatch{
		FocusedID: 0,
		Upserts: []nativeNodePatch{{
			ID: 1000, Type: "text", Text: "Item — edited",
			Style: ui.Style{Color: "#111827", FontSize: 14},
		}},
		Children: map[string][]int{},
	})
	headerAfter := app.nativeUI.FindBox(2)
	scrollAfter := app.nativeUI.FindBox(3)
	if headerAfter == nil || scrollAfter == nil {
		t.Fatal("missing chrome after partial text patch")
	}
	if headerAfter.X != hx || headerAfter.Y != hy {
		t.Fatalf("header moved")
	}
	if scrollAfter.X != sx || scrollAfter.Y != sy || scrollAfter.Width != sw || scrollAfter.Height != sh {
		t.Fatalf("scroll geometry changed")
	}
	found := false
	for _, command := range app.renderer.frame.Commands {
		if command.Owner == 1000 && command.Text == "Item — edited" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing edited text: %+v", app.renderer.frame.Commands)
	}
}
