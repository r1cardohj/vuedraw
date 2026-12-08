package ui

import (
	"reflect"
	"testing"
)

func accessibleNodeByID(tree AccessibilityTree, id int) *AccessibleNode {
	for index := range tree.Nodes {
		if tree.Nodes[index].ID == id {
			return &tree.Nodes[index]
		}
	}
	return nil
}

func TestAccessibilityTreeDerivesNamesHierarchyAndActions(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 400, Height: 300})
	checked := false
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 400.0, Height: 300.0}, Children: []*Node{
		{ID: 2, Type: "text", Text: "Profile", Style: Style{FontSize: 16}},
		{ID: 3, Type: "view", Accessibility: &Accessibility{Role: "group", Label: "Details"}, Children: []*Node{
			{ID: 4, Type: "button", Text: "Save", Style: Style{Width: 100.0, Height: 40.0}, Accessibility: &Accessibility{Focusable: true, TabStop: true}, Children: []*Node{
				{ID: 5, Type: "text", Text: "Save"},
			}},
			{ID: 6, Type: "input", Value: "Ada", Placeholder: "Name", SelectionStart: 1, SelectionEnd: 3, Style: Style{Width: 200.0, Height: 40.0}, Accessibility: &Accessibility{Label: "Display name", Focusable: true, TabStop: true}},
			{ID: 7, Type: "view", Accessibility: &Accessibility{Role: "checkbox", Label: "Accept terms", Checked: &checked, Focusable: true, TabStop: true}},
		}},
	}}
	engine.Render([]*Node{root}, 6)
	tree := engine.AccessibilityTree()

	if got, want := len(tree.Nodes), 5; got != want {
		t.Fatalf("nodes = %+v, want %d", tree.Nodes, want)
	}
	if tree.FocusedID != 6 {
		t.Fatalf("focused id = %d, want 6", tree.FocusedID)
	}
	if text := accessibleNodeByID(tree, 2); text == nil || text.Role != "text" || text.Label != "Profile" {
		t.Fatalf("text = %+v", text)
	}
	group := accessibleNodeByID(tree, 3)
	if group == nil || group.Role != "group" || group.Label != "Details" {
		t.Fatalf("group = %+v", group)
	}
	button := accessibleNodeByID(tree, 4)
	if button == nil || button.ParentID != 3 || button.Label != "Save" || !button.Focusable || !reflect.DeepEqual(button.Actions, []string{"focus", "press"}) {
		t.Fatalf("button = %+v", button)
	}
	if child := accessibleNodeByID(tree, 5); child != nil {
		t.Fatalf("button text has a separate accessible node: %+v", child)
	}
	input := accessibleNodeByID(tree, 6)
	if input == nil || input.ParentID != 3 || input.Role != "textField" || input.Label != "Display name" || input.Value != "Ada" || input.Placeholder != "Name" || !input.Focused {
		t.Fatalf("input = %+v", input)
	}
	if input.SelectionStart != 1 || input.SelectionEnd != 3 || !reflect.DeepEqual(input.Actions, []string{"focus", "setValue", "selectText"}) {
		t.Fatalf("input selection/actions = %+v", input)
	}
	if input.Bounds.Width != 200 || input.Bounds.Height != 40 {
		t.Fatalf("input bounds = %+v", input.Bounds)
	}
	checkbox := accessibleNodeByID(tree, 7)
	if checkbox == nil || checkbox.Checked == nil || *checkbox.Checked {
		t.Fatalf("checkbox = %+v", checkbox)
	}
	checked = true
	if *checkbox.Checked {
		t.Fatal("snapshot checked state changed with the source metadata")
	}
}

func TestAccessibilityTreeSkipsHiddenAndInheritsDisabled(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 300, Height: 200})
	root := &Node{ID: 1, Type: "view", Style: Style{Width: 300.0, Height: 200.0}, Children: []*Node{
		{ID: 2, Type: "view", Accessibility: &Accessibility{Hidden: true}, Children: []*Node{
			{ID: 3, Type: "text", Text: "Hidden"},
		}},
		{ID: 4, Type: "view", Accessibility: &Accessibility{Disabled: true}, Children: []*Node{
			{ID: 5, Type: "button", Text: "Unavailable", Accessibility: &Accessibility{Focusable: true, TabStop: true}},
		}},
	}}
	engine.Render([]*Node{root}, 3)
	tree := engine.AccessibilityTree()
	if tree.FocusedID != 0 {
		t.Fatalf("hidden focused id = %d, want 0", tree.FocusedID)
	}
	if hidden := accessibleNodeByID(tree, 3); hidden != nil {
		t.Fatalf("hidden text = %+v", hidden)
	}
	button := accessibleNodeByID(tree, 5)
	if button == nil || !button.Disabled || button.Focusable || len(button.Actions) != 0 {
		t.Fatalf("disabled button = %+v", button)
	}
}

func TestAccessibilityTreeClipsBoundsAndMarksOffscreen(t *testing.T) {
	engine := NewEngine(testMeasurer{})
	engine.SetViewport(Size{Width: 100, Height: 50})
	root := &Node{ID: 1, Type: "scrollview", Style: Style{Width: 100.0, Height: 50.0, OverflowY: "scroll"}, Children: []*Node{
		{ID: 2, Type: "text", Text: "Visible", Style: Style{Width: 80.0, Height: 20.0, FontSize: 16}},
		{ID: 3, Type: "text", Text: "Outside", Style: Style{Position: "absolute", Top: 100.0, Left: 0, Width: 80.0, Height: 20.0, FontSize: 16}},
	}}
	engine.Render([]*Node{root}, 0)
	tree := engine.AccessibilityTree()
	visible := accessibleNodeByID(tree, 2)
	if visible == nil || visible.Offscreen || visible.Bounds.Height != 20 {
		t.Fatalf("visible text = %+v", visible)
	}
	outside := accessibleNodeByID(tree, 3)
	if outside == nil || !outside.Offscreen || outside.Bounds.Width != 0 || outside.Bounds.Height != 0 {
		t.Fatalf("offscreen text = %+v", outside)
	}
}
