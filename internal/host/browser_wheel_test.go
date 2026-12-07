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

func TestBrowserWheelKeepsDOMSign(t *testing.T) {
	// Positive DOM deltaY must increase scrollTop (no Cocoa-style negate).
	delta, _ := browserWheel(8, 0, 400)
	if delta != 8 {
		t.Fatalf("pixel sign flipped: got %v, want 8", delta)
	}
	delta, _ = browserWheel(-8, 0, 400)
	if delta != -8 {
		t.Fatalf("pixel sign flipped: got %v, want -8", delta)
	}
}

func TestBrowserWheelIntentIgnoresPinchZoom(t *testing.T) {
	if _, _, ok := browserWheelIntent(0, 10, 0, 400, true); ok {
		t.Fatal("ctrlKey pinch-zoom should be ignored")
	}
}

func TestBrowserWheelIntentIgnoresHorizontalDominant(t *testing.T) {
	if _, _, ok := browserWheelIntent(20, 5, 0, 400, false); ok {
		t.Fatal("horizontal-dominant pan should be ignored")
	}
	delta, immediate, ok := browserWheelIntent(5, 20, 0, 400, false)
	if !ok || delta != 20 || !immediate {
		t.Fatalf("vertical-dominant = (%v, %v, %v), want (20, true, true)", delta, immediate, ok)
	}
}
