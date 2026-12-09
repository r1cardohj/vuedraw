package ui

import "strings"

// AccessibleNode is the platform-neutral description of one UI element.
type AccessibleNode struct {
	ID             int      `json:"id"`
	ParentID       int      `json:"parentId"`
	Role           string   `json:"role"`
	Label          string   `json:"label"`
	Description    string   `json:"description"`
	Value          string   `json:"value"`
	Placeholder    string   `json:"placeholder"`
	Bounds         ClipRect `json:"bounds"`
	Focusable      bool     `json:"focusable"`
	Focused        bool     `json:"focused"`
	Disabled       bool     `json:"disabled"`
	Offscreen      bool     `json:"offscreen"`
	Multiline      bool     `json:"multiline"`
	Checked        *bool    `json:"checked"`
	Expanded       *bool    `json:"expanded"`
	SelectionStart int      `json:"selectionStart"`
	SelectionEnd   int      `json:"selectionEnd"`
	Actions        []string `json:"actions"`
}

// AccessibilityTree describes the latest laid-out UI in reading order.
type AccessibilityTree struct {
	Nodes     []AccessibleNode `json:"nodes"`
	FocusedID int              `json:"focusedId"`
}

func implicitAccessibilityRole(node *Node) string {
	switch node.Type {
	case "text":
		return "text"
	case "button":
		return "button"
	case "input", "textarea":
		return "textField"
	case "image":
		return "image"
	case "scrollview":
		return "scroll"
	}
	return ""
}

func accessibilityRole(node *Node) string {
	if node.Accessibility != nil && node.Accessibility.Role != "" {
		return node.Accessibility.Role
	}
	return implicitAccessibilityRole(node)
}

func presentationalChildren(role string) bool {
	switch role {
	case "button", "checkbox", "switch", "textField", "image":
		return true
	}
	return false
}

func contentNamed(role string) bool {
	switch role {
	case "text", "button", "checkbox", "switch", "link":
		return true
	}
	return false
}

func accessibilityBool(value *bool) *bool {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func accessibilityActions(node AccessibleNode) []string {
	actions := make([]string, 0, 2)
	if node.Focusable && !node.Disabled {
		actions = append(actions, "focus")
	}
	if node.Disabled {
		return actions
	}
	switch node.Role {
	case "button", "checkbox", "switch", "link":
		actions = append(actions, "press")
	case "textField":
		actions = append(actions, "setValue", "selectText")
	}
	return actions
}

func intersectAccessibilityRect(a, b ClipRect) ClipRect {
	x := max(a.X, b.X)
	y := max(a.Y, b.Y)
	right := min(a.X+a.Width, b.X+b.Width)
	bottom := min(a.Y+a.Height, b.Y+b.Height)
	if right <= x || bottom <= y {
		return ClipRect{X: x, Y: y}
	}
	return ClipRect{X: x, Y: y, Width: right - x, Height: bottom - y}
}

func accessibilityBounds(box *Box, viewport Size) (ClipRect, bool) {
	bounds := ClipRect{X: box.X, Y: box.Y, Width: max(0, box.Width), Height: max(0, box.Height)}
	visible := intersectAccessibilityRect(bounds, ClipRect{Width: viewport.Width, Height: viewport.Height})
	for parent := box.Parent; parent != nil; parent = parent.Parent {
		if parent.Node.Style.OverflowY != "hidden" && parent.Node.Style.OverflowY != "scroll" {
			continue
		}
		visible = intersectAccessibilityRect(visible, ClipRect{X: parent.X, Y: parent.Y, Width: parent.Width, Height: parent.Height})
	}
	offscreen := bounds.Width > 0 && bounds.Height > 0 && (visible.Width == 0 || visible.Height == 0)
	return visible, offscreen
}

// AccessibilityTree returns a snapshot derived from the current layout.
func (e *Engine) AccessibilityTree() AccessibilityTree {
	tree := AccessibilityTree{FocusedID: e.focusedID}
	var walk func(*Box, int, bool)
	walk = func(box *Box, parentID int, parentDisabled bool) {
		metadata := box.Node.Accessibility
		if metadata != nil && metadata.Hidden {
			return
		}
		disabled := parentDisabled || metadata != nil && metadata.Disabled
		role := accessibilityRole(box.Node)
		if role == "" && metadata != nil && (metadata.Label != "" || metadata.Focusable) {
			role = "group"
		}
		label := ""
		description := ""
		value := ""
		focusable := false
		var checked, expanded *bool
		if metadata != nil {
			label = metadata.Label
			description = metadata.Description
			value = metadata.Value
			focusable = metadata.Focusable && !disabled
			checked = accessibilityBool(metadata.Checked)
			expanded = accessibilityBool(metadata.Expanded)
		}
		if label == "" && contentNamed(role) {
			label = strings.TrimSpace(box.Node.Text)
		}
		include := role != "" && role != "none" && role != "presentation"
		if role == "text" && label == "" {
			include = false
		}
		if include && role == "group" && label == "" && !focusable {
			include = false
		}
		accessibleParent := parentID
		if include {
			if role == "textField" && value == "" {
				value = box.Node.Value
			}
			bounds, offscreen := accessibilityBounds(box, e.viewport)
			node := AccessibleNode{
				ID: box.Node.ID, ParentID: parentID, Role: role, Label: label,
				Description: description, Value: value, Placeholder: box.Node.Placeholder,
				Bounds: bounds, Focusable: focusable, Focused: box.Node.ID == e.focusedID,
				Disabled: disabled, Offscreen: offscreen, Multiline: box.Node.Type == "textarea",
				Checked: checked, Expanded: expanded,
				SelectionStart: box.Node.SelectionStart, SelectionEnd: box.Node.SelectionEnd,
			}
			node.Actions = accessibilityActions(node)
			tree.Nodes = append(tree.Nodes, node)
			accessibleParent = box.Node.ID
		}
		if include && presentationalChildren(role) {
			return
		}
		for _, child := range box.Children {
			walk(child, accessibleParent, disabled)
		}
	}
	for _, root := range e.boxes {
		walk(root, 0, false)
	}
	if tree.FocusedID != 0 {
		found := false
		for _, node := range tree.Nodes {
			if node.ID == tree.FocusedID {
				found = true
				break
			}
		}
		if !found {
			tree.FocusedID = 0
		}
	}
	return tree
}
