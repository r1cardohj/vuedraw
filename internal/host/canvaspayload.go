package host

import (
	"encoding/json"
	"fmt"
)

// Canvas op codes, shared with packages/components/src/canvas.ts.
const (
	canvasOpFillRect   = 1
	canvasOpStrikeRect = 2
	canvasOpClearRect  = 3
	canvasOpFill       = 4
	canvasOpStroke     = 5
	canvasOpFillText   = 6
	canvasOpDrawImage  = 7
	canvasOpClip       = 8
)

// Path segment codes, shared with packages/components/src/canvas.ts.
const (
	canvasSegMove = iota
	canvasSegLine
	canvasSegCubic
	canvasSegQuad
	canvasSegArc
	canvasSegClose
)

const (
	canvasCapButt = iota
	canvasCapRound
	canvasCapSquare
)

const (
	canvasJoinMiter = iota
	canvasJoinRound
	canvasJoinBevel
)

// canvasPayload is a canvas's recording: a string table and one flat
// number array per op. Decoding it costs no reflection over fields, which
// keeps a redrawn canvas cheap to hand to the host every frame.
type canvasPayload struct {
	W int         `json:"w"`
	H int         `json:"h"`
	V int         `json:"v"`
	S []string    `json:"s"`
	O [][]float64 `json:"o"`
	// Append draws the ops onto what the canvas already holds instead of
	// from a cleared bitmap, so a stroke that grows every frame uploads
	// and rasterizes only its new segments.
	Append bool `json:"a"`
}

func parseCanvasPayload(source string) (*canvasPayload, error) {
	var payload canvasPayload
	if source == "" {
		return nil, fmt.Errorf("empty canvas payload")
	}
	if err := json.Unmarshal([]byte(source), &payload); err != nil {
		return nil, err
	}
	if payload.W <= 0 || payload.H <= 0 {
		return nil, fmt.Errorf("canvas payload with size %dx%d", payload.W, payload.H)
	}
	return &payload, nil
}

// canvasTestPayload builds a payload the way the host decodes one, so
// tests can describe ops as structs.
func canvasTestPayload(w, h, v int, ops ...canvasOp) *canvasPayload {
	strings := []string{}
	intern := func(value string) int {
		if value == "" {
			return -1
		}
		for i, existing := range strings {
			if existing == value {
				return i
			}
		}
		strings = append(strings, value)
		return len(strings) - 1
	}
	encoded := make([][]float64, 0, len(ops))
	for _, op := range ops {
		style := float64(intern(op.Color))
		if op.Gradient != nil {
			style = -2
		}
		head := []float64{0, op.X, op.Y, op.W, op.H, style, op.Alpha,
			op.TF[0], op.TF[1], op.TF[2], op.TF[3], op.TF[4], op.TF[5]}
		if head[6] == 0 {
			head[6] = 1
		}
		switch op.Op {
		case "fillRect":
			head[0] = canvasOpFillRect
			head = appendTestStyle(head, op, intern)
			head = appendTestDecor(head, op)
		case "clearRect":
			head[0] = canvasOpClearRect
			head = appendTestDecor(head, op)
		case "strokeRect":
			head[0] = canvasOpStrikeRect
			head = append(head, op.LW, op.ML, testCapCode(op.Cap), testJoinCode(op.Join))
			head = appendTestStyle(head, op, intern)
			head = appendTestDecor(head, op)
		case "fill":
			head[0] = canvasOpFill
			rule := 0.0
			if op.Rule == "evenodd" {
				rule = 1
			}
			head = append(head, rule)
			head = appendTestPath(head, op.Path)
			head = appendTestStyle(head, op, intern)
			head = appendTestDecor(head, op)
		case "stroke":
			head[0] = canvasOpStroke
			head = append(head, op.LW, op.ML, testCapCode(op.Cap), testJoinCode(op.Join))
			head = appendTestPath(head, op.Path)
			head = appendTestStyle(head, op, intern)
			head = appendTestDecor(head, op)
		case "fillText":
			head[0] = canvasOpFillText
			head = append(head, float64(intern(op.Text)), op.FS, testWeight(op.FW))
			head = appendTestStyle(head, op, intern)
			head = appendTestDecor(head, op)
		case "drawImage":
			head[0] = canvasOpDrawImage
			head = append(head, float64(intern(op.Src)), op.SrcRect[0], op.SrcRect[1], op.SrcRect[2], op.SrcRect[3])
			head = appendTestDecor(head, op)
		case "clip":
			head[0] = canvasOpClip
			rule := 0.0
			if op.Rule == "evenodd" {
				rule = 1
			}
			head = append(head, rule)
			head = appendTestPath(head, op.Path)
			head = appendTestDecor(head, op)
		}
		encoded = append(encoded, head)
	}
	return &canvasPayload{W: w, H: h, V: v, S: strings, O: encoded}
}

// appendTestStyle writes the gradient payload a style index of -2 implies.
func appendTestStyle(out []float64, op canvasOp, intern func(string) int) []float64 {
	if op.Gradient == nil {
		return out
	}
	style := []float64{0, op.Gradient.X0, op.Gradient.Y0, op.Gradient.X1, op.Gradient.Y1}
	if op.Gradient.Radial {
		style = []float64{1, op.Gradient.X0, op.Gradient.Y0, op.Gradient.R0, op.Gradient.X1, op.Gradient.Y1, op.Gradient.R1}
	}
	out = append(out, style...)
	out = append(out, float64(len(op.Gradient.Stops)))
	for _, stop := range op.Gradient.Stops {
		out = append(out, stop.Offset, float64(intern(stop.Color)))
	}
	return out
}

// appendTestDecor writes the dash pattern and clip path every op carries.
func appendTestDecor(out []float64, op canvasOp) []float64 {
	hasClip := 0.0
	if len(op.Clip) > 0 {
		hasClip = 1
	}
	out = append(out, hasClip, float64(len(op.Dash)))
	out = append(out, op.Dash...)
	if hasClip == 1 {
		out = appendTestPath(out, op.Clip)
	}
	return out
}

func testWeight(weight any) float64 {
	switch value := weight.(type) {
	case float64:
		return value
	case int:
		return float64(value)
	default:
		return 400
	}
}

func testCapCode(cap string) float64 {
	switch cap {
	case "round":
		return canvasCapRound
	case "square":
		return canvasCapSquare
	default:
		return canvasCapButt
	}
}

func testJoinCode(join string) float64 {
	switch join {
	case "round":
		return canvasJoinRound
	case "bevel":
		return canvasJoinBevel
	default:
		return canvasJoinMiter
	}
}

func appendTestPath(out []float64, path []canvasSeg) []float64 {
	out = append(out, float64(len(path)))
	for _, seg := range path {
		code := canvasSegMove
		switch seg.T {
		case "L":
			code = canvasSegLine
		case "C":
			code = canvasSegCubic
		case "Q":
			code = canvasSegQuad
		case "A":
			code = canvasSegArc
		case "Z":
			code = canvasSegClose
		}
		out = append(out, float64(code), float64(len(seg.P)))
		out = append(out, seg.P...)
	}
	return out
}

// canvasTestJSON renders a test payload the way the JS side serializes it.
func canvasTestJSON(payload *canvasPayload) string {
	encoded, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

func (p *canvasPayload) text(index int) string {
	if index < 0 || index >= len(p.S) {
		return ""
	}
	return p.S[index]
}

// canvasGradient is a paint that varies across the op's geometry.
type canvasGradient struct {
	Radial                 bool
	X0, Y0, R0, X1, Y1, R1 float64
	Stops                  []canvasGradientStop
}

type canvasGradientStop struct {
	Offset float64
	Color  string
}

// canvasStyle is an op's paint: a flat color or a gradient.
type canvasStyle struct {
	Color    string
	Gradient *canvasGradient
}

// canvasOpView is one decoded op: geometry, paint and the state that
// applied when it was recorded (dashes and the clip path).
type canvasOpView struct {
	Code     int
	X, Y     float64
	W, H     float64
	Style    canvasStyle
	Alpha    float64
	TF       [6]float64
	Rule     string
	LW, ML   float64
	Cap      string
	Join     string
	Path     []canvasSeg
	Text     string
	FontSize float64
	FontWeig float64
	Src      string
	SrcRect  [4]float64
	Dash     []float64
	Clip     []canvasSeg
}

// canvasReader walks a flat op array.
type canvasReader struct {
	p   *canvasPayload
	op  []float64
	pos int
}

func (r *canvasReader) next() float64 {
	if r.pos < len(r.op) {
		value := r.op[r.pos]
		r.pos++
		return value
	}
	r.pos++
	return 0
}

func (r *canvasReader) has() bool { return r.pos < len(r.op) }

func (r *canvasReader) path() []canvasSeg {
	count := int(r.next())
	segs := make([]canvasSeg, 0, count)
	for n := 0; n < count && r.has(); n++ {
		code := int(r.next())
		size := int(r.next())
		points := make([]float64, 0, size)
		for k := 0; k < size; k++ {
			points = append(points, r.next())
		}
		names := [6]string{"M", "L", "C", "Q", "A", "Z"}
		name := "M"
		if code >= 0 && code < len(names) {
			name = names[code]
		}
		segs = append(segs, canvasSeg{T: name, P: points})
	}
	return segs
}

func (p *canvasPayload) styleOf(index float64, r *canvasReader) canvasStyle {
	if index >= 0 {
		return canvasStyle{Color: p.text(int(index))}
	}
	if index > -1.5 {
		return canvasStyle{}
	}
	gradient := &canvasGradient{}
	if r.next() == 1 {
		gradient.Radial = true
		gradient.X0, gradient.Y0, gradient.R0 = r.next(), r.next(), r.next()
		gradient.X1, gradient.Y1, gradient.R1 = r.next(), r.next(), r.next()
	} else {
		gradient.X0, gradient.Y0 = r.next(), r.next()
		gradient.X1, gradient.Y1 = r.next(), r.next()
	}
	count := int(r.next())
	for i := 0; i < count; i++ {
		offset := r.next()
		gradient.Stops = append(gradient.Stops, canvasGradientStop{Offset: offset, Color: p.text(int(r.next()))})
	}
	return canvasStyle{Gradient: gradient}
}

// decor reads the dash pattern and clip path every op carries.
func (r *canvasReader) decor() (dash []float64, clip []canvasSeg) {
	hasClip := r.next() == 1
	count := int(r.next())
	for i := 0; i < count; i++ {
		dash = append(dash, r.next())
	}
	if hasClip {
		clip = r.path()
	}
	return dash, clip
}

func (p *canvasPayload) view(raw []float64) canvasOpView {
	r := &canvasReader{p: p, op: raw}
	view := canvasOpView{
		Code: int(r.next()),
		X:    r.next(),
		Y:    r.next(),
		W:    r.next(),
		H:    r.next(),
	}
	styleIndex := r.next()
	view.Alpha = r.next()
	for i := range view.TF {
		view.TF[i] = r.next()
	}
	// A gradient's geometry follows the header, when the index asks for one.
	view.Style = p.styleOf(styleIndex, r)
	switch view.Code {
	case canvasOpStrikeRect, canvasOpStroke:
		view.LW, view.ML = r.next(), r.next()
		view.Cap, view.Join = capName(int(r.next())), joinName(int(r.next()))
		if view.Code == canvasOpStroke {
			view.Path = r.path()
		}
	case canvasOpFill:
		if r.next() == 1 {
			view.Rule = "evenodd"
		}
		view.Path = r.path()
	case canvasOpClip:
		if r.next() == 1 {
			view.Rule = "evenodd"
		}
		view.Path = r.path()
	case canvasOpFillText:
		view.Text = p.text(int(r.next()))
		view.FontSize, view.FontWeig = r.next(), r.next()
	case canvasOpDrawImage:
		view.Src = p.text(int(r.next()))
		view.SrcRect = [4]float64{r.next(), r.next(), r.next(), r.next()}
	}
	view.Dash, view.Clip = r.decor()
	if view.Alpha == 0 {
		view.Alpha = 1
	}
	return view
}

func capName(code int) string {
	switch code {
	case canvasCapRound:
		return "round"
	case canvasCapSquare:
		return "square"
	default:
		return "butt"
	}
}

func joinName(code int) string {
	switch code {
	case canvasJoinRound:
		return "round"
	case canvasJoinBevel:
		return "bevel"
	default:
		return "miter"
	}
}

// ops expands the payload into the struct form the CPU rasterizer reads.
// The GPU path skips this, reading the flat arrays directly.
func (p *canvasPayload) ops() []canvasOp {
	ops := make([]canvasOp, 0, len(p.O))
	for _, raw := range p.O {
		view := p.view(raw)
		op := canvasOp{
			Op: viewCodeName(view.Code), X: view.X, Y: view.Y, W: view.W, H: view.H,
			Color: view.Style.Color, Gradient: view.Style.Gradient,
			Alpha: view.Alpha, TF: view.TF, Path: view.Path, Rule: view.Rule,
			LW: view.LW, Cap: view.Cap, Join: view.Join, ML: view.ML,
			Text: view.Text, FS: view.FontSize, FW: view.FontWeig,
			Src: view.Src, SrcRect: view.SrcRect, Dash: view.Dash, Clip: view.Clip,
		}
		ops = append(ops, op)
	}
	return ops
}

func viewCodeName(code int) string {
	switch code {
	case canvasOpFillRect:
		return "fillRect"
	case canvasOpStrikeRect:
		return "strokeRect"
	case canvasOpClearRect:
		return "clearRect"
	case canvasOpFill:
		return "fill"
	case canvasOpStroke:
		return "stroke"
	case canvasOpFillText:
		return "fillText"
	case canvasOpDrawImage:
		return "drawImage"
	case canvasOpClip:
		return "clip"
	}
	return ""
}

// gpuEligible reports whether the path shader draws every op: plain fills
// and round-capped round-joined strokes, with no dashes, clip or source
// rectangle, which the CPU rasterizer handles.
func (p *canvasPayload) gpuEligible() bool {
	if len(p.O) == 0 {
		return false
	}
	for _, raw := range p.O {
		view := p.view(raw)
		if view.Style.Gradient != nil || len(view.Dash) > 0 || len(view.Clip) > 0 {
			return false
		}
		switch view.Code {
		case canvasOpFillRect, canvasOpClearRect, canvasOpFill:
		case canvasOpStrikeRect, canvasOpStroke:
			if view.Cap != "round" || view.Join != "round" {
				return false
			}
		default:
			return false
		}
	}
	return true
}
