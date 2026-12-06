package host

import "testing"

func TestQuadVerticesKeepBorderAlpha(t *testing.T) {
	command := renderCommand{Kind: "rect", X: 0, Y: 0, Width: 40, Height: 20, Color: "#F5F5F7FA", BorderColor: "#00000018", BorderWidth: 1}
	vertices := quadVertices(command, 0, 0, 1, 1, 6)
	for _, v := range vertices {
		if v.Border[3] != 24.0/255.0 {
			t.Fatalf("border alpha = %v, want %v (border color alpha must survive for fades)", v.Border[3], 24.0/255.0)
		}
	}
}

func TestAppendDrawRangeBatchesAdjacentCompatibleQuads(t *testing.T) {
	clipA := &clipRect{X: 1, Y: 2, Width: 3, Height: 4}
	clipB := &clipRect{X: 1, Y: 2, Width: 3, Height: 4}
	ranges := appendDrawRange(nil, 0, 7, clipA)
	ranges = appendDrawRange(ranges, 6, 7, clipB)
	if len(ranges) != 1 || ranges[0].count != 12 {
		t.Fatalf("compatible ranges were not batched: %+v", ranges)
	}
	ranges = appendDrawRange(ranges, 12, 8, clipA)
	if len(ranges) != 2 {
		t.Fatalf("texture change was not split: %+v", ranges)
	}
	ranges = appendDrawRange(ranges, 18, 8, &clipRect{X: 9})
	if len(ranges) != 3 {
		t.Fatalf("clip change was not split: %+v", ranges)
	}
}
