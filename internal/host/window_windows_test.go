//go:build windows

package host

import (
	"testing"
	"time"

	"github.com/dop251/goja"
)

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
	if style := nativeWindowStyle(Config{}, true); style&wsThickFrame == 0 || style&wsMaximizeBox == 0 || style&wsVisible == 0 {
		t.Fatalf("default visible window missing styles: %#x", style)
	}
	if style := nativeWindowStyle(Config{}, false); style&wsVisible != 0 {
		t.Fatalf("deferred-show window should omit WS_VISIBLE: %#x", style)
	}
	resizable := false
	style := nativeWindowStyle(Config{Resizable: &resizable}, true)
	if style&wsThickFrame != 0 || style&wsMaximizeBox != 0 {
		t.Fatalf("fixed window has resizing styles: %#x", style)
	}
}

func TestWindowsWindowIcons(t *testing.T) {
	previousImage := loadWindowImageW
	previousIcon := loadWindowIconW
	previousMetrics := getSystemMetrics
	t.Cleanup(func() {
		loadWindowImageW = previousImage
		loadWindowIconW = previousIcon
		getSystemMetrics = previousMetrics
	})
	var sizes [][2]int32
	loadWindowImageW = func(instance, resource uintptr, kind uint32, width, height int32, flags uint32) uintptr {
		if instance != 10 || resource != 1 || kind != imageIcon || flags != lrShared {
			t.Fatalf("unexpected icon load: instance=%d resource=%d kind=%d flags=%#x", instance, resource, kind, flags)
		}
		sizes = append(sizes, [2]int32{width, height})
		return uintptr(len(sizes) * 100)
	}
	getSystemMetrics = func(index int32) int32 {
		switch index {
		case 11, 12:
			return 32
		case 49, 50:
			return 16
		default:
			t.Fatalf("unexpected metric: %d", index)
			return 0
		}
	}
	large, small := windowsWindowIcons(10)
	if large != 100 || small != 200 {
		t.Fatalf("icons = %d/%d, want 100/200", large, small)
	}
	if len(sizes) != 2 || sizes[0] != [2]int32{32, 32} || sizes[1] != [2]int32{16, 16} {
		t.Fatalf("icon sizes = %v", sizes)
	}
}

func TestWindowsWindowIconsFallBackWithoutResources(t *testing.T) {
	previousImage := loadWindowImageW
	previousIcon := loadWindowIconW
	previousMetrics := getSystemMetrics
	t.Cleanup(func() {
		loadWindowImageW = previousImage
		loadWindowIconW = previousIcon
		getSystemMetrics = previousMetrics
	})
	loadWindowImageW = func(uintptr, uintptr, uint32, int32, int32, uint32) uintptr { return 0 }
	getSystemMetrics = func(int32) int32 { return 16 }
	loadWindowIconW = func(instance, resource uintptr) uintptr {
		if instance != 0 || resource != idiApplication {
			t.Fatalf("unexpected fallback: instance=%d resource=%d", instance, resource)
		}
		return 300
	}
	large, small := windowsWindowIcons(10)
	if large != 300 || small != 300 {
		t.Fatalf("fallback icons = %d/%d, want 300/300", large, small)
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
	if got, precise := wheelDelta(uintptr(120)<<16, 3); got != -99 || precise {
		t.Fatalf("wheel up delta = %v, precise = %v; want -99, false", got, precise)
	}
	if got, precise := wheelDelta(uintptr(0xff88)<<16, 3); got != 99 || precise {
		t.Fatalf("wheel down delta = %v, precise = %v; want 99, false", got, precise)
	}
	if got, precise := wheelDelta(uintptr(30)<<16, 3); got != -24.75 || !precise {
		t.Fatalf("touchpad delta = %v, precise = %v; want -24.75, true", got, precise)
	}
}

func TestWindowsFrameDelayCompensatesRenderingTime(t *testing.T) {
	if got := windowsFrameDelay(0, windowsFrameInterval); got != 16 {
		t.Fatalf("idle frame delay = %d, want 16", got)
	}
	if got := windowsFrameDelay(5*time.Millisecond, windowsFrameInterval); got != 11 {
		t.Fatalf("rendering-compensated delay = %d, want 11", got)
	}
	if got := windowsFrameDelay(20*time.Millisecond, windowsFrameInterval); got != 0 {
		t.Fatalf("overdue frame delay = %d, want 0", got)
	}
}

func TestFrameIntervalForFrequency(t *testing.T) {
	if got := frameIntervalForFrequency(0); got != windowsFrameInterval {
		t.Fatalf("unknown refresh interval = %v, want %v", got, windowsFrameInterval)
	}
	if got := frameIntervalForFrequency(120); got != time.Second/120 {
		t.Fatalf("120Hz interval = %v, want %v", got, time.Second/120)
	}
	if got := windowsFrameDelay(0, frameIntervalForFrequency(120)); got != 9 {
		t.Fatalf("120Hz frame delay = %d, want 9", got)
	}
	if got := windowsFrameDelay(4*time.Millisecond, frameIntervalForFrequency(144)); got != 3 {
		t.Fatalf("144Hz compensated delay = %d, want 3", got)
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

func TestScheduleFrameBeforeHWNDQueuesPending(t *testing.T) {
	app := &application{
		animationFrames: map[int]goja.Callable{1: nil},
		pendingFrames:   make(map[int]struct{}),
		pendingTimers:   make(map[int]float64),
	}
	host := &nativeWindow{app: app, frameInterval: windowsFrameInterval}
	host.scheduleFrame(1)
	if _, ok := app.pendingFrames[1]; !ok {
		t.Fatal("scheduleFrame before HWND did not queue pendingFrames")
	}
	if len(host.frameTimers) != 0 {
		t.Fatalf("unexpected frame timers before HWND: %d", len(host.frameTimers))
	}
	host.scheduleTimer(2, 0)
	if got := app.pendingTimers[2]; got != 0 {
		t.Fatalf("pending timer delay = %v, want 0", got)
	}
	if len(host.jsTimers) != 0 {
		t.Fatalf("unexpected js timers before HWND: %d", len(host.jsTimers))
	}
}

func TestSchedulePresentCoalescesPostedFrames(t *testing.T) {
	var posts []uintptr
	previous := postMessageW
	postMessageW = func(hwnd, msg, wParam, lParam uintptr) int32 {
		posts = append(posts, msg)
		return 1
	}
	t.Cleanup(func() { postMessageW = previous })

	host := &nativeWindow{hwnd: 1, frameInterval: windowsFrameInterval}
	host.invalidate()
	host.invalidate()
	host.invalidate()
	if !host.frameDirty {
		t.Fatal("invalidate did not mark the frame dirty")
	}
	if !host.frameScheduled {
		t.Fatal("invalidate did not schedule a present")
	}
	if len(posts) != 1 || posts[0] != wmAppPresent {
		t.Fatalf("posts = %v, want one wmAppPresent", posts)
	}
}

func TestFlushPresentDefersWithinFrameInterval(t *testing.T) {
	var posts int
	previous := postMessageW
	postMessageW = func(hwnd, msg, wParam, lParam uintptr) int32 {
		posts++
		return 1
	}
	t.Cleanup(func() { postMessageW = previous })

	host := &nativeWindow{
		hwnd:          1,
		frameInterval: windowsFrameInterval,
		lastPresent:   time.Now(),
		frameDirty:    true,
	}
	host.flushPresent()
	if !host.frameDirty {
		t.Fatal("flushPresent should keep the frame dirty while deferring")
	}
	if host.presentTimer == nil {
		t.Fatal("expected a follow-up present timer within the frame interval")
	}
	host.presentTimer.Stop()
	host.presentTimer = nil
	if posts != 0 {
		t.Fatalf("deferred present posted immediately: %d", posts)
	}
}

func TestResetGPUContextReleasesDC(t *testing.T) {
	previousReleaseDC := releaseDC
	previousPostMessage := postMessageW
	var releasedHWND, releasedDC uintptr
	releaseDC = func(hwnd, dc uintptr) int32 {
		releasedHWND, releasedDC = hwnd, dc
		return 1
	}
	postMessageW = func(hwnd, msg, wParam, lParam uintptr) int32 { return 1 }
	t.Cleanup(func() {
		releaseDC = previousReleaseDC
		postMessageW = previousPostMessage
	})

	host := &nativeWindow{
		hwnd: 10,
		app:  &application{renderer: &renderer{}},
		gpu:  &gpuContext{dc: 20},
	}
	host.resetGPUContext()
	if releasedHWND != 10 || releasedDC != 20 {
		t.Fatalf("ReleaseDC(%d, %d), want ReleaseDC(10, 20)", releasedHWND, releasedDC)
	}
	if host.gpu != nil {
		t.Fatal("GPU context retained after reset")
	}
	if !host.frameDirty || !host.frameScheduled {
		t.Fatal("reset did not schedule a frame with a new DC")
	}
}

func TestPresentNowKeepsDirtyWhenPresentFails(t *testing.T) {
	var posts []uintptr
	previous := postMessageW
	postMessageW = func(hwnd, msg, wParam, lParam uintptr) int32 {
		posts = append(posts, msg)
		return 1
	}
	t.Cleanup(func() { postMessageW = previous })

	host := &nativeWindow{
		hwnd:          1,
		frameInterval: windowsFrameInterval,
		frameDirty:    true,
		app:           &application{renderer: &renderer{}},
		gpu:           &gpuContext{}, // dc/context zero → makeCurrent fails
	}
	host.presentNow()
	if !host.frameDirty {
		t.Fatal("failed present cleared frameDirty; paint would desync from HitTest")
	}
	if len(posts) != 1 || posts[0] != wmAppPresent {
		t.Fatalf("posts = %v, want retry wmAppPresent", posts)
	}
}
