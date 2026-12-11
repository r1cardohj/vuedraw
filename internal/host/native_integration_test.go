//go:build !moejs

package host

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/r1cardohj/vuedraw/native"
	nativefs "github.com/r1cardohj/vuedraw/native/fs"
	nativehttp "github.com/r1cardohj/vuedraw/native/http"
)

func nativeIntegrationPayload(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestNativeFsAndFetchThroughAsyncBridge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	writePayload := nativeIntegrationPayload(t, map[string]any{
		"path": path, "base": "absolute", "data": "persisted",
	})
	readPayload := nativeIntegrationPayload(t, map[string]any{"path": path, "base": "absolute"})
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		_, _ = response.Write([]byte("from-http"))
	}))
	defer server.Close()
	fetchPayload := nativeIntegrationPayload(t, map[string]any{"url": server.URL})

	source := fmt.Sprintf(`
globalThis.fileText = "";
globalThis.fetchText = "";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {}
};
globalThis.__vuedrawNative.invoke("fs.writeFile", %s)
  .then(() => globalThis.__vuedrawNative.invoke("fs.readFile", %s))
  .then(value => { globalThis.fileText = JSON.parse(value).data; });
globalThis.__vuedrawNative.invoke("http.fetch", %s)
  .then(value => { globalThis.fetchText = JSON.parse(value).bodyText; });
`, strconv.Quote(writePayload), strconv.Quote(readPayload), strconv.Quote(fetchPayload))
	commands := native.NewRegistry()
	nativefs.Register(commands)
	nativehttp.Register(commands)
	app, err := newApplicationConfigured("app.js", source, Config{
		Commands: commands, NativeFeatures: []string{"fs", "http"},
	})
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
		if app.js.Get("fileText").String() == "persisted" && app.js.Get("fetchText").String() == "from-http" {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("native results = file %q, fetch %q",
		app.js.Get("fileText").String(), app.js.Get("fetchText").String())
}
