package ui

import "unicode/utf16"

// InputRangeBounds returns the visible rectangles of a UTF-16 range in a
// single-line input. Collapsed and unsupported ranges return no rectangles.
func (e *Engine) InputRangeBounds(id, start, end int) []ClipRect {
	box := e.FindBox(id)
	if box == nil || box.Node.Type != "input" || start == end {
		return nil
	}
	length := len(utf16.Encode([]rune(box.Node.Value)))
	start = max(0, min(start, length))
	end = max(0, min(end, length))
	if end < start {
		start, end = end, start
	}
	display := e.inputDisplay(box)
	size := fontSize(box.Node.Style)
	weight := fontWeight(box.Node.Style)
	lineHeight := box.Node.Style.LineHeight
	left := box.X + edgesOf(box.Node.Style).left
	startX := left + e.measurer.Measure(utf16Prefix(box.Node.Value, start), size, weight, lineHeight).Width - display.offset
	endX := left + e.measurer.Measure(utf16Prefix(box.Node.Value, end), size, weight, lineHeight).Width - display.offset
	caret := e.inputCaret(box)
	rect := intersectAccessibilityRect(ClipRect{X: startX, Y: caret.Y, Width: endX - startX, Height: caret.Height}, display.clip)
	if rect.Width == 0 || rect.Height == 0 {
		return nil
	}
	return []ClipRect{rect}
}

// InputOffsetAtPoint returns the UTF-16 offset at a window-relative point.
func (e *Engine) InputOffsetAtPoint(id int, x, y float64) (int, bool) {
	box := e.FindBox(id)
	if box == nil || box.Node.Type != "input" {
		return 0, false
	}
	offset, ok := e.InputPointerOffset(box, "pointerdown", x, y)
	e.InputPointerOffset(box, "pointerup", x, y)
	return offset, ok
}
