//go:build windows

package host

import "testing"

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
