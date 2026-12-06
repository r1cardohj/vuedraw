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
