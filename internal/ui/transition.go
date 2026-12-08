package ui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

var transitionProperties = []string{"opacity", "transform", "backgroundColor", "color", "borderColor", "height", "width"}

type transitionSpec struct {
	duration float64
	delay    float64
	ease     func(float64) float64
}

type transitionValue struct {
	current []float64
	from    []float64
	target  []float64
	next    []float64
	spec    transitionSpec
	started *float64
	mix     func(from, target []float64, t float64, out []float64)
}

type transitionState map[string]*transitionValue

func (v *transitionValue) inFlight() bool {
	return v.started != nil || !slicesEqual(v.current, v.target)
}

func (state transitionState) inFlight() bool {
	for _, value := range state {
		if value.inFlight() {
			return true
		}
	}
	return false
}

func (e *Engine) recordTransitionEnd(id int) {
	for _, existing := range e.transitionEnds {
		if existing == id {
			return
		}
	}
	e.transitionEnds = append(e.transitionEnds, id)
}

// TakeTransitionEnds returns the ids whose transitions reached their
// targets since the last call, clearing the queue.
func (e *Engine) TakeTransitionEnds() []int {
	ends := e.transitionEnds
	e.transitionEnds = nil
	return ends
}

func slicesEqual(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for index := range a {
		if a[index] != b[index] {
			return false
		}
	}
	return true
}

func (v *transitionValue) setTarget(target []float64, spec transitionSpec) bool {
	if v.target != nil && slicesEqual(v.target, target) {
		return false
	}
	if v.current == nil || spec.duration <= 0 {
		v.current = append([]float64(nil), target...)
		v.from = append([]float64(nil), target...)
		v.target = append([]float64(nil), target...)
		v.next = make([]float64, len(target))
		v.spec = spec
		v.started = nil
		return false
	}
	v.from = append(v.from[:0], v.current...)
	v.target = append([]float64(nil), target...)
	v.spec = spec
	v.started = nil
	return true
}

func (v *transitionValue) advance(timestamp float64) (bool, bool) {
	if v.started == nil {
		if slicesEqual(v.current, v.target) {
			return false, false
		}
		value := timestamp
		v.started = &value
	}
	elapsed := timestamp - *v.started - v.spec.delay
	if elapsed < 0 {
		return true, false
	}
	progress := clampScroll(elapsed/v.spec.duration, 1)
	if progress >= 1 {
		changed := !slicesEqual(v.current, v.target)
		copy(v.current, v.target)
		v.started = nil
		return false, changed
	}
	v.mix(v.from, v.target, v.spec.ease(progress), v.next)
	changed := !slicesEqual(v.current, v.next)
	copy(v.current, v.next)
	return true, changed
}

func linearMix(from, target []float64, t float64, out []float64) {
	for index := range from {
		out[index] = from[index] + (target[index]-from[index])*t
	}
}

func colorMix(from, target []float64, t float64, out []float64) {
	mixed := mixColor(
		[4]float64{from[0], from[1], from[2], from[3]},
		[4]float64{target[0], target[1], target[2], target[3]},
		t,
	)
	copy(out, mixed[:])
}

func transitionTarget(style Style, property string) ([]float64, bool) {
	switch property {
	case "opacity":
		value := 1.0
		if style.Opacity != nil {
			value = *style.Opacity
		}
		return []float64{value}, true
	case "transform":
		t := parseTransform(style.Transform)
		return []float64{t.tx, t.ty, t.sx, t.sy}, true
	case "height", "width":
		var raw any
		if property == "height" {
			raw = style.Height
		} else {
			raw = style.Width
		}
		value, ok := fixedLength(raw)
		if !ok {
			return nil, false
		}
		return []float64{value}, true
	default:
		var raw string
		switch property {
		case "backgroundColor":
			raw = style.BackgroundColor
		case "color":
			raw = style.Color
		case "borderColor":
			raw = style.BorderColor
		}
		if raw == "" {
			return []float64{0, 0, 0, 0}, true
		}
		parsed, ok := parseColor(raw)
		return parsed[:], ok
	}
}

func formatTransformValue(value []float64) string {
	if value[0] == 0 && value[1] == 0 && value[2] == 1 && value[3] == 1 {
		return ""
	}
	return fmt.Sprintf("translate(%gpx, %gpx) scale(%g, %g)", value[0], value[1], value[2], value[3])
}

func (state transitionState) apply(style *Style) {
	for property, value := range state {
		switch property {
		case "opacity":
			current := value.current[0]
			style.Opacity = &current
		case "transform":
			style.Transform = formatTransformValue(value.current)
		case "height":
			style.Height = value.current[0]
		case "width":
			style.Width = value.current[0]
		case "backgroundColor", "borderColor":
			var c [4]float64
			copy(c[:], value.current)
			formatted := ""
			if c[3] >= 0.5 {
				formatted = formatColor(c)
			}
			if property == "backgroundColor" {
				style.BackgroundColor = formatted
			} else {
				style.BorderColor = formatted
			}
		case "color":
			var c [4]float64
			copy(c[:], value.current)
			style.Color = formatColor(c)
		}
	}
}

func (e *Engine) syncTransitions(node *Node) {
	if node.Style.Indeterminate && !e.reduceMotion {
		if _, running := e.indeterminate[node.ID]; !running {
			e.indeterminate[node.ID] = e.currentTime()
		}
		e.requestScrollFrame(node.ID)
	} else {
		delete(e.indeterminate, node.ID)
	}
	specs := parseTransition(node.Style.Transition)
	if len(specs) == 0 {
		delete(e.transitions, node.ID)
	} else {
		state := e.transitions[node.ID]
		if state == nil {
			state = make(transitionState)
			e.transitions[node.ID] = state
		}
		for _, property := range transitionProperties {
			spec, ok := specs[property]
			if !ok {
				spec, ok = specs["all"]
			}
			if !ok {
				delete(state, property)
				continue
			}
			target, interpolable := transitionTarget(node.Style, property)
			if target == nil {
				delete(state, property)
				continue
			}
			if !interpolable || e.reduceMotion {
				spec.duration = 0
			}
			value := state[property]
			if value == nil {
				mix := linearMix
				if property == "backgroundColor" || property == "color" || property == "borderColor" {
					mix = colorMix
				}
				value = &transitionValue{mix: mix}
				state[property] = value
			}
			previous := value.target
			if value.setTarget(target, spec) {
				e.requestScrollFrame(node.ID)
			} else if previous != nil && !slicesEqual(previous, target) {
				e.recordTransitionEnd(node.ID)
			}
		}
	}
	for _, child := range node.Children {
		e.syncTransitions(child)
	}
}

func (e *Engine) indeterminateOffset(id int, trackWidth float64) float64 {
	started, running := e.indeterminate[id]
	if !running {
		return 0
	}
	const duration = 1200.0
	progress := math.Mod(math.Max(0, e.currentTime()-started)/duration, 1)
	trackWidth = math.Max(0, trackWidth)
	fill := trackWidth * 0.3
	return -fill + (trackWidth+fill)*progress
}

// transitionNode returns node with animated style values substituted,
// copying only the spine down to nodes that carry transition state.
func (e *Engine) transitionNode(node *Node) *Node {
	var children []*Node
	for index, child := range node.Children {
		replacement := e.transitionNode(child)
		if replacement != child {
			if children == nil {
				children = append([]*Node(nil), node.Children...)
			}
			children[index] = replacement
		}
	}
	state := e.transitions[node.ID]
	if state == nil && children == nil {
		return node
	}
	copied := *node
	if children != nil {
		copied.Children = children
	}
	if state != nil {
		state.apply(&copied.Style)
	}
	return &copied
}

func (state transitionState) advance(timestamp float64) (bool, bool) {
	active, changed := false, false
	for _, value := range state {
		valueActive, valueChanged := value.advance(timestamp)
		active = active || valueActive
		changed = changed || valueChanged
	}
	return active, changed
}

func parseTransition(value string) map[string]transitionSpec {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	result := make(map[string]transitionSpec)
	for _, segment := range splitTransitionSegments(value) {
		fields := strings.Fields(segment)
		if len(fields) == 0 {
			continue
		}
		property := normalizeTransitionProperty(fields[0])
		if property == "" {
			continue
		}
		spec := transitionSpec{ease: easeCurve}
		times := 0
		for _, field := range fields[1:] {
			if duration, ok := parseTransitionTime(field); ok {
				if times == 0 {
					spec.duration = duration
				} else {
					spec.delay = duration
				}
				times++
				continue
			}
			if ease := parseTransitionEase(field); ease != nil {
				spec.ease = ease
			}
		}
		if property == "all" {
			for _, name := range transitionProperties {
				result[name] = spec
			}
		} else {
			result[property] = spec
		}
	}
	return result
}

// splitTransitionSegments splits on commas outside parentheses, so
// cubic-bezier(...) stays in one segment.
func splitTransitionSegments(value string) []string {
	var segments []string
	depth, start := 0, 0
	for index, r := range value {
		switch r {
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				segments = append(segments, value[start:index])
				start = index + 1
			}
		}
	}
	return append(segments, value[start:])
}

func normalizeTransitionProperty(name string) string {
	switch strings.ToLower(strings.ReplaceAll(name, "-", "")) {
	case "opacity":
		return "opacity"
	case "transform":
		return "transform"
	case "backgroundcolor":
		return "backgroundColor"
	case "color":
		return "color"
	case "bordercolor":
		return "borderColor"
	case "height":
		return "height"
	case "width":
		return "width"
	case "all":
		return "all"
	default:
		return ""
	}
}

func parseTransitionTime(field string) (float64, bool) {
	if strings.HasSuffix(field, "ms") {
		value, err := strconv.ParseFloat(strings.TrimSuffix(field, "ms"), 64)
		return value, err == nil
	}
	if strings.HasSuffix(field, "s") {
		value, err := strconv.ParseFloat(strings.TrimSuffix(field, "s"), 64)
		return value * 1000, err == nil
	}
	return 0, false
}

var (
	linearCurve    = func(t float64) float64 { return t }
	easeCurve      = cubicBezierEase(0.25, 0.1, 0.25, 1)
	easeInCurve    = cubicBezierEase(0.42, 0, 1, 1)
	easeOutCurve   = cubicBezierEase(0, 0, 0.58, 1)
	easeInOutCurve = cubicBezierEase(0.42, 0, 0.58, 1)
)

func parseTransitionEase(field string) func(float64) float64 {
	switch field {
	case "linear":
		return linearCurve
	case "ease":
		return easeCurve
	case "ease-in":
		return easeInCurve
	case "ease-out":
		return easeOutCurve
	case "ease-in-out":
		return easeInOutCurve
	}
	if strings.HasPrefix(field, "cubic-bezier(") && strings.HasSuffix(field, ")") {
		args := transformArgs(strings.TrimSuffix(strings.TrimPrefix(field, "cubic-bezier("), ")"))
		if len(args) == 4 {
			return cubicBezierEase(args[0], args[1], args[2], args[3])
		}
	}
	return nil
}

func cubicBezierEase(x1, y1, x2, y2 float64) func(float64) float64 {
	clamp01 := func(v float64) float64 { return math.Min(1, math.Max(0, v)) }
	cx := 3 * clamp01(x1)
	bx := 3*(clamp01(x2)-clamp01(x1)) - cx
	ax := 1 - cx - bx
	cy := 3 * y1
	by := 3*(y2-y1) - cy
	ay := 1 - cy - by
	sampleX := func(t float64) float64 { return ((ax*t+bx)*t + cx) * t }
	sampleY := func(t float64) float64 { return ((ay*t+by)*t + cy) * t }
	sampleDX := func(t float64) float64 { return (3*ax*t+2*bx)*t + cx }
	return func(x float64) float64 {
		if x <= 0 {
			return 0
		}
		if x >= 1 {
			return 1
		}
		t := x
		for i := 0; i < 8; i++ {
			err := sampleX(t) - x
			if math.Abs(err) < 1e-6 {
				return sampleY(t)
			}
			derivative := sampleDX(t)
			if math.Abs(derivative) < 1e-6 {
				break
			}
			t -= err / derivative
		}
		low, high := 0.0, 1.0
		t = x
		for high-low > 1e-6 {
			if sampleX(t) < x {
				low = t
			} else {
				high = t
			}
			t = (low + high) / 2
		}
		return sampleY(t)
	}
}
