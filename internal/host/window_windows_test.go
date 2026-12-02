//go:build windows

package host

import "testing"

func TestInitialWindowSize(t *testing.T) {
	width, height := initialWindowSize(Config{})
	if width != 800 || height != 600 {
		t.Fatalf("default size = %dx%d, want 800x600", width, height)
	}
	width, height = initialWindowSize(Config{Width: 320, Height: 200, MinWidth: 480, MinHeight: 360})
	if width != 480 || height != 360 {
		t.Fatalf("constrained size = %dx%d, want 480x360", width, height)
	}
}

func TestNativeWindowStyle(t *testing.T) {
	if style := nativeWindowStyle(Config{}); style&wsThickFrame == 0 || style&wsMaximizeBox == 0 {
		t.Fatalf("default window is not resizable: %#x", style)
	}
	resizable := false
	style := nativeWindowStyle(Config{Resizable: &resizable})
	if style&wsThickFrame != 0 || style&wsMaximizeBox != 0 {
		t.Fatalf("fixed window has resizing styles: %#x", style)
	}
}

func TestApplyMinimumWindowSize(t *testing.T) {
	var info nativeMinMaxInfo
	applyMinimumWindowSize(&info, Config{MinWidth: 480, MinHeight: 360})
	if info.MinTrackSize.X != 480 || info.MinTrackSize.Y != 360 {
		t.Fatalf("minimum track size = %+v, want 480x360", info.MinTrackSize)
	}
}

func TestWheelDelta(t *testing.T) {
	if got := wheelDelta(uintptr(120) << 16); got != -120 {
		t.Fatalf("wheel up delta = %d, want -120", got)
	}
	if got := wheelDelta(uintptr(0xff88) << 16); got != 120 {
		t.Fatalf("wheel down delta = %d, want 120", got)
	}
}

func TestVirtualKeyName(t *testing.T) {
	tests := []struct {
		key  uintptr
		want string
	}{
		{key: 0x08, want: "Backspace"},
		{key: 0x0d, want: "Enter"},
		{key: 0x23, want: "End"},
		{key: 0x24, want: "Home"},
		{key: 0x25, want: "ArrowLeft"},
		{key: 0x27, want: "ArrowRight"},
		{key: 0x2e, want: "Delete"},
		{key: 0x41, want: ""},
	}

	for _, test := range tests {
		if got := virtualKeyName(test.key); got != test.want {
			t.Errorf("virtualKeyName(%#x) = %q, want %q", test.key, got, test.want)
		}
	}
}
