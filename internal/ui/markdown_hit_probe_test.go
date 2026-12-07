package ui

import (
	"fmt"
	"testing"
)

func TestMarkdownToolbarButtonHitCoverage(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 800, Height: 600})
	open := &Node{ID: 10, Type: "button", Text: "Open", Style: Style{
		PaddingTop: number(8), PaddingRight: number(14), PaddingBottom: number(8), PaddingLeft: number(14),
		BackgroundColor: "#2563eb", BorderRadius: 8, Color: "#ffffff", FontSize: 14, FlexShrink: number(0),
	}}
	save := &Node{ID: 11, Type: "button", Text: "Save", Style: Style{
		PaddingTop: number(8), PaddingRight: number(14), PaddingBottom: number(8), PaddingLeft: number(14),
		BackgroundColor: "#2563eb", BorderRadius: 8, Color: "#ffffff", FontSize: 14, FlexShrink: number(0),
	}}
	nw := &Node{ID: 12, Type: "button", Text: "New Window", Style: Style{
		PaddingTop: number(8), PaddingRight: number(14), PaddingBottom: number(8), PaddingLeft: number(14),
		BackgroundColor: "#4b5563", BorderRadius: 8, Color: "#ffffff", FontSize: 14, FlexShrink: number(0),
	}}
	path := &Node{ID: 13, Type: "text", Text: "Opening window…", Style: Style{
		Color: "#4b5563", FontSize: 13, FlexGrow: number(1), PointerEvents: "none",
	}}
	toolbar := &Node{ID: 2, Type: "view", Style: Style{
		FlexDirection: "row", AlignItems: "center", Gap: 8, FlexShrink: number(0), Width: "100%", ZIndex: 1,
	}, Children: []*Node{open, save, nw, path}}

	editor := &Node{ID: 30, Type: "textarea", Text: "", Value: "hello", Style: Style{Width: "100%"}}
	left := &Node{ID: 20, Type: "scrollview", Style: Style{
		Width: "50%", BackgroundColor: "#ffffff", BorderRadius: 8,
		Padding: number(12), OverflowY: "scroll", FlexDirection: "column",
	}, Children: []*Node{editor}}
	right := &Node{ID: 21, Type: "scrollview", Style: Style{
		Width: "50%", BackgroundColor: "#ffffff", BorderRadius: 8,
		Padding: number(12), OverflowY: "scroll", FlexDirection: "column", Gap: 12,
	}}
	panes := &Node{ID: 3, Type: "view", Style: Style{
		FlexDirection: "row", AlignItems: "stretch", Gap: 12, FlexGrow: number(1), Width: "100%",
	}, Children: []*Node{left, right}}

	root := &Node{ID: 1, Type: "view", Style: Style{
		Height: "100%", Padding: number(16), Gap: 12, BackgroundColor: "#f9fafb", FlexDirection: "column",
	}, Children: []*Node{toolbar, panes}}

	frame := engine.Render([]*Node{root}, 0)
	toolbarBox := engine.FindBox(2)
	panesBox := engine.FindBox(3)
	openBox := engine.FindBox(10)
	newWindowBox := engine.FindBox(12)
	if toolbarBox == nil || panesBox == nil || openBox == nil || newWindowBox == nil {
		t.Fatalf("missing boxes toolbar=%v panes=%v open=%v newWindow=%v (roots=%d)", toolbarBox != nil, panesBox != nil, openBox != nil, newWindowBox != nil, len(frame.Boxes))
	}
	if panesBox.Y < toolbarBox.Y+toolbarBox.Height {
		t.Fatalf("panes overlap toolbar: toolbar y=%.1f h=%.1f panes y=%.1f", toolbarBox.Y, toolbarBox.Height, panesBox.Y)
	}
	if toolbarBox.Width < 700 {
		t.Fatalf("toolbar width = %.1f, want full row (~768)", toolbarBox.Width)
	}

	for _, target := range []struct {
		name string
		box  *Box
		id   int
	}{
		{name: "open", box: openBox, id: 10},
		{name: "new window", box: newWindowBox, id: 12},
	} {
		pts := []struct {
			name string
			x, y float64
		}{
			{"center", target.box.X + target.box.Width/2, target.box.Y + target.box.Height/2},
			{"top-left", target.box.X + 2, target.box.Y + 2},
			{"top-right", target.box.X + target.box.Width - 2, target.box.Y + 2},
			{"bottom-left", target.box.X + 2, target.box.Y + target.box.Height - 2},
			{"bottom-right", target.box.X + target.box.Width - 2, target.box.Y + target.box.Height - 2},
			{"right-mid", target.box.X + target.box.Width - 2, target.box.Y + target.box.Height/2},
			{"bottom-mid", target.box.X + target.box.Width/2, target.box.Y + target.box.Height - 2},
		}
		for _, p := range pts {
			hit := engine.HitTest(p.x, p.y)
			got := -1
			info := "nil"
			if hit != nil {
				got = hit.Node.ID
				info = fmt.Sprintf("%s#%d", hit.Node.Type, hit.Node.ID)
				if b := buttonBox(hit); b != nil {
					got = b.Node.ID
					info = fmt.Sprintf("button#%d via %s", got, info)
				}
			}
			if got != target.id {
				t.Errorf("%s %s: hit %s, want button#%d", target.name, p.name, info, target.id)
			}
		}
	}
}
