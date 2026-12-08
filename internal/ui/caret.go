package ui

import "strings"

func (e *Engine) SelectedText() string {
	if parts := e.textSelectionParts(); len(parts) > 0 {
		var selected strings.Builder
		for index, part := range parts {
			if index > 0 {
				selected.WriteByte('\n')
			}
			runes := []rune(part.box.Node.Text)
			selected.WriteString(string(runes[part.start:part.end]))
		}
		return selected.String()
	}
	input := findInput(e.roots, e.focusedID)
	if input == nil {
		return ""
	}
	start := min(input.SelectionStart, input.SelectionEnd)
	end := max(input.SelectionStart, input.SelectionEnd)
	if start == end {
		return ""
	}
	prefix := utf16Prefix(input.Value, start)
	return utf16Prefix(input.Value, end)[len(prefix):]
}

// HasTextSelection reports a scoped read-only text selection. Cut/Backspace
// must not run for these; only focused input selections are editable.
func (e *Engine) HasTextSelection() bool {
	return len(e.textSelectionParts()) > 0
}

const (
	caretFrameID     = -1
	caretBlinkPeriod = 530.0
)

func findInput(roots []*Node, id int) *Node {
	if id == 0 {
		return nil
	}
	for _, root := range roots {
		if found := findInputNode(root, id); found != nil {
			return found
		}
	}
	return nil
}

func findInputNode(node *Node, id int) *Node {
	if node.ID == id && isInputNode(node) {
		return node
	}
	for _, child := range node.Children {
		if found := findInputNode(child, id); found != nil {
			return found
		}
	}
	return nil
}

func (e *Engine) syncCaret(roots []*Node, focusedID int) {
	input := findInput(roots, focusedID)
	if input == nil {
		delete(e.active, caretFrameID)
		e.caretFocusedID = 0
		e.caretPhaseStart = nil
		e.caretVisible = true
		return
	}
	if e.caretFocusedID != focusedID || e.caretValue != input.Value || e.caretCursor != input.Cursor {
		e.caretVisible = true
		e.caretPhaseStart = nil
	}
	e.caretFocusedID = focusedID
	e.caretValue = input.Value
	e.caretCursor = input.Cursor
	if e.requestFrame != nil && !e.active[caretFrameID] {
		e.requestScrollFrame(caretFrameID)
	}
}

func (e *Engine) advanceCaret(timestamp float64) (bool, bool) {
	if findInput(e.roots, e.caretFocusedID) == nil {
		return false, false
	}
	if e.caretPhaseStart == nil {
		value := timestamp
		e.caretPhaseStart = &value
		return true, false
	}
	visible := int((timestamp-*e.caretPhaseStart)/caretBlinkPeriod)%2 == 0
	changed := visible != e.caretVisible
	e.caretVisible = visible
	return true, changed
}
