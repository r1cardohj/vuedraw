package ui

import "math"

type scrollState struct {
	requested      float64
	hasRequested   bool
	current        float64
	target         float64
	from           float64
	maximum        float64
	started        *float64
	dragging       bool
	dragStartY     float64
	dragFrom       float64
	dragMaximum    float64
	dragTravel     float64
	pendingDragY   float64
	visualFrom     float64
	visualStart    *float64
	visualProgress float64
}

func clampScroll(value, maximum float64) float64 {
	return math.Min(math.Max(0, value), maximum)
}

func (e *Engine) currentTime() float64 {
	if e.now == nil {
		return 0
	}
	return e.now()
}

func (e *Engine) scrollState(id int) *scrollState {
	state := e.states[id]
	if state == nil {
		state = &scrollState{}
		e.states[id] = state
	}
	return state
}

func (e *Engine) layoutScroll(id int, requested, maximum float64, smooth bool) float64 {
	state := e.scrollState(id)
	state.maximum = maximum
	if !state.hasRequested || state.requested != requested {
		state.requested = requested
		state.hasRequested = true
		if requested != state.current {
			if smooth && !state.dragging {
				state.from = state.current
				state.target = clampScroll(requested, maximum)
				state.started = nil
				e.requestScrollFrame(id)
			} else {
				state.current = clampScroll(requested, maximum)
				state.target = state.current
				state.from = state.current
				state.started = nil
			}
		}
	}
	state.current = clampScroll(state.current, maximum)
	state.target = clampScroll(state.target, maximum)
	return state.current
}

func (e *Engine) requestScrollFrame(id int) {
	e.active[id] = true
	if e.framePending {
		return
	}
	if e.requestFrame == nil {
		e.advanceScrollAndSchedule(0, false)
		return
	}
	e.framePending = true
	frameID, err := e.requestFrame(e.advanceScroll)
	if err != nil {
		e.framePending = false
		e.advanceScrollAndSchedule(0, false)
		return
	}
	e.frameID = frameID
}

func (e *Engine) advanceScrollState(state *scrollState, timestamp float64) (bool, bool) {
	changed := false
	active := false
	if state.dragging {
		next := clampScroll(state.dragFrom+(state.pendingDragY-state.dragStartY)*state.dragMaximum/state.dragTravel, state.dragMaximum)
		if next != state.current {
			state.current = next
			state.target = next
			changed = true
		}
	}
	visualTarget := 0.0
	if state.dragging {
		visualTarget = 1
	}
	if state.visualStart != nil || state.visualProgress != visualTarget {
		if state.visualStart == nil {
			value := timestamp
			state.visualStart = &value
			state.visualFrom = state.visualProgress
		}
		progress := clampScroll((timestamp-*state.visualStart)/100, 1)
		target := visualTarget
		eased := 1 - math.Pow(1-progress, 3)
		next := state.visualFrom + (target-state.visualFrom)*eased
		if next != state.visualProgress {
			state.visualProgress = next
			changed = true
		}
		if progress < 1 {
			active = true
		} else {
			state.visualStart = nil
		}
	}
	if !state.dragging && (state.started != nil || state.current != state.target) {
		active = true
		if state.started == nil {
			value := timestamp
			state.started = &value
		}
		progress := clampScroll((timestamp-*state.started)/150, 1)
		eased := 1 - math.Pow(1-progress, 3)
		next := state.from + (state.target-state.from)*eased
		if next != state.current {
			state.current = next
			changed = true
		}
		if progress < 1 && state.current != state.target {
			active = true
		} else {
			state.current = state.target
			state.started = nil
			active = false
		}
	}
	return active, changed
}

func (e *Engine) advanceScroll(timestamp float64) {
	e.advanceScrollAndSchedule(timestamp, true)
}

func (e *Engine) advanceScrollAndSchedule(timestamp float64, schedule bool) {
	e.framePending = false
	e.frameID = 0
	changed := false
	for id := range e.active {
		if id == caretFrameID {
			active, stateChanged := e.advanceCaret(timestamp)
			changed = changed || stateChanged
			if !active {
				delete(e.active, id)
			}
			continue
		}
		active := false
		if state := e.states[id]; state != nil {
			stateActive, stateChanged := e.advanceScrollState(state, timestamp)
			active = active || stateActive
			changed = changed || stateChanged
		}
		if state := e.buttonStates[id]; state != nil {
			stateActive, stateChanged := e.advanceButton(state, timestamp)
			active = active || stateActive
			changed = changed || stateChanged
		}
		if state := e.transitions[id]; state != nil {
			wasInFlight := state.inFlight()
			stateActive, stateChanged := state.advance(timestamp)
			if wasInFlight && !state.inFlight() {
				e.recordTransitionEnd(id)
			}
			active = active || stateActive
			changed = changed || stateChanged
		}
		if _, running := e.indeterminate[id]; running {
			active = true
			changed = true
		}
		if state := e.dragStates[id]; state != nil {
			stateActive, stateChanged := e.advanceDrag(state, id, timestamp)
			active = active || stateActive
			changed = changed || stateChanged
		}
		if !active {
			delete(e.active, id)
		}
	}
	if changed {
		e.notifyChange()
	}
	if schedule {
		for id := range e.active {
			e.requestScrollFrame(id)
			break
		}
	}
}

func (e *Engine) notifyChange() {
	if e.onChange != nil {
		e.onChange()
	}
}

// RenderScroll reuses the retained layout when only scroll positions changed.
// Commands are rebuilt so content entering the viewport is painted.
func (e *Engine) RenderScroll() Frame {
	if len(e.lastBoxes) == 0 || e.viewport != e.laidOutViewport || e.transitionsInFlight() {
		return e.Render(e.roots, e.focusedID)
	}
	boxes := e.lastBoxes
	changed := false
	var repose func(*Box)
	repose = func(box *Box) {
		state := e.states[box.Node.ID]
		if state != nil && box.Node.Style.OverflowY == "scroll" && box.ScrollTop != state.current {
			delta := box.ScrollTop - state.current
			for _, child := range box.Children {
				shiftBox(child, 0, delta)
			}
			box.ScrollTop = state.current
			box.Scrollbar = e.resolveScrollbar(box)
			changed = true
		}
		for _, child := range box.Children {
			repose(child)
		}
	}
	for _, box := range boxes {
		repose(box)
	}
	if !changed {
		return e.Render(e.roots, e.focusedID)
	}
	e.syncCaret(e.roots, e.focusedID)
	e.reattach(boxes)
	commands := []Command{}
	for _, box := range boxes {
		commands = append(commands, e.commands(box, e.focusedID, nil, false, "", 1)...)
	}
	var caret *Caret
	if e.focusedID != 0 {
		if box := findBox(boxes, e.focusedID); box != nil && isInputNode(box.Node) {
			value := e.inputCaret(box)
			caret = &value
		}
	}
	e.boxes = boxes
	e.lastBoxes = boxes
	e.lastCommands = commands
	e.lastCaret = caret
	return Frame{Viewport: e.viewport, Boxes: boxes, Commands: commands, Caret: caret}
}

func (e *Engine) Wheel(box *Box, deltaY float64) {
	if deltaY == 0 {
		return
	}
	for box != nil {
		for box != nil && box.Node.Style.OverflowY != "scroll" {
			box = box.Parent
		}
		if box == nil || box.MaxScrollY <= 0 {
			return
		}
		state := e.scrollState(box.Node.ID)
		if state.dragging {
			return
		}
		state.maximum = box.MaxScrollY
		reversing := (state.started != nil || e.active[box.Node.ID]) && (deltaY > 0) != (state.target > state.current)
		base := state.target
		if reversing {
			base = state.current
		}
		state.from = state.current
		state.target = clampScroll(base+deltaY, state.maximum)
		state.started = nil
		if state.target != state.current {
			started := e.currentTime()
			state.started = &started
			e.requestScrollFrame(box.Node.ID)
			return
		}
		box = box.Parent
	}
}

// WheelImmediate applies a continuous scroll delta without starting an ease-out animation.
func (e *Engine) WheelImmediate(box *Box, deltaY float64) {
	if deltaY == 0 {
		return
	}
	for box != nil {
		for box != nil && box.Node.Style.OverflowY != "scroll" {
			box = box.Parent
		}
		if box == nil || box.MaxScrollY <= 0 {
			return
		}
		state := e.scrollState(box.Node.ID)
		if state.dragging {
			return
		}
		state.maximum = box.MaxScrollY
		next := clampScroll(state.current+deltaY, state.maximum)
		if next == state.current {
			box = box.Parent
			continue
		}
		state.current = next
		state.target = next
		state.from = next
		state.started = nil
		e.notifyChange()
		return
	}
}

func (e *Engine) Pointer(box *Box, eventType string, x, y float64) {
	if e.pointerDrag(box, eventType, x, y) {
		return
	}
	e.pointerButtons(box, eventType)
	e.pointerTextSelection(box, eventType, x, y)
	e.pointerTextHover(box, eventType, x, y)
	if eventType == "pointerdown" && box != nil && box.Scrollbar != nil &&
		x >= box.Scrollbar.HitX && x <= box.Scrollbar.HitX+box.Scrollbar.HitWidth &&
		y >= box.Scrollbar.Y && y <= box.Scrollbar.Y+box.Scrollbar.Height {
		state := e.scrollState(box.Node.ID)
		if y >= box.Scrollbar.ThumbY && y <= box.Scrollbar.ThumbY+box.Scrollbar.ThumbHeight {
			state.dragging = true
			state.dragStartY = y
			state.pendingDragY = y
			state.dragFrom = state.current
			state.dragMaximum = box.MaxScrollY
			state.dragTravel = math.Max(1, box.Scrollbar.Height-box.Scrollbar.ThumbHeight)
			state.target = state.current
			state.started = nil
			state.visualFrom = state.visualProgress
			state.visualStart = nil
			e.pointerCapture = box.Node.ID
			e.requestScrollFrame(box.Node.ID)
		} else {
			direction := 1.0
			if y < box.Scrollbar.ThumbY {
				direction = -1
			}
			e.Wheel(box, direction*box.Scrollbar.Height*0.9)
		}
		return
	}

	state := e.states[e.pointerCapture]
	if state == nil || !state.dragging {
		return
	}
	switch eventType {
	case "pointermove":
		state.pendingDragY = y
		e.requestScrollFrame(e.pointerCapture)
	case "pointerup", "click":
		state.pendingDragY = y
		state.current = clampScroll(state.dragFrom+(y-state.dragStartY)*state.dragMaximum/state.dragTravel, state.dragMaximum)
		state.target = state.current
		state.dragging = false
		state.started = nil
		state.visualFrom = state.visualProgress
		state.visualStart = nil
		id := e.pointerCapture
		e.pointerCapture = 0
		e.requestScrollFrame(id)
		e.notifyChange()
	}
}

func (e *Engine) prune(seen map[int]bool) {
	for id := range e.states {
		if !seen[id] {
			delete(e.states, id)
			delete(e.active, id)
		}
	}
	for id := range e.buttonStates {
		if !seen[id] {
			delete(e.buttonStates, id)
			delete(e.active, id)
		}
	}
	for id := range e.transitions {
		if !seen[id] {
			delete(e.transitions, id)
			delete(e.active, id)
		}
	}
	for id := range e.indeterminate {
		if !seen[id] {
			delete(e.indeterminate, id)
			delete(e.active, id)
		}
	}
	for id := range e.dragStates {
		if !seen[id] {
			delete(e.dragStates, id)
			delete(e.active, id)
		}
	}
	if !seen[e.dragCapture] {
		e.dragCapture = 0
	}
	if !seen[e.buttonHoverID] {
		e.buttonHoverID = 0
	}
	if !seen[e.buttonPressID] {
		e.buttonPressID = 0
	}
	if !seen[e.inputPointerCapture] {
		e.inputPointerCapture = 0
	}
	if !seen[e.textPointerCapture] {
		e.textPointerCapture = 0
	}
	if e.selectedTextScope != 0 {
		valid := seen[e.selectedTextScope] && seen[e.textSelectionAnchor.id] && seen[e.textSelectionCaret.id]
		for _, shown := range e.textSelectionShown {
			box := e.FindBox(shown.id)
			if box == nil || box.Node.Text != shown.text || box.Node.SelectionStart != shown.start || box.Node.SelectionEnd != shown.end {
				valid = false
				break
			}
		}
		if !valid {
			e.clearTextSelection()
			e.suppressTextClick = false
		}
	}
	if !seen[e.hoverTextID] {
		e.hoverTextID = 0
	}
}

func (e *Engine) Close() {
	if e.framePending && e.cancelFrame != nil {
		e.cancelFrame(e.frameID)
	}
	e.framePending = false
	e.frameID = 0
	clear(e.active)
	clear(e.buttonStates)
	clear(e.transitions)
	clear(e.indeterminate)
	clear(e.dragStates)
	e.dragCapture = 0
	e.dragEvents = nil
	e.transitionEnds = nil
	e.buttonHoverID = 0
	e.buttonPressID = 0
	e.clearTextSelection()
	e.suppressTextClick = false
}
