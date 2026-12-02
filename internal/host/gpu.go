package host

type gpuVertex struct {
	Position [2]float32
	UV       [2]float32
	Color    [4]float32
	Rect     [4]float32
	Radius   float32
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
	corners := [][2]float64{
		{command.X, command.Y},
		{command.X + command.Width, command.Y},
		{command.X + command.Width, command.Y + command.Height},
		{command.X, command.Y},
		{command.X + command.Width, command.Y + command.Height},
		{command.X, command.Y + command.Height},
	}
	uv := [][2]float64{{u0, v0}, {u1, v0}, {u1, v1}, {u0, v0}, {u1, v1}, {u0, v1}}
	clr := parseColor(command.Color)
	color := [4]float32{
		float32(clr.R) / 255,
		float32(clr.G) / 255,
		float32(clr.B) / 255,
		float32(clr.A) / 255,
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
		})
	}
	return vertices
}
