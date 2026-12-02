package ui

import (
	"fmt"
	"math"
)

const (
	buttonHoverDuration   = 120.0
	buttonReleaseDuration = 140.0
	buttonHoverAlpha      = 0.035
	buttonPressAlpha      = 0.12
)

type buttonTransition struct {
	value    float64
	from     float64
	target   float64
	duration float64
	started  *float64
}

func (t *buttonTransition) setTarget(target, duration float64) bool {
	if t.target == target {
		return false
	}
	t.from = t.value
	t.target = target
	t.duration = duration
	t.started = nil
	return true
}

func (t *buttonTransition) jump(value float64) {
	t.value = value
	t.from = value
	t.target = value
	t.started = nil
}

func (t *buttonTransition) advance(timestamp float64) (bool, bool) {
	if t.started == nil && t.value == t.target {
		return false, false
	}
	if t.started == nil {
		value := timestamp
		t.started = &value
	}
	progress := clampScroll((timestamp-*t.started)/t.duration, 1)
	eased := 1 - math.Pow(1-progress, 3)
	previous := t.value
	t.value = t.from + (t.target-t.from)*eased
	if progress >= 1 {
		t.value = t.target
		t.started = nil
		return false, t.value != previous
	}
	return true, t.value != previous
}

type buttonState struct {
	hover buttonTransition
	press buttonTransition
}

func buttonBox(box *Box) *Box {
	for box != nil && box.Node.Type != "button" {
		box = box.Parent
	}
	return box
}

func (e *Engine) buttonState(id int) *buttonState {
	state := e.buttonStates[id]
	if state == nil {
		state = &buttonState{}
		e.buttonStates[id] = state
	}
	return state
}

func (e *Engine) setButtonHover(id int) {
	if e.buttonHoverID == id {
		return
	}
	if e.buttonHoverID != 0 {
		state := e.buttonState(e.buttonHoverID)
		state.hover.setTarget(0, buttonHoverDuration)
		e.requestScrollFrame(e.buttonHoverID)
	}
	e.buttonHoverID = id
	if id != 0 {
		state := e.buttonState(id)
		state.hover.setTarget(1, buttonHoverDuration)
		e.requestScrollFrame(id)
	}
	e.notifyChange()
}

func (e *Engine) setButtonPressed(id int, pressed bool, duration float64) {
	if id == 0 {
		return
	}
	state := e.buttonState(id)
	target := 0.0
	if pressed {
		target = 1
	}
	if state.press.setTarget(target, duration) {
		e.requestScrollFrame(id)
		e.notifyChange()
	}
}

func (e *Engine) pointerButtons(box *Box, eventType string) {
	target := buttonBox(box)
	targetID := 0
	if target != nil {
		targetID = target.Node.ID
	}
	switch eventType {
	case "pointermove":
		if e.buttonPressID != 0 {
			pressed := targetID == e.buttonPressID
			e.setButtonPressed(e.buttonPressID, pressed, buttonHoverDuration)
			if pressed {
				e.setButtonHover(e.buttonPressID)
			} else {
				e.setButtonHover(0)
			}
			return
		}
		e.setButtonHover(targetID)
	case "pointerdown":
		if e.buttonPressID != 0 && e.buttonPressID != targetID {
			e.setButtonPressed(e.buttonPressID, false, buttonReleaseDuration)
		}
		e.setButtonHover(targetID)
		e.buttonPressID = targetID
		if targetID != 0 {
			state := e.buttonState(targetID)
			state.press.jump(1)
			e.notifyChange()
		}
	case "pointerup":
		if e.buttonPressID != 0 {
			e.setButtonPressed(e.buttonPressID, false, buttonReleaseDuration)
			e.buttonPressID = 0
		}
		e.setButtonHover(targetID)
	}
}

func (e *Engine) advanceButton(state *buttonState, timestamp float64) (bool, bool) {
	hoverActive, hoverChanged := state.hover.advance(timestamp)
	pressActive, pressChanged := state.press.advance(timestamp)
	return hoverActive || pressActive, hoverChanged || pressChanged
}

func (e *Engine) buttonOverlay(id int) string {
	state := e.buttonStates[id]
	if state == nil {
		return ""
	}
	alpha := buttonHoverAlpha*state.hover.value + buttonPressAlpha*state.press.value
	if alpha <= 0 {
		return ""
	}
	return fmt.Sprintf("#000000%02x", int(math.Round(math.Min(alpha, 1)*255)))
}
