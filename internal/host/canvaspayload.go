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
		head := []float64{0, op.X, op.Y, op.W, op.H, float64(intern(op.Color)), op.Alpha,
			op.TF[0], op.TF[1], op.TF[2], op.TF[3], op.TF[4], op.TF[5]}
		if head[6] == 0 {
			head[6] = 1
		}
		switch op.Op {
		case "fillRect":
			head[0] = canvasOpFillRect
		case "clearRect":
			head[0] = canvasOpClearRect
		case "strokeRect":
			head[0] = canvasOpStrikeRect
			head = append(head, op.LW, op.ML, testCapCode(op.Cap), testJoinCode(op.Join))
		case "fill":
			head[0] = canvasOpFill
			rule := 0.0
			if op.Rule == "evenodd" {
				rule = 1
			}
			head = append(head, rule)
			head = appendTestPath(head, op.Path)
		case "stroke":
			head[0] = canvasOpStroke
			head = append(head, op.LW, op.ML, testCapCode(op.Cap), testJoinCode(op.Join))
			head = appendTestPath(head, op.Path)
		case "fillText":
			head[0] = canvasOpFillText
			head = append(head, float64(intern(op.Text)), op.FS, testWeight(op.FW))
		case "drawImage":
			head[0] = canvasOpDrawImage
			head = append(head, float64(intern(op.Src)))
		}
		encoded = append(encoded, head)
	}
	return &canvasPayload{W: w, H: h, V: v, S: strings, O: encoded}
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

// canvasOpView reads one op off the flat array, tolerating short arrays
// written by older payloads.
type canvasOpView struct {
	code  int
	x, y  float64
	w, h  float64
	color string
	alpha float64
	tf    [6]float64
	extra []float64
}

func (p *canvasPayload) view(op []float64) canvasOpView {
	at := func(i int) float64 {
		if i < len(op) {
			return op[i]
		}
		return 0
	}
	view := canvasOpView{
		code:  int(at(0)),
		x:     at(1),
		y:     at(2),
		w:     at(3),
		h:     at(4),
		color: p.text(int(at(5))),
		alpha: at(6),
		tf:    [6]float64{at(7), at(8), at(9), at(10), at(11), at(12)},
	}
	if len(op) > 13 {
		view.extra = op[13:]
	}
	if view.alpha == 0 {
		view.alpha = 1
	}
	return view
}

// path decodes the segment list an op carries after its extras, starting
// at index skip.
func (v canvasOpView) path(skip int) []canvasSeg {
	if len(v.extra) <= skip {
		return nil
	}
	rest := v.extra[skip:]
	count := int(rest[0])
	segs := make([]canvasSeg, 0, count)
	i := 1
	for n := 0; n < count && i < len(rest); n++ {
		code := int(rest[i])
		size := 0
		if i+1 < len(rest) {
			size = int(rest[i+1])
		}
		i += 2
		points := make([]float64, 0, size)
		for k := 0; k < size && i < len(rest); k++ {
			points = append(points, rest[i])
			i++
		}
		name := "M"
		switch code {
		case canvasSegLine:
			name = "L"
		case canvasSegCubic:
			name = "C"
		case canvasSegQuad:
			name = "Q"
		case canvasSegArc:
			name = "A"
		case canvasSegClose:
			name = "Z"
		}
		segs = append(segs, canvasSeg{T: name, P: points})
	}
	return segs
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
			X: view.x, Y: view.y, W: view.w, H: view.h,
			Color: view.color, Alpha: view.alpha, TF: view.tf,
		}
		switch view.code {
		case canvasOpFillRect:
			op.Op = "fillRect"
		case canvasOpClearRect:
			op.Op = "clearRect"
		case canvasOpStrikeRect:
			op.Op = "strokeRect"
			op.LW = view.at(0)
			op.ML = view.at(1)
			op.Cap = capName(int(view.at(2)))
			op.Join = joinName(int(view.at(3)))
		case canvasOpFill:
			op.Op = "fill"
			if view.at(0) == 1 {
				op.Rule = "evenodd"
			}
			op.Path = view.path(1)
		case canvasOpStroke:
			op.Op = "stroke"
			op.LW = view.at(0)
			op.ML = view.at(1)
			op.Cap = capName(int(view.at(2)))
			op.Join = joinName(int(view.at(3)))
			op.Path = view.path(4)
		case canvasOpFillText:
			op.Op = "fillText"
			op.Text = p.text(int(view.at(0)))
			op.FS = view.at(1)
			op.FW = view.at(2)
		case canvasOpDrawImage:
			op.Op = "drawImage"
			op.Src = p.text(int(view.at(0)))
		}
		ops = append(ops, op)
	}
	return ops
}

func (v canvasOpView) at(i int) float64 {
	if i < len(v.extra) {
		return v.extra[i]
	}
	return 0
}

// gpuEligible reports whether every op is a rect or path fill, clear or
// round-capped round-joined stroke the path shader draws.
func (p *canvasPayload) gpuEligible() bool {
	if len(p.O) == 0 {
		return false
	}
	for _, raw := range p.O {
		view := p.view(raw)
		switch view.code {
		case canvasOpFillRect, canvasOpClearRect, canvasOpFill:
		case canvasOpStrikeRect, canvasOpStroke:
			if int(view.at(2)) != canvasCapRound || int(view.at(3)) != canvasJoinRound {
				return false
			}
		default:
			return false
		}
	}
	return true
}
