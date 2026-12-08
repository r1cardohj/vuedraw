package ui

func (e *Engine) revealFocus(boxes []*Box, focusedID int) bool {
	if focusedID == 0 {
		return false
	}
	box := findBox(boxes, focusedID)
	if box == nil {
		return false
	}
	top, bottom := box.Y, box.Y+box.Height
	changed := false
	for parent := box.Parent; parent != nil; parent = parent.Parent {
		if parent.Node.Style.OverflowY != "scroll" || parent.MaxScrollY <= 0 {
			continue
		}
		state := e.states[parent.Node.ID]
		if state == nil || state.dragging {
			continue
		}
		visibleTop, visibleBottom := parent.Y, parent.Y+parent.Height
		delta := 0.0
		switch {
		case bottom-top > parent.Height:
			delta = top - visibleTop
		case top < visibleTop:
			delta = top - visibleTop
		case bottom > visibleBottom:
			delta = bottom - visibleBottom
		}
		if delta == 0 {
			continue
		}
		current := clampScroll(state.current+delta, parent.MaxScrollY)
		movement := current - state.current
		if movement == 0 {
			continue
		}
		state.current = current
		state.target = current
		state.from = current
		state.started = nil
		top -= movement
		bottom -= movement
		changed = true
	}
	return changed
}
