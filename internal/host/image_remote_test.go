package host

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/r1cardohj/vuedraw/internal/imagefetch"
)

func newImageTestApplication(t *testing.T) *application {
	t.Helper()
	app, err := newApplicationFromSource("app.js", `
globalThis.__vuedrawDesktop = { dispatchPointer() {}, wheel() {}, keyDown() {}, textInput() {}, resize() {} };
`)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func TestRemoteImagesRequireHTTPFeature(t *testing.T) {
	app := newImageTestApplication(t)
	_, err := app.executeNativeMethod("image.load", `{"src":"https://example.com/image.png"}`)
	if err == nil || !strings.Contains(err.Error(), `"http"`) {
		t.Fatalf("image.load error = %v, want the http feature error", err)
	}
}

func TestRemoteImagesUseInstalledLoader(t *testing.T) {
	app := newImageTestApplication(t)
	app.nativeFeatures["http"] = true

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	imagefetch.Set(func(src string) ([]byte, error) {
		if src != "https://example.com/image.png" {
			t.Errorf("loader src = %q", src)
		}
		return encoded.Bytes(), nil
	})
	defer imagefetch.Set(nil)

	result, err := app.executeNativeMethod("image.load", `{"src":"https://example.com/image.png"}`)
	if err != nil {
		t.Fatal(err)
	}
	var size struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	}
	if err := json.Unmarshal([]byte(result), &size); err != nil {
		t.Fatal(err)
	}
	if size.Width != 3 || size.Height != 2 {
		t.Fatalf("image size = %dx%d, want 3x2", size.Width, size.Height)
	}
	if _, ok := cachedImage("https://example.com/image.png"); !ok {
		t.Fatal("remote image was not cached")
	}
}
