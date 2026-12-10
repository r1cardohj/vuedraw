package host

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"
	"strconv"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/fixed"
)

// canvasOp is one expanded drawing op, what the CPU rasterizer reads.
type canvasOp struct {
	Op       string
	Gradient *canvasGradient
	SrcRect  [4]float64
	Dash     []float64
	Clip     []canvasSeg
	X        float64
	Y        float64
	W        float64
	H        float64
	Color    string
	Alpha    float64
	TF       [6]float64
	Path     []canvasSeg
	Rule     string
	LW       float64
	Cap      string
	Join     string
	ML       float64
	Text     string
	FS       float64
	FW       any
	Src      string
}

type canvasSeg struct {
	T string
	P []float64
}

type canvasPoint struct{ x, y float64 }

type canvasPoly struct {
	pts    []canvasPoint
	closed bool
}

// canvasTransform maps user-space points to device pixels: the op's affine
// matrix followed by the display scale.
type canvasTransform struct {
	a, b, c, d, e, f float64
}

func newCanvasTransform(tf [6]float64, scale float64) canvasTransform {
	if tf == ([6]float64{}) {
		tf = [6]float64{1, 0, 0, 1, 0, 0}
	}
	return canvasTransform{tf[0] * scale, tf[1] * scale, tf[2] * scale, tf[3] * scale, tf[4] * scale, tf[5] * scale}
}

func (t canvasTransform) apply(x, y float64) canvasPoint {
	return canvasPoint{t.a*x + t.c*y + t.e, t.b*x + t.d*y + t.f}
}

func (t canvasTransform) scale() float64 {
	return math.Sqrt(math.Abs(t.a*t.d - t.b*t.c))
}

func canvasRectPoly(x, y, w, h float64, t canvasTransform) canvasPoly {
	return canvasPoly{pts: []canvasPoint{
		t.apply(x, y), t.apply(x+w, y), t.apply(x+w, y+h), t.apply(x, y+h),
	}, closed: true}
}

// flattenCanvasPath turns recorded segments into device-space polylines,
// subdividing beziers until they lie within half a device pixel of their
// chord and sampling arcs about every 1.5 device pixels.
func flattenCanvasPath(segs []canvasSeg, t canvasTransform) []canvasPoly {
	var polys []canvasPoly
	var pts []canvasPoint
	var current, start canvasPoint
	hasCurrent := false
	flush := func(closed bool) {
		if len(pts) >= 2 {
			polys = append(polys, canvasPoly{pts: pts, closed: closed})
		}
		pts = nil
	}
	appendPoint := func(p canvasPoint) {
		if !hasCurrent {
			pts = append(pts, p)
			current = p
			start = p
			hasCurrent = true
			return
		}
		pts = append(pts, p)
		current = p
	}
	tol := 0.5
	var cubic func(p0, p1, p2, p3 canvasPoint, depth int)
	cubic = func(p0, p1, p2, p3 canvasPoint, depth int) {
		if depth >= 24 || canvasFlatEnough(p0, p1, p2, p3, tol) {
			appendPoint(p3)
			return
		}
		m01 := canvasMid(p0, p1)
		m12 := canvasMid(p1, p2)
		m23 := canvasMid(p2, p3)
		m012 := canvasMid(m01, m12)
		m123 := canvasMid(m12, m23)
		mid := canvasMid(m012, m123)
		cubic(p0, m01, m012, mid, depth+1)
		cubic(mid, m123, m23, p3, depth+1)
	}
	for _, seg := range segs {
		p := seg.P
		switch seg.T {
		case "M":
			if len(p) >= 2 {
				flush(false)
				hasCurrent = false
				appendPoint(t.apply(p[0], p[1]))
				start = current
			}
		case "L":
			if len(p) >= 2 {
				appendPoint(t.apply(p[0], p[1]))
			}
		case "C":
			if len(p) >= 6 && hasCurrent {
				cubic(current, t.apply(p[0], p[1]), t.apply(p[2], p[3]), t.apply(p[4], p[5]), 0)
			}
		case "Q":
			if len(p) >= 4 && hasCurrent {
				c0 := current
				c1 := t.apply(p[0], p[1])
				end := t.apply(p[2], p[3])
				// A quadratic is a cubic with control points at 1/3 and 2/3.
				cp1 := canvasPoint{c0.x + 2*(c1.x-c0.x)/3, c0.y + 2*(c1.y-c0.y)/3}
				cp2 := canvasPoint{end.x + 2*(c1.x-end.x)/3, end.y + 2*(c1.y-end.y)/3}
				cubic(c0, cp1, cp2, end, 0)
			}
		case "A":
			if len(p) >= 6 && p[2] > 0 {
				cx, cy, r, a0, a1 := p[0], p[1], p[2], p[3], p[4]
				ccw := p[5] != 0
				twoPi := 2 * math.Pi
				sweep := a1 - a0
				if ccw {
					if sweep > 0 {
						sweep -= twoPi * math.Ceil(sweep/twoPi)
					}
					if sweep < -twoPi {
						sweep = -twoPi
					}
				} else {
					if sweep < 0 {
						sweep += twoPi * math.Ceil(-sweep/twoPi)
					}
					if sweep > twoPi {
						sweep = twoPi
					}
				}
				if sweep != 0 {
					steps := int(math.Ceil(math.Abs(sweep) * r * t.scale() / 1.5))
					steps = max(4, min(1024, steps))
					for i := 1; i <= steps; i++ {
						angle := a0 + sweep*float64(i)/float64(steps)
						appendPoint(t.apply(cx+r*math.Cos(angle), cy+r*math.Sin(angle)))
					}
				}
			}
		case "Z":
			if hasCurrent {
				if len(pts) >= 2 {
					pts = append(pts, start)
				}
				flush(true)
				current = start
				hasCurrent = true
				pts = []canvasPoint{start}
			}
		}
	}
	flush(false)
	return polys
}

func canvasMid(a, b canvasPoint) canvasPoint {
	return canvasPoint{(a.x + b.x) / 2, (a.y + b.y) / 2}
}

func canvasFlatEnough(p0, p1, p2, p3 canvasPoint, tol float64) bool {
	return canvasPointLineDistance(p1, p0, p3) <= tol && canvasPointLineDistance(p2, p0, p3) <= tol
}

func canvasPointLineDistance(p, a, b canvasPoint) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	length := math.Hypot(dx, dy)
	if length == 0 {
		return math.Hypot(p.x-a.x, p.y-a.y)
	}
	return math.Abs(dy*p.x-dx*p.y+b.x*a.y-b.y*a.x) / length
}

type canvasCrossing struct {
	x   float64
	dir int
}

// canvasRowSpans returns the inside spans of the polygons at scanline sy,
// by the nonzero or evenodd fill rule.
func canvasRowSpans(polys []canvasPoly, sy float64, evenOdd bool, crossings *[]canvasCrossing) [][2]float64 {
	list := (*crossings)[:0]
	for _, poly := range polys {
		pts := poly.pts
		for i := range pts {
			a := pts[i]
			b := pts[(i+1)%len(pts)]
			if !poly.closed && i == len(pts)-1 {
				break
			}
			if (a.y <= sy && b.y > sy) || (b.y <= sy && a.y > sy) {
				x := a.x + (sy-a.y)/(b.y-a.y)*(b.x-a.x)
				dir := 1
				if b.y < a.y {
					dir = -1
				}
				list = append(list, canvasCrossing{x: x, dir: dir})
			}
		}
	}
	*crossings = list
	if len(list) < 2 {
		return nil
	}
	sort.Slice(list, func(i, j int) bool { return list[i].x < list[j].x })
	var spans [][2]float64
	winding := 0
	count := 0
	start := 0.0
	inside := false
	for _, c := range list {
		wasInside := inside
		winding += c.dir
		count++
		if evenOdd {
			inside = count%2 == 1
		} else {
			inside = winding != 0
		}
		if inside && !wasInside {
			start = c.x
		} else if !inside && wasInside {
			if c.x > start {
				spans = append(spans, [2]float64{start, c.x})
			}
		}
	}
	return spans
}

// rasterizeCanvasPolys emits antialiased coverage for the filled polygons:
// exact horizontal coverage with two vertical samples per pixel row. Only
// the polygons' bounding box is scanned, with scratch buffers reused.
func rasterizeCanvasPolys(polys []canvasPoly, evenOdd bool, width, height int, s *canvasScratch, emit func(x, y int, cov float64)) {
	if len(polys) == 0 {
		return
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, poly := range polys {
		for _, p := range poly.pts {
			minX, minY = math.Min(minX, p.x), math.Min(minY, p.y)
			maxX, maxY = math.Max(maxX, p.x), math.Max(maxY, p.y)
		}
	}
	y0 := max(0, int(math.Floor(minY)))
	y1 := min(height-1, int(math.Ceil(maxY)))
	x0 := max(0, int(math.Floor(minX)))
	x1 := min(width-1, int(math.Ceil(maxX)))
	if x1 < x0 || y1 < y0 {
		return
	}
	coverage := s.coverage[:x1-x0+1]
	for y := y0; y <= y1; y++ {
		clear(coverage)
		for _, sample := range [2]float64{float64(y) + 0.25, float64(y) + 0.75} {
			for _, span := range canvasRowSpans(polys, sample, evenOdd, &s.crossings) {
				lo := max(x0, int(math.Floor(span[0])))
				hi := min(x1, int(math.Ceil(span[1]))-1)
				if lo > hi {
					continue
				}
				if lo == hi {
					overlap := math.Min(span[1], float64(lo+1)) - math.Max(span[0], float64(lo))
					if overlap > 0 {
						coverage[lo-x0] += overlap * 0.5
					}
					continue
				}
				if span[0] > float64(lo) {
					coverage[lo-x0] += (float64(lo+1) - span[0]) * 0.5
				} else {
					coverage[lo-x0] += 0.5
				}
				for x := lo + 1; x < hi; x++ {
					coverage[x-x0] += 0.5
				}
				if span[1] < float64(hi+1) {
					coverage[hi-x0] += (span[1] - float64(hi)) * 0.5
				} else {
					coverage[hi-x0] += 0.5
				}
			}
		}
		for x := x0; x <= x1; x++ {
			if cov := coverage[x-x0]; cov > 0 {
				emit(x, y, min(1, cov))
			}
		}
	}
}

// rasterizeCanvasDisk emits antialiased coverage of a filled circle.
func rasterizeCanvasDisk(cx, cy, r float64, width, height int, s *canvasScratch, emit func(x, y int, cov float64)) {
	if r <= 0 {
		return
	}
	y0 := max(0, int(math.Floor(cy-r)))
	y1 := min(height-1, int(math.Ceil(cy+r)))
	x0 := max(0, int(math.Floor(cx-r)))
	x1 := min(width-1, int(math.Ceil(cx+r)))
	if x1 < x0 || y1 < y0 {
		return
	}
	row := s.diskRow[:x1-x0+1]
	for y := y0; y <= y1; y++ {
		clear(row)
		for _, sample := range [2]float64{float64(y) + 0.25, float64(y) + 0.75} {
			dy := sample - cy
			if math.Abs(dy) >= r {
				continue
			}
			dx := math.Sqrt(r*r - dy*dy)
			lo := max(x0, int(math.Floor(cx-dx)))
			hi := min(x1, int(math.Ceil(cx+dx))-1)
			if lo > hi {
				continue
			}
			if lo == hi {
				overlap := math.Min(cx+dx, float64(lo+1)) - math.Max(cx-dx, float64(lo))
				if overlap > 0 {
					row[lo-x0] += overlap * 0.5
				}
				continue
			}
			if cx-dx > float64(lo) {
				row[lo-x0] += (float64(lo+1) - (cx - dx)) * 0.5
			} else {
				row[lo-x0] += 0.5
			}
			for x := lo + 1; x < hi; x++ {
				row[x-x0] += 0.5
			}
			if cx+dx < float64(hi+1) {
				row[hi-x0] += (cx + dx - float64(hi)) * 0.5
			} else {
				row[hi-x0] += 0.5
			}
		}
		for x := x0; x <= x1; x++ {
			if cov := row[x-x0]; cov > 0 {
				emit(x, y, min(1, cov))
			}
		}
	}
}

type canvasScratch struct {
	coverage  []float64
	crossings []canvasCrossing
	diskRow   []float64
}

func (s *canvasScratch) grow(width int) {
	if len(s.coverage) < width {
		s.coverage = make([]float64, width)
		s.diskRow = make([]float64, width)
	}
}

// paintCanvas blends one pixel of an op, honouring its gradient and clip.
func paintCanvas(target *image.RGBA, op canvasOp, clr color.NRGBA, t canvasTransform, clip []canvasPoly, s *canvasScratch, alpha, cov float64, x, y int) {
	if cov <= 0 || !insideCanvasClip(clip, x, y, s) {
		return
	}
	canvasBlend(target, x, y, canvasPaintAt(op, clr, t, x, y), alpha*cov)
}

// canvasPaintAt returns the color an op paints at a device pixel: its flat
// color, or its gradient's color there.
func canvasPaintAt(op canvasOp, clr color.NRGBA, t canvasTransform, x, y int) color.NRGBA {
	if op.Gradient == nil {
		return clr
	}
	return canvasGradientAt(op.Gradient, t, float64(x)+0.5, float64(y)+0.5)
}

// canvasGradientAt samples a gradient at a device pixel of the op's space.
func canvasGradientAt(g *canvasGradient, t canvasTransform, px, py float64) color.NRGBA {
	// Device pixel back to user space.
	det := t.a*t.d - t.b*t.c
	if math.Abs(det) < 1e-12 {
		return color.NRGBA{}
	}
	dx, dy := px-t.e, py-t.f
	ux := (t.d*dx - t.c*dy) / det
	uy := (-t.b*dx + t.a*dy) / det
	var fraction float64
	if g.Radial {
		start := math.Hypot(ux-g.X0, uy-g.Y0) - g.R0
		end := math.Hypot(ux-g.X1, uy-g.Y1) - g.R1
		if end == start {
			fraction = 0
		} else {
			fraction = start / (start - end)
		}
	} else {
		dx, dy := g.X1-g.X0, g.Y1-g.Y0
		length := dx*dx + dy*dy
		if length == 0 {
			return canvasColor(g.Stops[0].Color)
		}
		fraction = ((ux-g.X0)*dx + (uy-g.Y0)*dy) / length
	}
	return canvasGradientColor(g.Stops, fraction)
}

// canvasGradientColor mixes a gradient's stops at a fraction it clamps.
func canvasGradientColor(stops []canvasGradientStop, fraction float64) color.NRGBA {
	if len(stops) == 0 {
		return color.NRGBA{}
	}
	fraction = min(1, max(0, fraction))
	first := stops[0]
	if fraction <= first.Offset {
		return canvasColor(first.Color)
	}
	for i := 1; i < len(stops); i++ {
		next := stops[i]
		if fraction > next.Offset {
			first = next
			continue
		}
		span := next.Offset - first.Offset
		mix := 0.0
		if span > 0 {
			mix = (fraction - first.Offset) / span
		}
		return canvasMix(canvasColor(first.Color), canvasColor(next.Color), mix)
	}
	return canvasColor(stops[len(stops)-1].Color)
}

// canvasDashPattern scales a dash pattern to device pixels, dropping an
// unusable one.
func canvasDashPattern(dash []float64, scale float64) []float64 {
	if len(dash) < 2 {
		return nil
	}
	out := make([]float64, len(dash))
	total := 0.0
	for i, value := range dash {
		out[i] = math.Abs(value) * scale
		total += out[i]
	}
	if total <= 0 {
		return nil
	}
	return out
}

// dashRuns splits a segment into the visible runs of a dash pattern,
// starting at the segment's beginning.
func dashRuns(a, b canvasPoint, pattern []float64) [][2]canvasPoint {
	dx, dy := b.x-a.x, b.y-a.y
	length := math.Hypot(dx, dy)
	if length == 0 {
		return nil
	}
	ux, uy := dx/length, dy/length
	var runs [][2]canvasPoint
	at := 0.0
	index := 0
	visible := true
	for at < length {
		step := pattern[index%len(pattern)]
		if step <= 0 {
			index++
			visible = !visible
			continue
		}
		end := math.Min(length, at+step)
		if visible {
			runs = append(runs, [2]canvasPoint{
				{a.x + ux*at, a.y + uy*at},
				{a.x + ux*end, a.y + uy*end},
			})
		}
		at = end
		index++
		visible = !visible
	}
	return runs
}

func canvasMix(from, to color.NRGBA, mix float64) color.NRGBA {
	blend := func(a, b uint8) uint8 {
		return uint8(float64(a) + (float64(b)-float64(a))*mix + 0.5)
	}
	return color.NRGBA{R: blend(from.R, to.R), G: blend(from.G, to.G), B: blend(from.B, to.B), A: blend(from.A, to.A)}
}

// canvasClipOf flattens an op's clip path into device-space polygons.
func canvasClipOf(op canvasOp, t canvasTransform) []canvasPoly {
	if len(op.Clip) == 0 {
		return nil
	}
	return flattenCanvasPath(op.Clip, t)
}

// insideCanvasClip reports whether a device pixel is inside the clip.
func insideCanvasClip(clip []canvasPoly, x, y int, s *canvasScratch) bool {
	if len(clip) == 0 {
		return true
	}
	crossings := s.crossings[:0]
	for _, poly := range clip {
		pts := poly.pts
		for i := range pts {
			a := pts[i]
			b := pts[(i+1)%len(pts)]
			if !poly.closed && i == len(pts)-1 {
				break
			}
			if (a.y <= float64(y) && b.y > float64(y)) || (b.y <= float64(y) && a.y > float64(y)) {
				crossingX := a.x + (float64(y)-a.y)/(b.y-a.y)*(b.x-a.x)
				dir := 1
				if b.y < a.y {
					dir = -1
				}
				crossings = append(crossings, canvasCrossing{x: crossingX, dir: dir})
			}
		}
	}
	s.crossings = crossings
	winding := 0
	for _, c := range crossings {
		if c.x > float64(x) {
			winding += c.dir
		}
	}
	return winding != 0
}

func canvasBlend(target *image.RGBA, x, y int, clr color.NRGBA, alpha float64) {
	if alpha <= 0 {
		return
	}
	i := y*target.Stride + x*4
	if alpha >= 1 && clr.A == 255 {
		target.Pix[i] = clr.R
		target.Pix[i+1] = clr.G
		target.Pix[i+2] = clr.B
		target.Pix[i+3] = 255
		return
	}
	a := float64(clr.A) / 255 * alpha
	if a <= 0 {
		return
	}
	keep := 1 - a
	target.Pix[i] = uint8(min(255, float64(clr.R)*a+float64(target.Pix[i])*keep))
	target.Pix[i+1] = uint8(min(255, float64(clr.G)*a+float64(target.Pix[i+1])*keep))
	target.Pix[i+2] = uint8(min(255, float64(clr.B)*a+float64(target.Pix[i+2])*keep))
	target.Pix[i+3] = uint8(min(255, a*255+float64(target.Pix[i+3])*keep))
}

func canvasErase(target *image.RGBA, x, y int, cov float64) {
	i := y*target.Stride + x*4
	keep := 1 - cov
	target.Pix[i] = uint8(float64(target.Pix[i]) * keep)
	target.Pix[i+1] = uint8(float64(target.Pix[i+1]) * keep)
	target.Pix[i+2] = uint8(float64(target.Pix[i+2]) * keep)
	target.Pix[i+3] = uint8(float64(target.Pix[i+3]) * keep)
}

// strokeCanvasPolys accumulates stroke coverage into a mask, then composites
// it once so overlapping segments, caps and joins do not double-blend. Only
// the mask's dirty rectangle is cleared and composited; it is returned for
// the next stroke to clear.
func strokeCanvasPolys(target *image.RGBA, polys []canvasPoly, t canvasTransform, op canvasOp, mask []byte, prevDirty image.Rectangle, s *canvasScratch) image.Rectangle {
	width, height := target.Bounds().Dx(), target.Bounds().Dy()
	for y := prevDirty.Min.Y; y < prevDirty.Max.Y; y++ {
		row := mask[y*width:][:width]
		clear(row[prevDirty.Min.X:prevDirty.Max.X])
	}
	dirty := image.Rectangle{}
	mark := func(x, y int, cov float64) {
		i := y*width + x
		if v := byte(cov * 255); v > mask[i] {
			mask[i] = v
		}
		if dirty.Empty() {
			dirty = image.Rect(x, y, x+1, y+1)
		} else {
			dirty = dirty.Union(image.Rect(x, y, x+1, y+1))
		}
	}
	half := op.LW * t.scale() / 2
	if half <= 0 {
		return dirty
	}
	miterLimit := op.ML
	if miterLimit <= 0 {
		miterLimit = 10
	}
	addPoly := func(pts []canvasPoint) {
		if len(pts) < 3 {
			return
		}
		rasterizeCanvasPolys([]canvasPoly{{pts: pts, closed: true}}, false, width, height, s, mark)
	}
	addDisk := func(p canvasPoint) {
		rasterizeCanvasDisk(p.x, p.y, half, width, height, s, mark)
	}
	dash := canvasDashPattern(op.Dash, t.scale())
	var drawRun func(a, b canvasPoint)
	segment := func(a, b canvasPoint) {
		if len(dash) > 0 {
			for _, run := range dashRuns(a, b, dash) {
				drawRun(run[0], run[1])
			}
			return
		}
		drawRun(a, b)
	}
	drawRun = func(a, b canvasPoint) {
		dx, dy := b.x-a.x, b.y-a.y
		length := math.Hypot(dx, dy)
		if length == 0 {
			return
		}
		ux, uy := dx/length, dy/length
		nx, ny := -uy*half, ux*half
		if op.Cap == "square" {
			a = canvasPoint{a.x - ux*half, a.y - uy*half}
			b = canvasPoint{b.x + ux*half, b.y + uy*half}
		}
		addPoly([]canvasPoint{
			{a.x + nx, a.y + ny}, {b.x + nx, b.y + ny},
			{b.x - nx, b.y - ny}, {a.x - nx, a.y - ny},
		})
		if op.Cap == "round" {
			addDisk(a)
			addDisk(b)
		}
	}
	join := func(prev, v, next canvasPoint) {
		d1x, d1y := v.x-prev.x, v.y-prev.y
		d2x, d2y := next.x-v.x, next.y-v.y
		l1, l2 := math.Hypot(d1x, d1y), math.Hypot(d2x, d2y)
		if l1 == 0 || l2 == 0 {
			return
		}
		n1x, n1y := -d1y/l1*half, d1x/l1*half
		n2x, n2y := -d2y/l2*half, d2x/l2*half
		if op.Join == "round" {
			// Round caps already disk every segment end, covering the joint.
			if op.Cap != "round" {
				addDisk(v)
			}
			return
		}
		cross := d1x*d2y - d1y*d2x
		if math.Abs(cross) < 1e-9 {
			return
		}
		// Bevel triangles on both sides of the joint.
		side := 1.0
		if cross < 0 {
			side = -1
		}
		addPoly([]canvasPoint{v, {v.x + n1x*side, v.y + n1y*side}, {v.x + n2x*side, v.y + n2y*side}})
		addPoly([]canvasPoint{v, {v.x - n1x*side, v.y - n1y*side}, {v.x - n2x*side, v.y - n2y*side}})
		if op.Join != "miter" {
			return
		}
		mx, my := n1x+n2x, n1y+n2y
		ml := math.Hypot(mx, my)
		if ml < 1e-9 {
			return
		}
		mx, my = mx/ml, my/ml
		cosHalf := mx*n1x/half + my*n1y/half
		if cosHalf <= 1e-6 {
			return
		}
		miterLength := half / cosHalf
		if miterLength > miterLimit*half {
			return
		}
		addPoly([]canvasPoint{v, {v.x + n1x, v.y + n1y}, {v.x + mx*miterLength, v.y + my*miterLength}, {v.x + n2x, v.y + n2y}})
		addPoly([]canvasPoint{v, {v.x - n1x, v.y - n1y}, {v.x - mx*miterLength, v.y - my*miterLength}, {v.x - n2x, v.y - n2y}})
	}
	for _, poly := range polys {
		pts := poly.pts
		if len(pts) < 2 {
			continue
		}
		for i := 0; i+1 < len(pts); i++ {
			segment(pts[i], pts[i+1])
		}
		if poly.closed {
			segment(pts[len(pts)-1], pts[0])
		}
		for i := 1; i+1 < len(pts); i++ {
			join(pts[i-1], pts[i], pts[i+1])
		}
		if poly.closed && len(pts) >= 3 {
			join(pts[len(pts)-2], pts[len(pts)-1], pts[0])
			join(pts[len(pts)-1], pts[0], pts[1])
		}
	}
	clr := canvasColor(op.Color)
	clip := canvasClipOf(op, t)
	for y := dirty.Min.Y; y < dirty.Max.Y; y++ {
		for x := dirty.Min.X; x < dirty.Max.X; x++ {
			if v := mask[y*width+x]; v > 0 {
				paintCanvas(target, op, clr, t, clip, s, op.Alpha, float64(v)/255, x, y)
			}
		}
	}
	return dirty
}

var canvasNamedColors = map[string]color.NRGBA{
	"transparent": {},
	"black":       {A: 255},
	"white":       {R: 255, G: 255, B: 255, A: 255},
	"red":         {R: 255, A: 255},
	"green":       {G: 128, A: 255},
	"blue":        {B: 255, A: 255},
	"yellow":      {R: 255, G: 255, A: 255},
	"cyan":        {G: 255, B: 255, A: 255},
	"magenta":     {R: 255, B: 255, A: 255},
	"orange":      {R: 255, G: 165, A: 255},
	"purple":      {R: 128, B: 128, A: 255},
	"pink":        {R: 255, G: 192, B: 203, A: 255},
	"gray":        {R: 128, G: 128, B: 128, A: 255},
	"grey":        {R: 128, G: 128, B: 128, A: 255},
}

func canvasColor(value string) color.NRGBA {
	value = strings.TrimSpace(value)
	if clr, ok := canvasNamedColors[strings.ToLower(value)]; ok {
		return clr
	}
	if strings.HasPrefix(value, "rgb(") || strings.HasPrefix(value, "rgba(") {
		open := strings.IndexByte(value, '(')
		end := strings.IndexByte(value, ')')
		if open >= 0 && end > open {
			fields := strings.Split(value[open+1:end], ",")
			var nums [4]float64
			nums[3] = 1
			for i := 0; i < len(fields) && i < 4; i++ {
				field := strings.TrimSpace(fields[i])
				if strings.HasSuffix(field, "%") {
					parsed, err := strconv.ParseFloat(strings.TrimSuffix(field, "%"), 64)
					if err == nil {
						nums[i] = parsed * 255 / 100
					}
				} else {
					parsed, _ := strconv.ParseFloat(field, 64)
					nums[i] = parsed
				}
			}
			return color.NRGBA{
				R: uint8(max(0, min(255, math.Round(nums[0])))),
				G: uint8(max(0, min(255, math.Round(nums[1])))),
				B: uint8(max(0, min(255, math.Round(nums[2])))),
				A: uint8(max(0, min(255, math.Round(nums[3]*255)))),
			}
		}
	}
	return parseColor(value)
}

// rasterizeCanvas paints a recorded command list into a transparent bitmap
// at the display scale.
func (r *renderer) rasterizeCanvas(payload *canvasPayload, scale float64) *image.RGBA {
	return r.rasterizeCanvasOps(payload.W, payload.H, payload.ops(), scale)
}

// rasterizeCanvasOnto draws the payload's ops over what target holds.
func (r *renderer) rasterizeCanvasOnto(target *image.RGBA, payload *canvasPayload) {
	r.drawCanvasOps(target, payload.ops(), r.scale)
}

func (r *renderer) rasterizeCanvasOps(widthPx, heightPx int, payloadOps []canvasOp, scale float64) *image.RGBA {
	width := max(1, int(math.Ceil(float64(widthPx)*scale)))
	height := max(1, int(math.Ceil(float64(heightPx)*scale)))
	target := image.NewRGBA(image.Rect(0, 0, width, height))
	r.drawCanvasOps(target, payloadOps, scale)
	return target
}

func (r *renderer) drawCanvasOps(target *image.RGBA, payloadOps []canvasOp, scale float64) {
	width := target.Bounds().Dx()
	height := target.Bounds().Dy()
	r.scratch.grow(width)
	if len(r.canvasMask) < width*height {
		r.canvasMask = make([]byte, width*height)
	}
	mask := r.canvasMask[:width*height]
	clear(mask)
	strokeDirty := image.Rectangle{}
	for _, op := range payloadOps {
		t := newCanvasTransform(op.TF, scale)
		switch op.Op {
		case "fillRect":
			if t.b == 0 && t.c == 0 && op.Gradient == nil && len(op.Clip) == 0 {
				r.canvasAxisRect(target, op, t, false)
				continue
			}
			clr := canvasColor(op.Color)
			poly := canvasRectPoly(op.X, op.Y, op.W, op.H, t)
			clip := canvasClipOf(op, t)
			rasterizeCanvasPolys([]canvasPoly{poly}, false, width, height, &r.scratch, func(x, y int, cov float64) {
				paintCanvas(target, op, clr, t, clip, &r.scratch, op.Alpha, cov, x, y)
			})
		case "clearRect":
			if t.b == 0 && t.c == 0 && len(op.Clip) == 0 {
				r.canvasAxisRect(target, op, t, true)
				continue
			}
			poly := canvasRectPoly(op.X, op.Y, op.W, op.H, t)
			rasterizeCanvasPolys([]canvasPoly{poly}, false, width, height, &r.scratch, func(x, y int, cov float64) {
				canvasErase(target, x, y, cov)
			})
		case "strokeRect":
			poly := canvasRectPoly(op.X, op.Y, op.W, op.H, t)
			strokeDirty = strokeCanvasPolys(target, []canvasPoly{poly}, t, op, mask, strokeDirty, &r.scratch)
		case "fill":
			polys := flattenCanvasPath(op.Path, t)
			clr := canvasColor(op.Color)
			clip := canvasClipOf(op, t)
			rasterizeCanvasPolys(polys, op.Rule == "evenodd", width, height, &r.scratch, func(x, y int, cov float64) {
				paintCanvas(target, op, clr, t, clip, &r.scratch, op.Alpha, cov, x, y)
			})
		case "stroke":
			polys := flattenCanvasPath(op.Path, t)
			strokeDirty = strokeCanvasPolys(target, polys, t, op, mask, strokeDirty, &r.scratch)
		case "fillText":
			r.canvasText(target, op, t)
		case "drawImage":
			r.canvasImage(target, op, t)
		case "clip":
			// Clip paths apply to the ops that follow, which carry them.
		}
	}
}

// canvasAxisRect fills or clears an axis-aligned rectangle directly,
// without the scanline path.
func (r *renderer) canvasAxisRect(target *image.RGBA, op canvasOp, t canvasTransform, erase bool) {
	x0, x1 := t.a*op.X+t.e, t.a*(op.X+op.W)+t.e
	y0, y1 := t.d*op.Y+t.f, t.d*(op.Y+op.H)+t.f
	if x1 < x0 {
		x0, x1 = x1, x0
	}
	if y1 < y0 {
		y0, y1 = y1, y0
	}
	width, height := target.Bounds().Dx(), target.Bounds().Dy()
	ix0, ix1 := max(0, int(math.Floor(x0))), min(width-1, int(math.Ceil(x1))-1)
	iy0, iy1 := max(0, int(math.Floor(y0))), min(height-1, int(math.Ceil(y1))-1)
	clr := canvasColor(op.Color)
	for y := iy0; y <= iy1; y++ {
		covY := math.Min(y1, float64(y+1)) - math.Max(y0, float64(y))
		if covY <= 0 {
			continue
		}
		for x := ix0; x <= ix1; x++ {
			covX := math.Min(x1, float64(x+1)) - math.Max(x0, float64(x))
			if covX <= 0 {
				continue
			}
			cov := covX * covY
			if erase {
				canvasErase(target, x, y, cov)
			} else {
				canvasBlend(target, x, y, clr, op.Alpha*cov)
			}
		}
	}
}

func (r *renderer) canvasText(target *image.RGBA, op canvasOp, t canvasTransform) {
	pos := t.apply(op.X, op.Y)
	size := op.FS * t.scale()
	if size <= 0 {
		return
	}
	clr := canvasColor(op.Color)
	clr.A = uint8(float64(clr.A) * max(0, min(1, op.Alpha)))
	runs := r.textRuns(op.Text, size, op.FW)
	dot := fixed.Point26_6{
		X: fixed.Int26_6(math.Round(pos.x * 64)),
		Y: fixed.Int26_6(math.Round(pos.y * 64)),
	}
	drawRuns(target, image.NewUniform(clr), runs, dot)
}

func (r *renderer) canvasImage(target *image.RGBA, op canvasOp, t canvasTransform) {
	img, ok := cachedImage(op.Src)
	if !ok {
		return
	}
	pos := t.apply(op.X, op.Y)
	factor := t.scale()
	w := int(math.Round(op.W * factor))
	h := int(math.Round(op.H * factor))
	if w <= 0 || h <= 0 {
		return
	}
	source := img.Bounds()
	if op.SrcRect[2] > 0 && op.SrcRect[3] > 0 {
		x0 := source.Min.X + int(math.Round(op.SrcRect[0]))
		y0 := source.Min.Y + int(math.Round(op.SrcRect[1]))
		source = image.Rect(x0, y0, x0+int(math.Round(op.SrcRect[2])), y0+int(math.Round(op.SrcRect[3]))).Intersect(source)
		if source.Empty() {
			return
		}
	}
	scaled := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.ApproxBiLinear.Scale(scaled, scaled.Bounds(), img, source, xdraw.Src, nil)
	if alpha := max(0, min(1, op.Alpha)); alpha < 1 {
		for index := range scaled.Pix {
			scaled.Pix[index] = uint8(float64(scaled.Pix[index]) * alpha)
		}
	}
	draw.Draw(target, image.Rect(int(math.Round(pos.x)), int(math.Round(pos.y)), int(math.Round(pos.x))+w, int(math.Round(pos.y))+h), scaled, image.Point{}, draw.Over)
}

// prepareCanvases rasterizes canvas commands into the image cache and
// rewrites them as image commands, evicting each node's previous version.
// Payloads the GPU draws stay as they are. When presentCanvasOps is set
// (js/wasm), the recording stays on the command for the browser presenter.
func (r *renderer) prepareCanvases(commands []renderCommand) {
	r.prepareIcons(commands)
	seen := make(map[int]bool)
	for index := range commands {
		command := &commands[index]
		if command.Kind != "canvas" {
			continue
		}
		seen[command.Owner] = true
		payload := r.canvasPayload(command.Owner, command.Canvas)
		if payload == nil {
			command.Kind = ""
			continue
		}
		if r.presentCanvasOps {
			continue
		}
		if r.canvasGPU && payload.gpuEligible() {
			continue
		}
		src := r.rasterizeCanvasCommand(command.Owner, payload)
		if src == "" {
			command.Kind = ""
			continue
		}
		command.Kind = "image"
		command.Src = src
		command.Canvas = ""
	}
	if r.presentCanvasOps {
		return
	}
	for owner := range r.canvasKeys {
		if !seen[owner] {
			r.dropCanvas(fmt.Sprintf("canvas:%d", owner))
			delete(r.canvasKeys, owner)
		}
	}
}

// canvasPayload decodes a canvas command's payload, reusing the previous
// decode while the recording is unchanged: a still canvas then costs a
// string compare instead of a parse every frame.
func (r *renderer) canvasPayload(owner int, source string) *canvasPayload {
	if cached, ok := r.canvasParsed[owner]; ok && r.canvasSource[owner] == source {
		return cached
	}
	payload, err := parseCanvasPayload(source)
	if err != nil {
		delete(r.canvasParsed, owner)
		delete(r.canvasSource, owner)
		return nil
	}
	r.canvasParsed[owner] = payload
	r.canvasSource[owner] = source
	return payload
}

func (r *renderer) rasterizeCanvasCommand(owner int, payload *canvasPayload) string {
	key := fmt.Sprintf("canvas:%d", owner)
	if r.canvasKeys[owner] == payload.V {
		if _, ok := cachedImage(key); ok {
			return key
		}
	}
	img := r.rasterizeCanvas(payload, r.scale)
	if payload.Append {
		if base, ok := cachedImage(key); ok && base.Bounds() == img.Bounds() {
			draw.Draw(img, img.Bounds(), base, base.Bounds().Min, draw.Src)
			r.rasterizeCanvasOnto(img, payload)
		}
	}
	bounds := img.Bounds()
	dirty := bounds
	images.Lock()
	previous := images.m[key]
	resized := previous != nil && previous.Bounds() != bounds
	if previous != nil && !resized && len(payload.O) > 0 {
		if region := canvasOpsBounds(payload, r.scale).Intersect(bounds); !region.Empty() {
			dirty = region
		}
	}
	images.m[key] = img
	r.canvasKeys[owner] = payload.V
	images.Unlock()
	if resized && r.evictImage != nil {
		r.evictImage(key)
	}
	if previous != nil && !resized && r.refreshImage != nil {
		r.refreshImage(key, dirty)
	}
	return key
}

func (r *renderer) dropCanvas(key string) {
	images.Lock()
	delete(images.m, key)
	images.Unlock()
	if r.evictImage != nil {
		r.evictImage(key)
	}
}

// resetCanvases drops every cached canvas bitmap so the next frame
// rasterizes them again at the current display scale.
func (r *renderer) resetCanvases() {
	for owner := range r.canvasKeys {
		r.dropCanvas(fmt.Sprintf("canvas:%d", owner))
	}
	clear(r.canvasKeys)
	resetIconMasks()
}

// canvasOpsBounds is the device-pixel region the payload's ops can touch,
// used to refresh only the changed part of a canvas texture.
func canvasOpsBounds(payload *canvasPayload, scale float64) image.Rectangle {
	ops := payload.ops()
	return canvasOpBounds(ops, scale)
}

func canvasOpBounds(ops []canvasOp, scale float64) image.Rectangle {
	dirty := image.Rectangle{}
	add := func(x0, y0, x1, y1 float64) {
		rect := image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1))+1, int(math.Ceil(y1))+1)
		if dirty.Empty() {
			dirty = rect
		} else {
			dirty = dirty.Union(rect)
		}
	}
	for _, op := range ops {
		t := newCanvasTransform(op.TF, scale)
		switch op.Op {
		case "fillRect", "clearRect", "strokeRect", "drawImage":
			pad := op.LW * t.scale()
			minX, minY := math.Inf(1), math.Inf(1)
			maxX, maxY := math.Inf(-1), math.Inf(-1)
			for _, corner := range [4][2]float64{{op.X, op.Y}, {op.X + op.W, op.Y}, {op.X + op.W, op.Y + op.H}, {op.X, op.Y + op.H}} {
				p := t.apply(corner[0], corner[1])
				minX, minY = math.Min(minX, p.x), math.Min(minY, p.y)
				maxX, maxY = math.Max(maxX, p.x), math.Max(maxY, p.y)
			}
			add(minX-pad, minY-pad, maxX+pad, maxY+pad)
		case "fill", "stroke":
			pad := op.LW*t.scale()*5 + 1
			for _, seg := range op.Path {
				if seg.T == "A" && len(seg.P) >= 3 {
					c := t.apply(seg.P[0], seg.P[1])
					radius := seg.P[2] * t.scale()
					add(c.x-radius-pad, c.y-radius-pad, c.x+radius+pad, c.y+radius+pad)
					continue
				}
				for i := 0; i+1 < len(seg.P); i += 2 {
					p := t.apply(seg.P[i], seg.P[i+1])
					add(p.x-pad, p.y-pad, p.x+pad, p.y+pad)
				}
			}
		case "fillText":
			p := t.apply(op.X, op.Y)
			size := op.FS * t.scale()
			add(p.x-1, p.y-size*1.3, p.x+size*float64(len([]rune(op.Text)))+2, p.y+size*0.4)
		}
	}
	return dirty
}
