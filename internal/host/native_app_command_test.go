//go:build !moejs

package host

import (
	"testing"
	"time"

	"github.com/r1cardohj/vuedraw/native"
)

func TestAppCommandResolvesWithoutFeatureGate(t *testing.T) {
	commands := native.NewRegistry()
	commands.MustRegister("demo.parse", native.StringHandler(func(string) (string, error) {
		return `{"kind":"document"}`, nil
	}))
	source := `
globalThis.parsedKind = "";
globalThis.fsRejected = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.__vuedrawNative.invoke("demo.parse", '{"source":"# hi"}')
  .then(value => { globalThis.parsedKind = JSON.parse(value).kind; });
globalThis.__vuedrawNative.invoke("fs.readFile", '{"path":"x"}')
  .catch(reason => { globalThis.fsRejected = String(reason); });
`
	app, err := newApplicationConfigured("app.js", source, Config{Commands: commands})
	if err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case result := <-app.native.results:
			app.completeNativeResult(result)
		default:
		}
		if err := app.processNativeResults(); err != nil {
			t.Fatal(err)
		}
		kind := app.js.Get("parsedKind").String()
		rejected := app.js.Get("fsRejected").String()
		if kind == "document" && rejected != "" {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("parsedKind = %q, fsRejected = %q",
		app.js.Get("parsedKind").String(), app.js.Get("fsRejected").String())
}
