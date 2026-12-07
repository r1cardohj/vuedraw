package host

import "testing"

func TestBrowserWheelPixelModeIsImmediate(t *testing.T) {
	delta, immediate := browserWheel(12.5, 0, 400)
	if delta != 12.5 || !immediate {
		t.Fatalf("pixel mode = (%v, %v), want (12.5, true)", delta, immediate)
	}
}

func TestBrowserWheelLineModeIsEased(t *testing.T) {
	delta, immediate := browserWheel(3, 1, 400)
	if delta != 99 || immediate {
		t.Fatalf("line mode = (%v, %v), want (99, false)", delta, immediate)
	}
}

func TestBrowserWheelPageModeIsEased(t *testing.T) {
	delta, immediate := browserWheel(-1, 2, 400)
	if delta != -400 || immediate {
		t.Fatalf("page mode = (%v, %v), want (-400, false)", delta, immediate)
	}
	delta, immediate = browserWheel(1, 2, 0)
	if delta != 1 || immediate {
		t.Fatalf("empty page height = (%v, %v), want (1, false)", delta, immediate)
	}
}
