package host

import "math"

// browserWheel maps a DOM wheel delta onto the native ScrollView APIs.
//
// deltaMode 0 (DOM_DELTA_PIXEL) is continuous/precise input — on macOS Chrome
// and Safari, two-finger trackpad swipes always report this — and must use
// WheelImmediate for 1:1 tracking (Darwin/Windows parity).
//
// Line/page modes keep the eased Wheel path used for discrete mouse wheels.
//
// Sign: DOM deltaY already matches scrollTop (positive = scroll down). Do not
// apply Cocoa's scrollingDeltaY negation here; that flip is Darwin-only.
func browserWheel(deltaY float64, deltaMode int, pageHeight float64) (delta float64, immediate bool) {
	switch deltaMode {
	case 1: // DOM_DELTA_LINE
		return deltaY * 33, false
	case 2: // DOM_DELTA_PAGE
		if pageHeight <= 0 {
			pageHeight = 1
		}
		return deltaY * pageHeight, false
	default: // DOM_DELTA_PIXEL and unknown
		return deltaY, true
	}
}

// browserWheelIntent filters macOS trackpad quirks before browserWheel:
//   - ctrlKey: Chrome/Safari synthesize pinch-zoom as wheel+ctrl; ignore so
//     pinch does not scroll the canvas.
//   - dominant deltaX: ignore mostly-horizontal pans so diagonal trackpad
//     motion does not jitter a vertical ScrollView.
func browserWheelIntent(deltaX, deltaY float64, deltaMode int, pageHeight float64, ctrlKey bool) (delta float64, immediate, ok bool) {
	if ctrlKey {
		return 0, false, false
	}
	if math.Abs(deltaX) > math.Abs(deltaY) {
		return 0, false, false
	}
	delta, immediate = browserWheel(deltaY, deltaMode, pageHeight)
	if delta == 0 {
		return 0, false, false
	}
	return delta, immediate, true
}
