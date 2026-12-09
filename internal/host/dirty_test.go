package host

import (
	"testing"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

func TestClassifyUpsertPaintVersusLayout(t *testing.T) {
	existing := &ui.Node{
		ID: 1, Type: "view", Text: "Hi",
		Style: ui.Style{Width: 100.0, Height: 40.0, BackgroundColor: "#ffffff", Color: "#111111"},
	}
	paint := nativeNodePatch{
		ID: 1, Type: "view", Text: "Hi",
		Style: ui.Style{Width: 100.0, Height: 40.0, BackgroundColor: "#ff0000", Color: "#111111"},
	}
	layoutDirty, paintDirty := classifyUpsert(existing, paint)
	if layoutDirty || !paintDirty {
		t.Fatalf("color/background change: layout=%v paint=%v", layoutDirty, paintDirty)
	}

	layout := nativeNodePatch{
		ID: 1, Type: "view", Text: "Hi",
		Style: ui.Style{Width: 120.0, Height: 40.0, BackgroundColor: "#ffffff", Color: "#111111"},
	}
	layoutDirty, _ = classifyUpsert(existing, layout)
	if !layoutDirty {
		t.Fatal("width change should be layout dirty")
	}

	textExisting := &ui.Node{ID: 1, Type: "text", Text: "Hi", Style: existing.Style}
	text := nativeNodePatch{ID: 1, Type: "text", Text: "Yo", Style: existing.Style}
	layoutDirty, _ = classifyUpsert(textExisting, text)
	if !layoutDirty {
		t.Fatal("text change should be layout dirty")
	}

	aggregate := nativeNodePatch{ID: 1, Type: "view", Text: "Yo", Style: existing.Style}
	layoutDirty, paintDirty = classifyUpsert(existing, aggregate)
	if layoutDirty || paintDirty {
		t.Fatalf("view aggregate text should not dirty rendering: layout=%v paint=%v", layoutDirty, paintDirty)
	}
}

func TestClassifyUpsertComparableSelectableFlags(t *testing.T) {
	existingFlag, patchFlag := true, true
	existing := &ui.Node{ID: 1, Type: "view", Selectable: &existingFlag}
	patch := nativeNodePatch{ID: 1, Type: "view", Selectable: &patchFlag}
	layoutDirty, paintDirty := classifyUpsert(existing, patch)
	if layoutDirty || paintDirty {
		t.Fatalf("equal selectable flags: layout=%v paint=%v", layoutDirty, paintDirty)
	}
	patchFlag = false
	_, paintDirty = classifyUpsert(existing, patch)
	if !paintDirty {
		t.Fatal("selectable change should be paint dirty")
	}
}

func TestClassifyUpsertNewNodeIsLayoutDirty(t *testing.T) {
	layoutDirty, paintDirty := classifyUpsert(nil, nativeNodePatch{ID: 9, Type: "view"})
	if !layoutDirty || !paintDirty {
		t.Fatalf("new node: layout=%v paint=%v", layoutDirty, paintDirty)
	}
}
