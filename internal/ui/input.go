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

func (e *Engine) pointerTextSelection(box *Box, eventType string, x, y float64) {
	if eventType == "pointerdown" {
		e.suppressTextClick = false
		e.textPointerCapture = 0
		hadSelection := e.selectedTextID != 0
		e.clearTextSelection()
		if box == nil || box.Node.Type != "text" || !box.Node.Selectable {
			if hadSelection {
				e.notifyChange()
			}
			return
		}
		offset, ok := e.TextPointerOffset(box, x, y)
		if !ok {
			return
		}
		e.textPointerCapture = box.Node.ID
		e.selectedTextID = box.Node.ID
		box.Node.SelectionStart = offset
		box.Node.SelectionEnd = offset
		e.notifyChange()
		return
	}
	if e.textPointerCapture == 0 || (eventType != "pointermove" && eventType != "pointerup") {
		return
	}
	box = e.FindBox(e.textPointerCapture)
	if box == nil || !box.Node.Selectable {
		e.textPointerCapture = 0
		return
	}
	if offset, ok := e.TextPointerOffset(box, x, y); ok {
		box.Node.SelectionEnd = offset
		e.notifyChange()
	}
	if eventType == "pointerup" {
		e.textPointerCapture = 0
		e.suppressTextClick = box.Node.SelectionStart != box.Node.SelectionEnd
	}
}

func (e *Engine) clearTextSelection() {
	if box := e.FindBox(e.selectedTextID); box != nil {
		box.Node.SelectionStart = 0
		box.Node.SelectionEnd = 0
	}
	e.selectedTextID = 0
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
