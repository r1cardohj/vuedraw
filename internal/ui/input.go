package ui

func (e *Engine) InputPointerOffset(box *Box, eventType string, x float64) (int, bool) {
	if eventType == "pointerdown" {
		e.inputPointerCapture = 0
		if box == nil || box.Node.Type != "input" {
			return 0, false
		}
		e.inputPointerCapture = box.Node.ID
	} else {
		if e.inputPointerCapture == 0 {
			return 0, false
		}
		box = e.FindBox(e.inputPointerCapture)
	}
	if box == nil || box.Node.Type != "input" {
		e.inputPointerCapture = 0
		return 0, false
	}
	if eventType == "pointerup" {
		defer func() { e.inputPointerCapture = 0 }()
	}

	edge := edgesOf(box.Node.Style)
	display := e.inputDisplay(box)
	target := x - box.X - edge.left + display.offset
	if target <= 0 {
		return 0, true
	}

	size := fontSize(box.Node.Style)
	weight := fontWeight(box.Node.Style)
	offset := 0
	previousWidth := 0.0
	for _, char := range box.Node.Value {
		next := offset + 1
		if char > 0xffff {
			next++
		}
		width := e.measurer.Measure(utf16Prefix(box.Node.Value, next), size, weight).Width
		if target < (previousWidth+width)/2 {
			return offset, true
		}
		offset = next
		previousWidth = width
	}
	return offset, true
}
