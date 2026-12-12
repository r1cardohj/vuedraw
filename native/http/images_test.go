package http

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/r1cardohj/vuedraw/internal/imagefetch"
)

func encodedImage(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 3))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImageLoaderInstalledOnImport(t *testing.T) {
	if !imagefetch.Available() {
		t.Fatal("native/http did not install the remote image loader")
	}
}

func TestFetchImage(t *testing.T) {
	encoded := encodedImage(t)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		_, _ = response.Write(encoded)
	}))
	defer server.Close()

	body, err := fetchImage(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(body, encoded) {
		t.Fatalf("image bytes = %d, want %d", len(body), len(encoded))
	}
}

func TestFetchImageRejectsHTTPErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	if _, err := fetchImage(server.URL); err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("fetchImage error = %v, want a 404 error", err)
	}
}
