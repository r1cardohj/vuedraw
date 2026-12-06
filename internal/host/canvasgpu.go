package host

import "math"

// Canvas ops the GPU path shader can draw: rect and path fills, clears and
// round-capped round-joined strokes. Text, images and other cap/join
// combinations fall back to the CPU rasterizer.
func canvasGPUEligible(payload *canvasPayload) bool {
	if len(payload.Ops) == 0 {
		return false
	}
	for _, op := range payload.Ops {
		switch op.Op {
		case "fillRect", "clearRect", "fill":
		case "stroke", "strokeRect":
			if op.Cap != "round" || op.Join != "round" {
				return false
			}
		default:
			return false
		}
	}
	return true
}

const (
	canvasModeFill float32 = iota
	canvasModeStroke
	canvasModeClear
)

type canvasGPUOp struct {
	mode  float32
	even  float32
	half  float32
	color [4]float32
	edges []float32
	quad  [12]float32
}

// canvasGPUOps flattens the payload into device-space edge lists and
// bounding quads for the path shader. Coverage, winding and stroke
// distance are evaluated per pixel on the GPU.
func canvasGPUOps(payload *canvasPayload, scale float64) []canvasGPUOp {
	ops := make([]canvasGPUOp, 0, len(payload.Ops))
	for _, op := range payload.Ops {
		t := newCanvasTransform(op.TF, scale)
		var out canvasGPUOp
		clr := canvasColor(op.Color)
		out.color = [4]float32{float32(clr.R) / 255, float32(clr.G) / 255, float32(clr.B) / 255, float32(clr.A) / 255 * float32(op.Alpha)}
		switch op.Op {
		case "fillRect", "clearRect":
			if op.Op == "clearRect" {
				out.mode = canvasModeClear
			}
			out.edges = canvasRectEdges(op.X, op.Y, op.W, op.H, t)
		case "strokeRect":
			out.mode = canvasModeStroke
			out.half = float32(op.LW * t.scale() / 2)
			out.edges = canvasRectEdges(op.X, op.Y, op.W, op.H, t)
		case "fill":
			if op.Rule == "evenodd" {
				out.even = 1
			}
			out.edges = canvasPathEdges(flattenCanvasPath(op.Path, t), false)
		case "stroke":
			out.mode = canvasModeStroke
			out.half = float32(op.LW * t.scale() / 2)
			out.edges = canvasPathEdges(flattenCanvasPath(op.Path, t), true)
		}
		out.quad = canvasEdgesQuad(out.edges, out.half)
		ops = append(ops, out)
	}
	return ops
}

func canvasRectEdges(x, y, w, h float64, t canvasTransform) []float32 {
	p := [4]canvasPoint{t.apply(x, y), t.apply(x+w, y), t.apply(x+w, y+h), t.apply(x, y+h)}
	edges := make([]float32, 0, 16)
	for i := range p {
		a, b := p[i], p[(i+1)%4]
		edges = append(edges, float32(a.x), float32(a.y), float32(b.x), float32(b.y))
	}
	return edges
}

func canvasPathEdges(polys []canvasPoly, open bool) []float32 {
	var edges []float32
	for _, poly := range polys {
		pts := poly.pts
		n := len(pts)
		if poly.closed && !open {
			for i := range pts {
				a, b := pts[i], pts[(i+1)%n]
				edges = append(edges, float32(a.x), float32(a.y), float32(b.x), float32(b.y))
			}
			continue
		}
		for i := 0; i+1 < n; i++ {
			a, b := pts[i], pts[i+1]
			edges = append(edges, float32(a.x), float32(a.y), float32(b.x), float32(b.y))
		}
		if poly.closed && open && n >= 2 {
			a, b := pts[n-1], pts[0]
			edges = append(edges, float32(a.x), float32(a.y), float32(b.x), float32(b.y))
		}
	}
	return edges
}

// canvasEdgesQuad is the device-pixel bounding quad of the edges, padded
// for the shader's one-pixel antialiasing and the stroke's half width.
func canvasEdgesQuad(edges []float32, half float32) [12]float32 {
	minX, minY := float32(math.Inf(1)), float32(math.Inf(1))
	maxX, maxY := float32(math.Inf(-1)), float32(math.Inf(-1))
	for i := 0; i+3 < len(edges); i += 4 {
		for _, k := range [2]int{0, 2} {
			x, y := edges[i+k], edges[i+k+1]
			minX, minY = min(minX, x), min(minY, y)
			maxX, maxY = max(maxX, x), max(maxY, y)
		}
	}
	pad := half + 1
	x0, y0, x1, y1 := minX-pad, minY-pad, maxX+pad, maxY+pad
	return [12]float32{x0, y0, x1, y0, x1, y1, x0, y0, x1, y1, x0, y1}
}
