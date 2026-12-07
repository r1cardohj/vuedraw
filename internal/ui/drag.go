package ui

import "math"

const (
	dragThreshold = 4.0
	dragRestDelta = 0.5
	dragRestSpeed = 10.0
	// Win32 often coalesces WM_MOUSEMOVE into large jumps; sub-ms samples then
	// report absurd speeds and fling the settle spring.
	dragMinSampleMS = 1.0
	dragMaxSpeed    = 4500.0
)

type DragEvent struct {
	Type string  `json:"type"`
	ID   int     `json:"id"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	VX   float64 `json:"vx"`
	VY   float64 `json:"vy"`
}

type dragState struct {
	config   DragConfig
	pressed  bool
	active   bool
	settling bool
	startX   float64
	startY   float64
	baseX    float64
	baseY    float64
	offsetX  float64
	offsetY  float64
	velX     float64
	velY     float64
	lastX    float64
	lastY    float64
	lastT    float64
	fromX    float64
	fromY    float64
	targetX  float64
	targetY  float64
	svX      float64
	svY      float64
	startT   *float64
	appliedX float64
	appliedY float64
}

func springParams(config DragConfig) (float64, float64) {
	duration := config.Duration
	if duration <= 0 {
		duration = 500
	}
	omega := 2 * math.Pi / (duration / 1000)
	zeta := 1 - config.Bounce
	return omega, zeta
}

// springEval returns position and velocity at t seconds for a damped spring
// starting at offset with velocity, solved analytically so frame rate does
// not change the path.
func springEval(offset, velocity, omega, zeta, t float64) (float64, float64) {
	if zeta < 1 {
		alpha := zeta * omega
		wd := omega * math.Sqrt(1-zeta*zeta)
		decay := math.Exp(-alpha * t)
		b := (velocity + alpha*offset) / wd
		cos := math.Cos(wd * t)
		sin := math.Sin(wd * t)
		return decay * (offset*cos + b*sin), decay * (velocity*cos - ((alpha*velocity+omega*omega*offset)/wd)*sin)
	}
	if zeta == 1 {
		decay := math.Exp(-omega * t)
		b := velocity + omega*offset
		return (offset + b*t) * decay, (velocity - b*omega*t) * decay
	}
	s := omega * math.Sqrt(zeta*zeta-1)
	r1 := -zeta*omega + s
	r2 := -zeta*omega - s
	c2 := (velocity - r1*offset) / (r2 - r1)
	c1 := offset - c2
	e1 := math.Exp(r1 * t)
	e2 := math.Exp(r2 * t)
	return c1*e1 + c2*e2, c1*r1*e1 + c2*r2*e2
}

func (e *Engine) dragState(id int, config *DragConfig) *dragState {
	state := e.dragStates[id]
	if state == nil {
		state = &dragState{}
		e.dragStates[id] = state
	}
	if config != nil {
		state.config = *config
	}
	return state
}

func (e *Engine) emitDrag(eventType string, id int, st *dragState) {
	e.dragEvents = append(e.dragEvents, DragEvent{Type: eventType, ID: id, X: st.offsetX, Y: st.offsetY, VX: st.velX, VY: st.velY})
}

// TakeDragEvents returns pending drag events, clearing the queue.
func (e *Engine) TakeDragEvents() []DragEvent {
	events := e.dragEvents
	e.dragEvents = nil
	return events
}

func rubberband(value, lo, hi, dimension float64) float64 {
	if value < lo {
		excess := lo - value
		return lo - (excess*dimension)/(excess+dimension)
	}
	if value > hi {
		excess := value - hi
		return hi + (excess*dimension)/(excess+dimension)
	}
	return value
}

func clampDragSpeed(v float64) float64 {
	if v > dragMaxSpeed {
		return dragMaxSpeed
	}
	if v < -dragMaxSpeed {
		return -dragMaxSpeed
	}
	return v
}

func (e *Engine) dragOffset(st *dragState, ox, oy float64) (float64, float64) {
	if st.config.Axis == "x" {
		oy = st.baseY
	} else if st.config.Axis == "y" {
		ox = st.baseX
	}
	if b := st.config.Bounds; b != nil {
		if st.config.Bounce <= 0 {
			// Sliders and other critically-damped controls hard-clamp; rubberband
			// plus settle reads as a random bounce-back at the ends.
			ox = math.Min(b.MaxX, math.Max(b.MinX, ox))
			oy = math.Min(b.MaxY, math.Max(b.MinY, oy))
		} else {
			dx := math.Max(1, b.MaxX-b.MinX)
			dy := math.Max(1, b.MaxY-b.MinY)
			ox = rubberband(ox, b.MinX, b.MaxX, dx)
			oy = rubberband(oy, b.MinY, b.MaxY, dy)
		}
	}
	return ox, oy
}

func (e *Engine) dragRestTarget(st *dragState) (float64, float64) {
	tx, ty := st.offsetX, st.offsetY
	// bounce <= 0 means stop under the finger (and hard-clamped bounds). Snap
	// targets and bouncy drags still coast with residual velocity.
	if st.config.Bounce > 0 || len(st.config.Snap) > 0 {
		tx += st.velX * 0.15
		ty += st.velY * 0.15
	}
	if b := st.config.Bounds; b != nil {
		tx = math.Min(b.MaxX, math.Max(b.MinX, tx))
		ty = math.Min(b.MaxY, math.Max(b.MinY, ty))
	}
	if len(st.config.Snap) > 0 {
		best := st.config.Snap[0]
		bestDist := math.Hypot(tx-best[0], ty-best[1])
		for _, point := range st.config.Snap[1:] {
			dist := math.Hypot(tx-point[0], ty-point[1])
			if dist < bestDist {
				best, bestDist = point, dist
			}
		}
		return best[0], best[1]
	}
	return tx, ty
}

func (e *Engine) pointerDrag(box *Box, eventType string, x, y float64) bool {
	switch eventType {
	case "pointerdown":
		target := box
		for target != nil && target.Node.Drag == nil {
			target = target.Parent
		}
		if target == nil {
			return false
		}
		st := e.dragState(target.Node.ID, target.Node.Drag)
		st.pressed = true
		st.active = false
		st.settling = false
		st.startX, st.startY = x, y
		st.baseX, st.baseY = st.offsetX, st.offsetY
		st.lastX, st.lastY, st.lastT = x, y, e.currentTime()
		st.velX, st.velY = 0, 0
		e.dragCapture = target.Node.ID
		return true
	case "pointermove":
		if e.dragCapture == 0 {
			return false
		}
		st := e.dragStates[e.dragCapture]
		if st == nil || !st.pressed {
			return false
		}
		dx := x - st.startX
		dy := y - st.startY
		sx, sy := e.dragParentScale(e.dragCapture)
		dx /= sx
		dy /= sy
		if !st.active {
			if math.Hypot(dx, dy) < dragThreshold {
				return true
			}
			st.active = true
			e.emitDrag("start", e.dragCapture, st)
		}
		ox, oy := e.dragOffset(st, st.baseX+dx, st.baseY+dy)
		t := e.currentTime()
		if dt := t - st.lastT; dt >= dragMinSampleMS {
			ivx := clampDragSpeed((x - st.lastX) / sx / dt * 1000)
			ivy := clampDragSpeed((y - st.lastY) / sy / dt * 1000)
			if st.config.Axis != "y" {
				st.velX = 0.7*ivx + 0.3*st.velX
			}
			if st.config.Axis != "x" {
				st.velY = 0.7*ivy + 0.3*st.velY
			}
			st.lastX, st.lastY, st.lastT = x, y, t
		} else if dt > 0 {
			// Still advance the sample time so a burst of coalesced moves does
			// not collapse into one huge dx/dt on the next valid sample.
			st.lastX, st.lastY = x, y
		}
		st.offsetX, st.offsetY = ox, oy
		e.emitDrag("move", e.dragCapture, st)
		e.dragPaint = true
		e.notifyChange()
		return true
	case "pointerup", "click":
		if e.dragCapture == 0 {
			return false
		}
		id := e.dragCapture
		e.dragCapture = 0
		st := e.dragStates[id]
		if st == nil {
			return false
		}
		st.pressed = false
		if !st.active {
			return false
		}
		st.active = false
		e.emitDrag("end", id, st)
		tx, ty := e.dragRestTarget(st)
		svx, svy := st.velX, st.velY
		if st.config.Bounce <= 0 && len(st.config.Snap) == 0 {
			svx, svy = 0, 0
		}
		if e.reduceMotion || (tx == st.offsetX && ty == st.offsetY && svx == 0 && svy == 0) {
			st.offsetX, st.offsetY = tx, ty
			st.velX, st.velY = 0, 0
			st.settling = false
			e.emitDrag("settle", id, st)
			e.notifyChange()
			return true
		}
		st.fromX, st.fromY = st.offsetX, st.offsetY
		st.targetX, st.targetY = tx, ty
		st.svX, st.svY = svx, svy
		st.startT = nil
		st.settling = true
		e.requestScrollFrame(id)
		return true
	}
	return false
}

func (e *Engine) advanceDrag(st *dragState, id int, timestamp float64) (bool, bool) {
	if !st.settling {
		return false, false
	}
	if st.startT == nil {
		value := timestamp
		st.startT = &value
	}
	t := (timestamp - *st.startT) / 1000
	omega, zeta := springParams(st.config)
	x, vx := springEval(st.fromX-st.targetX, st.svX, omega, zeta, t)
	y, vy := springEval(st.fromY-st.targetY, st.svY, omega, zeta, t)
	nx, ny := st.targetX+x, st.targetY+y
	changed := nx != st.offsetX || ny != st.offsetY
	st.offsetX, st.offsetY = nx, ny
	if changed {
		e.emitDrag("move", id, st)
		e.dragPaint = true
	}
	if math.Abs(x) < dragRestDelta && math.Abs(vx) < dragRestSpeed && math.Abs(y) < dragRestDelta && math.Abs(vy) < dragRestSpeed {
		st.offsetX, st.offsetY = st.targetX, st.targetY
		st.settling = false
		e.emitDrag("settle", id, st)
		e.dragPaint = true
		return false, true
	}
	return true, changed
}
// dragParentScale accumulates ancestor scales so window-space pointer deltas
// map into the dragged element's axes and stay under the pointer when scaled.
func (e *Engine) dragParentScale(id int) (float64, float64) {
	box := e.FindBox(id)
	if box == nil || box.Parent == nil {
		return 1, 1
	}
	return box.Parent.SX, box.Parent.SY
}

// TakeDragPaint reports whether a drag move awaiting a paint-only repaint is
// pending, clearing the flag.
func (e *Engine) TakeDragPaint() bool {
	value := e.dragPaint
	e.dragPaint = false
	return value
}

// ReposeDrag translates the dragged subtrees of the last built frame without
// re-running layout or text measurement.
func (e *Engine) ReposeDrag() Frame {
	for id, st := range e.dragStates {
		dx := st.offsetX - st.appliedX
		dy := st.offsetY - st.appliedY
		if dx == 0 && dy == 0 {
			continue
		}
		box := findBox(e.lastBoxes, id)
		if box == nil {
			continue
		}
		ids := make(map[int]bool)
		clips := make(map[ClipRect]bool)
		var collect func(*Box)
		collect = func(b *Box) {
			ids[b.Node.ID] = true
			clips[boxClip(b)] = true
			for _, child := range b.Children {
				collect(child)
			}
		}
		collect(box)
		shiftBox(box, dx, dy)
		for index := range e.lastCommands {
			c := &e.lastCommands[index]
			if !ids[c.Owner] {
				continue
			}
			c.X += dx
			c.Y += dy
			if c.Clip != nil && clips[*c.Clip] {
				shifted := *c.Clip
				shifted.X += dx
				shifted.Y += dy
				c.Clip = &shifted
			}
		}
		st.appliedX, st.appliedY = st.offsetX, st.offsetY
	}
	e.boxes = e.lastBoxes
	return Frame{Viewport: e.viewport, Boxes: e.lastBoxes, Commands: e.lastCommands, Caret: e.lastCaret}
}

// DragTo springs a draggable element's offset to a programmatic target, as
// setting the offset point does in mygo.
func (e *Engine) DragTo(id int, x, y float64) {
	st := e.dragState(id, nil)
	if e.reduceMotion {
		st.offsetX, st.offsetY = x, y
		e.notifyChange()
		return
	}
	st.fromX, st.fromY = st.offsetX, st.offsetY
	st.targetX, st.targetY = x, y
	st.svX, st.svY = 0, 0
	st.startT = nil
	st.settling = true
	e.requestScrollFrame(id)
}
