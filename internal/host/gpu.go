package host

import "math"

type gpuVertex struct {
	Position [2]float32
	UV       [2]float32
	Color    [4]float32
	Rect     [4]float32
	Radius   float32
	Radii    [4]float32
	Border   [4]float32
	BorderWidths [4]float32
	Shadow   [4]float32
}

type drawRange struct {
	first   int32
	count   int32
	texture uint32
	clip    *clipRect
}

func sameClip(left, right *clipRect) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func appendDrawRange(ranges []drawRange, first int32, texture uint32, clip *clipRect) []drawRange {
	if len(ranges) > 0 {
		last := &ranges[len(ranges)-1]
		if last.texture == texture && sameClip(last.clip, clip) && last.first+last.count == first {
			last.count += 6
			return ranges
		}
	}
	return append(ranges, drawRange{first: first, count: 6, texture: texture, clip: clip})
}

func quadVertices(command renderCommand, u0, v0, u1, v1 float64, radius float64) []gpuVertex {
	x, y, w, h := command.X, command.Y, command.Width, command.Height
	if radius < -3.5 {
		pad := 2*command.Shadow[2] + math.Abs(command.Shadow[3]) + math.Abs(command.Shadow[0]) + math.Abs(command.Shadow[1]) + 1
		x -= pad
		y -= pad
		w += 2 * pad
		h += 2 * pad
	}
	corners := [][2]float64{
		{x, y},
		{x + w, y},
		{x + w, y + h},
		{x, y},
		{x + w, y + h},
		{x, y + h},
	}
	uv := [][2]float64{{u0, v0}, {u1, v0}, {u1, v1}, {u0, v0}, {u1, v1}, {u0, v1}}
	clr := parseColor(command.Color)
	color := [4]float32{
		float32(clr.R) / 255,
		float32(clr.G) / 255,
		float32(clr.B) / 255,
		float32(clr.A) / 255,
	}
	radii := command.Radii
	if radii == ([4]float64{}) {
		radii = [4]float64{command.Radius, command.Radius, command.Radius, command.Radius}
	}
	bw := command.BorderWidths
	if bw == ([4]float64{}) && command.BorderWidth > 0 {
		bw = [4]float64{command.BorderWidth, command.BorderWidth, command.BorderWidth, command.BorderWidth}
	}
	vertices := make([]gpuVertex, 0, 6)
	for index, position := range corners {
		vertices = append(vertices, gpuVertex{
			Position: [2]float32{float32(position[0]), float32(position[1])},
			UV:       [2]float32{float32(uv[index][0]), float32(uv[index][1])},
			Color:    color,
			Rect: [4]float32{
				float32(command.X),
				float32(command.Y),
				float32(command.Width),
				float32(command.Height),
			},
			Radius: float32(radius),
			Radii: [4]float32{
				float32(radii[0]),
				float32(radii[1]),
				float32(radii[2]),
				float32(radii[3]),
			},
			Border: [4]float32{
				float32(parseColor(command.BorderColor).R) / 255,
				float32(parseColor(command.BorderColor).G) / 255,
				float32(parseColor(command.BorderColor).B) / 255,
				float32(parseColor(command.BorderColor).A) / 255,
			},
			BorderWidths: [4]float32{
				float32(bw[0]), float32(bw[1]), float32(bw[2]), float32(bw[3]),
			},
			Shadow: [4]float32{
				float32(command.Shadow[0]), float32(command.Shadow[1]), float32(command.Shadow[2]), float32(command.Shadow[3]),
			},
		})
	}
	return vertices
}
