package http

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func nativeFilePayload(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestNativeFetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", request.Method)
		}
		if got := request.Header.Get("X-Test"); got != "native" {
			t.Errorf("X-Test = %q, want native", got)
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Error(err)
		}
		if string(body) != `{"hello":"world"}` {
			t.Errorf("body = %s", body)
		}
		response.Header().Set("X-Response", "vuedraw")
		response.WriteHeader(http.StatusCreated)
		_, _ = response.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	result, err := executeNativeFetch(nativeFilePayload(t, map[string]any{
		"url": server.URL, "method": "POST", "body": `{"hello":"world"}`,
		"headers": map[string]string{"X-Test": "native"}, "timeoutMs": 1000,
	}))
	if err != nil {
		t.Fatal(err)
	}
	var response nativeFetchResponse
	if err := json.Unmarshal([]byte(result), &response); err != nil {
		t.Fatal(err)
	}
	if response.Status != http.StatusCreated || response.StatusText != "Created" {
		t.Fatalf("status = %d %q", response.Status, response.StatusText)
	}
	if response.Headers["X-Response"][0] != "vuedraw" {
		t.Fatalf("headers = %+v", response.Headers)
	}
	if response.BodyText != `{"ok":true}` {
		t.Fatalf("body = %q", response.BodyText)
	}
}

func TestNativeFetchReturnsHTTPErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		response.WriteHeader(http.StatusTeapot)
	}))
	defer server.Close()
	result, err := executeNativeFetch(nativeFilePayload(t, map[string]any{"url": server.URL}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, `"status":418`) {
		t.Fatalf("response = %s, want status 418", result)
	}
}

func TestNativeFetchTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, _ *http.Request) {
		time.Sleep(100 * time.Millisecond)
		response.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	_, err := executeNativeFetch(nativeFilePayload(t, map[string]any{
		"url": server.URL, "timeoutMs": 5,
	}))
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestNativeFetchRejectsInvalidURL(t *testing.T) {
	_, err := executeNativeFetch(nativeFilePayload(t, map[string]any{
		"url": "://invalid",
	}))
	if err == nil {
		t.Fatal("expected invalid URL error")
	}
}
