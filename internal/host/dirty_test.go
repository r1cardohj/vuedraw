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

	text := nativeNodePatch{
		ID: 1, Type: "view", Text: "Yo",
		Style: existing.Style,
	}
	layoutDirty, _ = classifyUpsert(existing, text)
	if !layoutDirty {
		t.Fatal("text change should be layout dirty")
	}
}

func TestClassifyUpsertNewNodeIsLayoutDirty(t *testing.T) {
	layoutDirty, paintDirty := classifyUpsert(nil, nativeNodePatch{ID: 9, Type: "view"})
	if !layoutDirty || !paintDirty {
		t.Fatalf("new node: layout=%v paint=%v", layoutDirty, paintDirty)
	}
}
