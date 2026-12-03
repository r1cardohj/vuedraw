package host

import (
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/r1cardohj/vuedraw/native"
	nativefs "github.com/r1cardohj/vuedraw/native/fs"
)

func newNativeInvokeTestApplication(t *testing.T, method string) *application {
	t.Helper()
	app, err := newApplicationFromSource("app.js", `
globalThis.nativeResult = "";
globalThis.nativeError = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.nativePromise = globalThis.__vuedrawNative.invoke(`+strconv.Quote(method)+`, "null").then(
  value => { globalThis.nativeResult = value; },
  error => { globalThis.nativeError = String(error); }
);
`)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func waitNativeResult(t *testing.T, app *application) nativeInvokeResult {
	t.Helper()
	select {
	case result := <-app.native.results:
		return result
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for native invocation")
		return nativeInvokeResult{}
	}
}

func TestNativeInvokeResolvesPromise(t *testing.T) {
	app := newNativeInvokeTestApplication(t, "os.getInfo")
	if got := app.js.Get("nativeResult").String(); got != "" {
		t.Fatalf("native invocation resolved synchronously: %q", got)
	}
	result := waitNativeResult(t, app)
	if result.err != nil {
		t.Fatal(result.err)
	}
	app.completeNativeResult(result)
	if err := app.processNativeResults(); err != nil {
		t.Fatal(err)
	}
	wantPlatform := `"platform":"` + runtime.GOOS + `"`
	if got := app.js.Get("nativeResult").String(); !strings.Contains(got, wantPlatform) {
		t.Fatalf("native result = %q, want platform %s", got, runtime.GOOS)
	}
	if got := app.js.Get("nativeError").String(); got != "" {
		t.Fatalf("unexpected native error: %q", got)
	}
}

func TestNativeInvokeRejectsDisabledFeature(t *testing.T) {
	commands := native.NewRegistry()
	nativefs.Register(commands)
	app, err := newApplicationConfigured("app.js", `
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
`, Config{Commands: commands})
	if err != nil {
		t.Fatal(err)
	}
	_, err = app.executeNativeMethod("fs.exists", `{"path":"unused"}`)
	if err == nil || !strings.Contains(err.Error(), `native feature "fs" is disabled`) {
		t.Fatalf("disabled feature error = %v", err)
	}
}

func TestNativeInvokeRejectsUnknownMethod(t *testing.T) {
	app := newNativeInvokeTestApplication(t, "missing.method")
	result := waitNativeResult(t, app)
	if result.err == nil {
		t.Fatal("expected an unknown method error")
	}
	app.completeNativeResult(result)
	if err := app.processNativeResults(); err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("nativeError").String(); !strings.Contains(got, "unknown native method") {
		t.Fatalf("native error = %q, want unknown method error", got)
	}
	if got := app.js.Get("nativeResult").String(); got != "" {
		t.Fatalf("unexpected native result: %q", got)
	}
}
