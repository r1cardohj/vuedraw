package ui

import "testing"

func partialListTree(items int) (*Node, *Node, *Node) {
	rows := make([]*Node, items)
	for i := 0; i < items; i++ {
		rows[i] = &Node{
			ID: 100 + i, Type: "view",
			Style: Style{Width: 760.0, Height: 36.0, BackgroundColor: "#ffffff", FlexDirection: "row", Gap: 8},
			Children: []*Node{{
				ID: 1000 + i, Type: "text",
				Text:  "Item",
				Style: Style{Color: "#111827", FontSize: 14},
			}},
		}
	}
	header := &Node{ID: 2, Type: "text", Text: "Header", Style: Style{Color: "#111827", FontSize: 28, FontWeight: 600}}
	scroll := &Node{
		ID: 3, Type: "scrollview",
		Style:    Style{Width: 800.0, Height: 520.0, OverflowY: "scroll", FlexDirection: "column", Gap: 4},
		Children: rows,
	}
	root := &Node{
		ID: 1, Type: "view",
		Style:    Style{Width: 800.0, Height: 600.0, FlexDirection: "column", BackgroundColor: "#f3f4f6"},
		Children: []*Node{header, scroll},
	}
	return root, header, scroll
}

func TestRenderPartialTextChangeKeepsChrome(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 800, Height: 600})
	root, _, scroll := partialListTree(20)
	first := engine.Render([]*Node{root}, 0)
	headerBox := first.Boxes[0].Children[0]
	scrollBox := first.Boxes[0].Children[1]
	headerX, headerY := headerBox.X, headerBox.Y
	scrollX, scrollY, scrollW, scrollH := scrollBox.X, scrollBox.Y, scrollBox.Width, scrollBox.Height
	headerPtr := headerBox

	label := scroll.Children[0].Children[0]
	label.Text = "Item — edited"
	frame := engine.RenderPartial([]*Node{root}, 0, []int{label.ID})

	chrome := frame.Boxes[0].Children[0]
	if chrome != headerPtr {
		t.Fatal("header box was replaced; expected retained chrome box")
	}
	if chrome.X != headerX || chrome.Y != headerY {
		t.Fatalf("header moved: (%v,%v)", chrome.X, chrome.Y)
	}
	scrolled := frame.Boxes[0].Children[1]
	if scrolled.X != scrollX || scrolled.Y != scrollY || scrolled.Width != scrollW || scrolled.Height != scrollH {
		t.Fatalf("scroll geometry changed: %+v", scrolled)
	}
	found := false
	for _, command := range frame.Commands {
		if command.Owner == label.ID && command.Text == "Item — edited" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing updated text command: %+v", frame.Commands)
	}
}

func TestRenderPartialInsertedChildKeepsChrome(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 800, Height: 600})
	root, _, scroll := partialListTree(3)
	first := engine.Render([]*Node{root}, 0)
	header := first.Boxes[0].Children[0]

	inserted := &Node{
		ID: 500, Type: "view",
		Style: Style{Width: 760.0, Height: 36.0, FlexDirection: "row", Gap: 8},
		Children: []*Node{{
			ID: 1500, Type: "text", Text: "Inserted item",
			Style: Style{Color: "#111827", FontSize: 14},
		}},
	}
	scroll.Children = append(scroll.Children, nil)
	copy(scroll.Children[2:], scroll.Children[1:])
	scroll.Children[1] = inserted

	frame := engine.RenderPartial([]*Node{root}, 0, []int{inserted.ID, 1500, scroll.ID})
	if frame.Boxes[0].Children[0] != header {
		t.Fatal("inserting a child fell back to a full render; header box was replaced")
	}
	if box := engine.FindBox(1500); box == nil {
		t.Fatal("inserted text was not laid out")
	}
}

func TestRenderPartialFallsBackWhenScrollWidthChanges(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 800, Height: 600})
	root, _, scroll := partialListTree(10)
	engine.Render([]*Node{root}, 0)
	scroll.Style.Width = 700.0
	frame := engine.RenderPartial([]*Node{root}, 0, []int{scroll.ID})
	got := frame.Boxes[0].Children[1]
	if got.Width != 700 {
		t.Fatalf("scroll width = %v, want 700 after full fallback", got.Width)
	}
}

func TestRenderPartialPreservesUncontrolledScroll(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 400, Height: 300})
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	// Styles app page: width 100%, flex-grow fills shell, overflow scroll.
	grow := 1.0
	items := make([]*Node, 30)
	for i := range items {
		items[i] = &Node{ID: 10 + i, Type: "view", Style: Style{Width: 380.0, Height: 40.0, BackgroundColor: "#ddd"}}
	}
	page := &Node{
		ID: 1, Type: "view",
		Style:    Style{Width: "100%", FlexGrow: &grow, OverflowY: "scroll", FlexDirection: "column", Gap: 4},
		Children: items,
	}
	shell := &Node{
		ID: 2, Type: "view",
		Style:    Style{Width: 400.0, Height: 300.0, FlexDirection: "column"},
		Children: []*Node{page},
	}
	engine.Render([]*Node{shell}, 0)
	pageBox := engine.FindBox(1)
	if pageBox == nil || pageBox.MaxScrollY <= 0 {
		t.Fatalf("page box = %+v", pageBox)
	}
	engine.WheelImmediate(pageBox, 120)
	scrolled := engine.FindBox(1).ScrollTop
	if scrolled <= 0 {
		t.Fatalf("expected scrolled offset, got %v", scrolled)
	}
	// Dirty a deep child (paint/layout under the scroll page).
	items[5].Style.BackgroundColor = "#f00"
	frame := engine.RenderPartial([]*Node{shell}, 0, []int{items[5].ID})
	got := frame.Boxes[0].Children[0].ScrollTop
	if got != scrolled {
		t.Fatalf("scroll jumped: before %v after %v (max %v)", scrolled, got, frame.Boxes[0].Children[0].MaxScrollY)
	}
}

func TestRenderPartialPercentWidthUnderScrollPreservesOffset(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 400, Height: 300})
	engine.SetOnChange(func() { engine.Render(engine.roots, engine.focusedID) })
	grow := 1.0
	fill := &Node{ID: 201, Type: "view", Style: Style{Width: "40%", Height: 6.0, BackgroundColor: "#2563eb"}}
	track := &Node{ID: 200, Type: "view", Style: Style{Width: "100%", Height: 6.0}, Children: []*Node{fill}}
	slider := &Node{ID: 100, Type: "view", Style: Style{Width: "100%", Height: 28.0}, Children: []*Node{track}}
	spacer := &Node{ID: 99, Type: "view", Style: Style{Width: 380.0, Height: 800.0}}
	page := &Node{
		ID: 1, Type: "view",
		Style:    Style{Width: "100%", FlexGrow: &grow, OverflowY: "scroll", FlexDirection: "column", Gap: 4},
		Children: []*Node{spacer, slider},
	}
	shell := &Node{
		ID: 2, Type: "view",
		Style:    Style{Width: 400.0, Height: 300.0, FlexDirection: "column"},
		Children: []*Node{page},
	}
	engine.Render([]*Node{shell}, 0)
	engine.WheelImmediate(engine.FindBox(1), 400)
	scrolled := engine.FindBox(1).ScrollTop
	if scrolled <= 0 {
		t.Fatalf("expected scrolled offset, got %v", scrolled)
	}
	fill.Style.Width = "80%"
	frame := engine.RenderPartial([]*Node{shell}, 0, []int{fill.ID})
	pageAfter := frame.Boxes[0].Children[0]
	if pageAfter.ScrollTop != scrolled {
		t.Fatalf("percent width partial jumped scroll: before %v after %v max=%v", scrolled, pageAfter.ScrollTop, pageAfter.MaxScrollY)
	}
}
