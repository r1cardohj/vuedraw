//go:build darwin

package host

import (
	"testing"
	"unsafe"
)

func TestCocoaInitialWindowSize(t *testing.T) {
	width, height := cocoaInitialWindowSize(Config{})
	if width != 800 || height != 600 {
		t.Fatalf("default size = %gx%g, want 800x600", width, height)
	}
	width, height = cocoaInitialWindowSize(Config{Width: 320, Height: 200, MinWidth: 480, MinHeight: 360})
	if width != 480 || height != 360 {
		t.Fatalf("constrained size = %gx%g, want 480x360", width, height)
	}
}

func TestCocoaWindowStyle(t *testing.T) {
	if style := cocoaWindowStyle(Config{}); style&nsWindowStyleResizable == 0 {
		t.Fatalf("default window is not resizable: %#x", style)
	}
	resizable := false
	if style := cocoaWindowStyle(Config{Resizable: &resizable}); style&nsWindowStyleResizable != 0 {
		t.Fatalf("fixed window has resizing style: %#x", style)
	}
}

func TestCocoaScrollDelta(t *testing.T) {
	if got := cocoaScrollDelta(12, true); got != -12 {
		t.Fatalf("precise delta = %g, want -12", got)
	}
	if got := cocoaScrollDelta(-1, false); got != 32 {
		t.Fatalf("line delta = %g, want 32", got)
	}
}

func TestCocoaKeyName(t *testing.T) {
	tests := map[uint16]string{
		51: "Backspace", 36: "Enter", 76: "Enter", 53: "Escape",
		115: "Home", 119: "End", 123: "ArrowLeft", 126: "ArrowUp",
		124: "ArrowRight", 125: "ArrowDown", 117: "Delete", 0: "", 35: "",
	}
	for keyCode, want := range tests {
		if got := cocoaKeyName(keyCode); got != want {
			t.Errorf("cocoaKeyName(%d) = %q, want %q", keyCode, got, want)
		}
	}
}

func TestMetalScissorUsesPhysicalPixels(t *testing.T) {
	got := metalScissor(&clipRect{X: 10, Y: 20, Width: 30, Height: 40}, nsSize{Width: 1600, Height: 1200}, 2)
	want := (mtlScissorRect{X: 20, Y: 40, Width: 60, Height: 80})
	if got != want {
		t.Fatalf("scissor = %+v, want %+v", got, want)
	}
}

func TestMetalScissorClampsToDrawable(t *testing.T) {
	got := metalScissor(&clipRect{X: -10, Y: 20, Width: 100, Height: 100}, nsSize{Width: 64, Height: 64}, 2)
	want := (mtlScissorRect{X: 0, Y: 40, Width: 64, Height: 24})
	if got != want {
		t.Fatalf("scissor = %+v, want %+v", got, want)
	}
}

func TestMetalVertexLayout(t *testing.T) {
	// Must match GPUVertex in metalShaderSource: 29 packed floats.
	if got := unsafe.Sizeof(gpuVertex{}); got != 116 {
		t.Fatalf("vertex stride = %d, want 116", got)
	}
}
