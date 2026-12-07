package host

// browserWheel maps a DOM wheel event onto the native ScrollView APIs.
// deltaMode 0 (DOM_DELTA_PIXEL) is continuous/precise input (trackpads) and
// must use WheelImmediate for 1:1 tracking — matching Darwin/Windows hosts.
// Line/page modes keep the eased Wheel path used for discrete mouse wheels.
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
