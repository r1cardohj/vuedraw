package ui

import (
	"github.com/r1cardohj/vuedraw/internal/text"
)

func (e *Engine) pointerTextHover(box *Box, eventType string, x, y float64) {
	if eventType != "pointermove" && eventType != "pointerdown" {
		return
	}
	id, offset := 0, -1
	if box != nil && box.Node.Type == "text" && box.Node.Spans != "" {
		if rune, ok := e.TextPointerOffset(box, x, y); ok {
			id, offset = box.Node.ID, rune
		}
	}
	if id != e.hoverTextID || offset != e.hoverTextRune {
		e.hoverTextID, e.hoverTextRune = id, offset
		e.notifyChange()
	}
}

type textSelectionPoint struct {
	id     int
	offset int
}

type textSelectionSnapshot struct {
	id         int
	text       string
	start, end int
}

type textSelectionPart struct {
	box        *Box
	start, end int
}

func selectionEnabled(node *Node) bool {
	return node.Selectable != nil && *node.Selectable
}

func (e *Engine) textSelectionScope(box *Box) *Box {
	if box == nil || box.Node.Type != "text" {
		return nil
	}
	for current := box; current != nil; current = current.Parent {
		if current.Node.Selectable == nil {
			continue
		}
		if *current.Node.Selectable {
			return current
		}
		return nil
	}
	return nil
}

func textSelectionTexts(scope *Box) []*Box {
	if scope == nil {
		return nil
	}
	if scope.Node.Type == "text" {
		return []*Box{scope}
	}
	var texts []*Box
	var walk func(*Box)
	walk = func(box *Box) {
		for _, child := range box.Children {
			if child.Node.Selectable != nil {
				continue
			}
			if child.Node.Type == "text" {
				texts = append(texts, child)
			}
			walk(child)
		}
	}
	walk(scope)
	return texts
}

func (e *Engine) textSelectionPointAt(scope *Box, x, y float64) (textSelectionPoint, bool) {
	if hit := e.HitTest(x, y); hit != nil && e.textSelectionScope(hit) == scope {
		offset, ok := e.TextPointerOffset(hit, x, y)
		return textSelectionPoint{id: hit.Node.ID, offset: offset}, ok
	}
	texts := textSelectionTexts(scope)
	var nearest *Box
	nearestDistance := -1.0
	for _, candidate := range texts {
		dx := max(candidate.X-x, 0, x-candidate.X-candidate.Width)
		dy := max(candidate.Y-y, 0, y-candidate.Y-candidate.Height)
		distance := dx*dx + dy*dy
		if nearestDistance < 0 || distance < nearestDistance {
			nearest, nearestDistance = candidate, distance
		}
	}
	if nearest == nil {
		return textSelectionPoint{}, false
	}
	offset, ok := e.TextPointerOffset(nearest, x, y)
	return textSelectionPoint{id: nearest.Node.ID, offset: offset}, ok
}

func (e *Engine) textSelectionParts() []textSelectionPart {
	scope := e.FindBox(e.selectedTextScope)
	texts := textSelectionTexts(scope)
	indices := make(map[int]int, len(texts))
	for index, box := range texts {
		indices[box.Node.ID] = index
	}
	a, b := e.textSelectionAnchor, e.textSelectionCaret
	ai, aok := indices[a.id]
	bi, bok := indices[b.id]
	if !aok || !bok || ai == bi && a.offset == b.offset {
		return nil
	}
	if ai > bi || ai == bi && a.offset > b.offset {
		a, b = b, a
		ai, bi = bi, ai
	}
	parts := make([]textSelectionPart, 0, bi-ai+1)
	for index := ai; index <= bi; index++ {
		box := texts[index]
		start, end := 0, len([]rune(box.Node.Text))
		if index == ai {
			start = max(0, min(a.offset, end))
		}
		if index == bi {
			end = max(start, min(b.offset, end))
		}
		parts = append(parts, textSelectionPart{box: box, start: start, end: end})
	}
	return parts
}

func (e *Engine) syncTextSelection() {
	for _, shown := range e.textSelectionShown {
		if box := e.FindBox(shown.id); box != nil {
			box.Node.SelectionStart = 0
			box.Node.SelectionEnd = 0
		}
	}
	e.textSelectionShown = nil
	for _, part := range e.textSelectionParts() {
		part.box.Node.SelectionStart = part.start
		part.box.Node.SelectionEnd = part.end
		e.textSelectionShown = append(e.textSelectionShown, textSelectionSnapshot{
			id: part.box.Node.ID, text: part.box.Node.Text, start: part.start, end: part.end,
		})
	}
}

func (e *Engine) pointerTextSelection(box *Box, eventType string, x, y float64) {
	if eventType == "pointerdown" {
		e.suppressTextClick = false
		hadSelection := len(e.textSelectionShown) > 0
		e.clearTextSelection()
		scope := e.textSelectionScope(box)
		if scope == nil {
			if hadSelection {
				e.notifyChange()
			}
			return
		}
		offset, ok := e.TextPointerOffset(box, x, y)
		if !ok {
			return
		}
		point := textSelectionPoint{id: box.Node.ID, offset: offset}
		e.textPointerCapture = scope.Node.ID
		e.selectedTextScope = scope.Node.ID
		e.textSelectionAnchor = point
		e.textSelectionCaret = point
		e.syncTextSelection()
		e.notifyChange()
		return
	}
	if e.textPointerCapture == 0 || (eventType != "pointermove" && eventType != "pointerup") {
		return
	}
	scope := e.FindBox(e.textPointerCapture)
	if scope == nil || !selectionEnabled(scope.Node) {
		e.textPointerCapture = 0
		return
	}
	if point, ok := e.textSelectionPointAt(scope, x, y); ok {
		e.textSelectionCaret = point
		e.syncTextSelection()
		e.notifyChange()
	}
	if eventType == "pointerup" {
		e.textPointerCapture = 0
		e.suppressTextClick = e.textSelectionAnchor != e.textSelectionCaret
	}
}

func (e *Engine) clearTextSelection() {
	for _, shown := range e.textSelectionShown {
		if box := e.FindBox(shown.id); box != nil {
			box.Node.SelectionStart = 0
			box.Node.SelectionEnd = 0
		}
	}
	e.textSelectionShown = nil
	e.textPointerCapture = 0
	e.selectedTextScope = 0
	e.textSelectionAnchor = textSelectionPoint{}
	e.textSelectionCaret = textSelectionPoint{}
}

func (e *Engine) ConsumeTextSelectionClick() bool {
	suppress := e.suppressTextClick
	e.suppressTextClick = false
	return suppress
}

func (e *Engine) InputPointerOffset(box *Box, eventType string, x, y float64) (int, bool) {
	if eventType == "pointerdown" {
		e.inputPointerCapture = 0
		if box == nil || !isInputNode(box.Node) {
			return 0, false
		}
		e.inputPointerCapture = box.Node.ID
	} else {
		if e.inputPointerCapture == 0 {
			return 0, false
		}
		box = e.FindBox(e.inputPointerCapture)
	}
	if box == nil || !isInputNode(box.Node) {
		e.inputPointerCapture = 0
		return 0, false
	}
	if eventType == "pointerup" {
		defer func() { e.inputPointerCapture = 0 }()
	}

	edge := edgesOf(box.Node.Style)
	if box.Node.Type == "textarea" {
		layout := e.textareaLayout(box)
		runeIndex := layout.IndexAt(float32(x-box.X-edge.left), float32(y-box.Y-edge.top))
		return runeToUTF16Index(box.Node.Value, runeIndex), true
	}
	display := e.inputDisplay(box)
	target := x - box.X - edge.left + display.offset
	if target <= 0 {
		return 0, true
	}

	size := fontSize(box.Node.Style)
	weight := fontWeight(box.Node.Style)
	runes := []rune(box.Node.Value)
	var boundaries text.Boundaries
	boundaries.Reset(runes)
	offsets := boundaries.GraphemeOffsets()
	offset := 0
	units := 0
	ri := 0
	previousWidth := 0.0
	for k := 0; k+1 < len(offsets); k++ {
		for ri < offsets[k+1] {
			if runes[ri] > 0xffff {
				units += 2
			} else {
				units++
			}
			ri++
		}
		width := e.measurer.Measure(utf16Prefix(box.Node.Value, units), size, weight, box.Node.Style.LineHeight).Width
		if target < (previousWidth+width)/2 {
			return offset, true
		}
		offset = units
		previousWidth = width
	}
	return offset, true
}
