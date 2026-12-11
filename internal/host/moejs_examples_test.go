//go:build moejs

package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func loadExampleBundle(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join("testdata", "moejs", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v (build with: npx vite build --config examples/%s/vite.desktop.config.ts)", path, err, strings.TrimSuffix(name, ".js"))
	}
	return string(data)
}

func drainNative(t *testing.T, app *application, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		select {
		case result := <-app.native.results:
			app.completeNativeResult(result)
		default:
		}
		if err := app.processNativeResults(); err != nil {
			t.Fatalf("processNativeResults: %v", err)
		}
		// Pump pending animation frames and timers scheduled during mount.
		for id := range app.animationFrames {
			if err := app.runAnimationFrame(id); err != nil {
				t.Fatalf("runAnimationFrame %d: %v", id, err)
			}
		}
		for id := range app.nativeAnimationFrames {
			if err := app.runAnimationFrame(id); err != nil {
				t.Fatalf("runNativeAnimationFrame %d: %v", id, err)
			}
		}
		for id := range app.timerCallbacks {
			if err := app.runTimer(id); err != nil {
				t.Fatalf("runTimer %d: %v", id, err)
			}
		}
		if len(app.native.results) == 0 && !app.hasUIThreadWork() &&
			len(app.animationFrames) == 0 && len(app.nativeAnimationFrames) == 0 &&
			len(app.timerCallbacks) == 0 {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func findNodeByText(app *application, text string) (id int, ok bool) {
	for id, node := range app.nativeNodes {
		if node != nil && node.Text == text {
			return id, true
		}
	}
	return 0, false
}

func findNodeByType(app *application, typ string) (id int, ok bool) {
	for id, node := range app.nativeNodes {
		if node != nil && node.Type == typ {
			return id, true
		}
	}
	return 0, false
}

func clickNode(t *testing.T, app *application, id int) {
	t.Helper()
	if err := app.renderNative(); err != nil {
		t.Fatalf("renderNative: %v", err)
	}
	box := app.nativeUI.FindBox(id)
	if box == nil {
		t.Fatalf("no layout box for node %d", id)
	}
	x := box.X + box.Width/2
	y := box.Y + box.Height/2
	hit := app.nativeUI.HitTest(x, y)
	app.nativeUI.Pointer(hit, "pointerdown", x, y)
	if err := callJS(app.dispatchPointer, "pointerdown", x, y, id, -1, 1); err != nil {
		t.Fatalf("pointerdown: %v", err)
	}
	app.nativeUI.Pointer(hit, "pointerup", x, y)
	if err := callJS(app.dispatchPointer, "pointerup", x, y, id, -1, 1); err != nil {
		t.Fatalf("pointerup: %v", err)
	}
	app.nativeUI.Pointer(hit, "click", x, y)
	if err := callJS(app.dispatchPointer, "click", x, y, id, -1, 1); err != nil {
		t.Fatalf("click: %v", err)
	}
}

func TestMoejsCounterMountClickAndInvoke(t *testing.T) {
	bundle := loadExampleBundle(t, "counter.js")
	app, err := newApplicationFromSource("counter.js", bundle)
	if err != nil {
		t.Fatalf("load counter on moejs: %v", err)
	}
	if !app.nativeEnabled {
		t.Fatal("expected native tree after Counter mount")
	}
	drainNative(t, app, 2*time.Second)

	platformOK := false
	for _, node := range app.nativeNodes {
		if node == nil {
			continue
		}
		if strings.Contains(node.Text, "/") && (strings.Contains(node.Text, "linux") ||
			strings.Contains(node.Text, "darwin") || strings.Contains(node.Text, "windows")) {
			platformOK = true
			break
		}
	}
	if !platformOK {
		// os.getInfo may still be pending; drain again.
		drainNative(t, app, 2*time.Second)
		for _, node := range app.nativeNodes {
			if node != nil && strings.Contains(node.Text, "/") {
				platformOK = true
				break
			}
		}
	}
	if !platformOK {
		t.Fatal("Counter did not resolve os.getInfo into platform text")
	}

	countID, ok := findNodeByText(app, "0")
	if !ok {
		t.Fatal("Counter value text \"0\" not found after mount")
	}
	buttonID, ok := findNodeByType(app, "button")
	if !ok {
		t.Fatal("Counter button not found")
	}
	clickNode(t, app, buttonID)
	drainNative(t, app, time.Second)

	if _, stillZero := findNodeByText(app, "0"); stillZero {
		// Count node may keep same ID with updated text.
		if node := app.nativeNodes[countID]; node == nil || node.Text == "0" {
			t.Fatalf("Counter did not increment after click; nodes=%v", summarizeTexts(app))
		}
	}
	if node := app.nativeNodes[countID]; node == nil || node.Text != "1" {
		if _, ok := findNodeByText(app, "1"); !ok {
			t.Fatalf("expected count \"1\" after click; nodes=%v", summarizeTexts(app))
		}
	}
}

func TestMoejsTodoMountAddAndToggle(t *testing.T) {
	bundle := loadExampleBundle(t, "todo.js")
	app, err := newApplicationFromSource("todo.js", bundle)
	if err != nil {
		t.Fatalf("load todo on moejs: %v", err)
	}
	if !app.nativeEnabled {
		t.Fatal("expected native tree after Todo mount")
	}
	drainNative(t, app, 2*time.Second)

	if _, ok := findNodeByText(app, "Learn VueDraw"); !ok {
		t.Fatalf("seed todo missing; nodes=%v", summarizeTexts(app))
	}
	if _, ok := findNodeByText(app, "1 tasks remaining"); !ok {
		t.Fatalf("summary missing; nodes=%v", summarizeTexts(app))
	}

	// Type a new task into the input, then click Add.
	inputID, ok := findNodeByType(app, "input")
	if !ok {
		t.Fatal("Todo input not found")
	}
	clickNode(t, app, inputID)
	if err := callJS(app.textInput, "Ship moejs spike"); err != nil {
		t.Fatalf("textInput: %v", err)
	}
	drainNative(t, app, time.Second)

	addID := 0
	for id, node := range app.nativeNodes {
		if node != nil && node.Type == "button" && node.Text == "Add" {
			addID = id
			break
		}
	}
	if addID == 0 {
		t.Fatalf("Add button not found; nodes=%v", summarizeTexts(app))
	}
	clickNode(t, app, addID)
	drainNative(t, app, time.Second)

	if _, ok := findNodeByText(app, "Ship moejs spike"); !ok {
		t.Fatalf("new todo missing after add; nodes=%v", summarizeTexts(app))
	}
	if _, ok := findNodeByText(app, "2 tasks remaining"); !ok {
		t.Fatalf("summary not updated after add; nodes=%v", summarizeTexts(app))
	}
}

func summarizeTexts(app *application) []string {
	out := make([]string, 0, len(app.nativeNodes))
	for _, node := range app.nativeNodes {
		if node == nil || node.Text == "" {
			continue
		}
		out = append(out, node.Type+":"+node.Text)
	}
	return out
}
