package host

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestShellAppRoutesToPrimary(t *testing.T) {
	primary := &application{windowID: "primary"}
	proc := newWindowProcess(primary, "app.js", "/* empty */")
	child := &application{windowID: "window-2", process: proc}
	if child.shellApp() != primary {
		t.Fatal("expected shellApp to return primary")
	}
	if primary.shellApp() != primary {
		t.Fatal("primary shellApp should be itself")
	}
}

func TestWindowOpenRegisteredAndUIThread(t *testing.T) {
	app, err := newApplicationConfigured("app.js", `
globalThis.nativeResult = "";
globalThis.nativeError = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.nativePromise = globalThis.__vuedrawNative.invoke(
  "window.open",
  JSON.stringify({title:"Preview",width:640,height:480})
).then(
  value => { globalThis.nativeResult = value; },
  error => { globalThis.nativeError = String(error); }
);
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-app.native.results:
		t.Fatal("window.open should use the UI-thread queue")
	case <-time.After(50 * time.Millisecond):
	}
	if err := app.processNativeResults(); err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("nativeError").String(); !strings.Contains(got, "unavailable") && !strings.Contains(got, "process") {
		t.Fatalf("window.open error = %q", got)
	}
}

func TestParseOpenWindowOptions(t *testing.T) {
	raw := `{"title":"Preview","width":720,"height":560,"entry":"main"}`
	var opts openWindowOptions
	if err := json.Unmarshal([]byte(raw), &opts); err != nil {
		t.Fatal(err)
	}
	if opts.Title != "Preview" || opts.Width != 720 || opts.Height != 560 || opts.Entry != "main" {
		t.Fatalf("opts = %+v", opts)
	}
}

func TestDispatchWindowClose(t *testing.T) {
	app, err := newApplicationConfigured("app.js", `
globalThis.closedId = "";
globalThis.__vuedrawWindowClose = function(id) { globalThis.closedId = id; };
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	app.windowID = "window-2"
	app.dispatchWindowClose("window-2")
	if got := app.js.Get("closedId").String(); got != "window-2" {
		t.Fatalf("closedId = %q", got)
	}
}

func TestCloseWindowIdempotentAndClearsSession(t *testing.T) {
	primary := &application{windowID: "primary"}
	proc := newWindowProcess(primary, "app.js", "/* empty */")
	closed := 0
	shown := 0
	proc.closeNative = func(app *application) error {
		closed++
		return nil
	}
	proc.showNative = func(app *application) error {
		shown++
		if app != primary {
			t.Fatalf("showNative after close targeted non-primary")
		}
		return nil
	}

	child := &application{windowID: "window-2", process: proc}
	proc.mu.Lock()
	proc.sessions["window-2"] = &windowSession{id: "window-2", app: child, primary: false}
	proc.mu.Unlock()

	if err := proc.closeWindow("window-2"); err != nil {
		t.Fatal(err)
	}
	if closed != 1 {
		t.Fatalf("closeNative=%d, want 1", closed)
	}
	if shown != 1 {
		t.Fatalf("showNative(primary) after close=%d, want 1", shown)
	}
	if proc.lookup("window-2") != nil {
		t.Fatal("session should be removed after close")
	}
	// Second close (stale demo id / title-bar already closed) must succeed.
	if err := proc.closeWindow("window-2"); err != nil {
		t.Fatalf("idempotent close: %v", err)
	}
	if closed != 1 {
		t.Fatalf("closeNative called again on missing session: %d", closed)
	}
}

func TestOpenWindowSettleShowIsSeparateLifecycleJob(t *testing.T) {
	primary, err := newApplicationConfigured("app.js", `
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`, Config{})
	if err != nil {
		t.Fatal(err)
	}
	proc := newWindowProcess(primary, "app.js", `
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`)
	created := 0
	shown := 0
	proc.createNative = func(app *application, isPrimary bool) error {
		created++
		if isPrimary {
			t.Fatal("secondary createNative called with primary=true")
		}
		return nil
	}
	proc.showNative = func(app *application) error {
		shown++
		return nil
	}
	proc.signalLifecycle = func() {}

	id, err := proc.openWindow(openWindowOptions{Title: "Preview"})
	if err != nil {
		t.Fatal(err)
	}
	if created != 1 || shown != 0 {
		t.Fatalf("after openWindow: created=%d shown=%d, want create only (settleShow deferred)", created, shown)
	}
	if !proc.hasLifecycleWork() {
		t.Fatal("expected settleShow on lifecycle queue")
	}
	proc.drainLifecycle()
	if shown != 1 {
		t.Fatalf("after settleShow drain: shown=%d, want 1", shown)
	}
	if proc.lookup(id) == nil {
		t.Fatal("session missing after settleShow")
	}
}

func TestLifecycleQueueDefersAndDrains(t *testing.T) {
	primary := &application{windowID: "primary"}
	proc := newWindowProcess(primary, "app.js", "/* empty */")
	signaled := 0
	proc.signalLifecycle = func() { signaled++ }
	order := []string{}
	if !proc.postLifecycle(func() { order = append(order, "a") }) {
		t.Fatal("postLifecycle failed")
	}
	if signaled != 1 {
		t.Fatalf("signal=%d, want 1 on first post", signaled)
	}
	if !proc.postLifecycle(func() { order = append(order, "b") }) {
		t.Fatal("second postLifecycle failed")
	}
	// Always re-signal so a delayed/lost wake cannot strand the queue.
	if signaled != 2 {
		t.Fatalf("signal=%d after second post, want 2", signaled)
	}
	proc.drainLifecycle()
	if got := strings.Join(order, ""); got != "a" {
		t.Fatalf("first drain order=%q, want a (one job per drain)", got)
	}
	if !proc.hasLifecycleWork() {
		t.Fatal("second job should remain queued")
	}
	proc.drainLifecycle()
	if got := strings.Join(order, ""); got != "ab" {
		t.Fatalf("order=%q, want ab", got)
	}
	if proc.hasLifecycleWork() {
		t.Fatal("queue should be empty")
	}
}
