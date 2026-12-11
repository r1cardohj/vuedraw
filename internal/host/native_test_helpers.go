package host

import (
	"encoding/json"
	"testing"

	"github.com/r1cardohj/vuedraw/internal/ui"
)

func newNativeTestApplication(t *testing.T) *application {
	t.Helper()
	app, err := newApplicationFromSource("app.js", `
globalThis.layoutEvents = [];
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {},
  layout(id, event) { globalThis.layoutEvents.push([id, JSON.parse(event)]); }
};
`)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func renderNativeFixture(t *testing.T, app *application, roots []*ui.Node) {
	t.Helper()
	source, err := json.Marshal(map[string]any{"roots": roots, "focusedId": 0})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.renderNativeTree(string(source)); err != nil {
		t.Fatal(err)
	}
}
