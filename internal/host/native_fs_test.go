package host

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nativeFilePayload(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestNativeFileOperations(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "nested", "settings.json")
	payload := func(path string) string {
		return nativeFilePayload(t, map[string]any{"path": path, "base": "absolute"})
	}

	if _, err := executeNativeFileMethod("fs.exists", payload(path)); err != nil {
		t.Fatal(err)
	}
	if _, err := executeNativeFileMethod("fs.writeFile", nativeFilePayload(t, map[string]any{
		"path": path, "base": "absolute", "data": `{"theme":"dark"}`,
	})); err != nil {
		t.Fatal(err)
	}
	result, err := executeNativeFileMethod("fs.readFile", payload(path))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, `{\"theme\":\"dark\"}`) {
		t.Fatalf("readFile result = %s", result)
	}
	entries, err := executeNativeFileMethod("fs.readDirectory", payload(filepath.Dir(path)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(entries, "settings.json") {
		t.Fatalf("readDirectory result = %s", entries)
	}
	if _, err := executeNativeFileMethod("fs.remove", payload(filepath.Dir(path))); err != nil {
		t.Fatal(err)
	}
	exists, err := executeNativeFileMethod("fs.exists", payload(path))
	if err != nil {
		t.Fatal(err)
	}
	if exists != "false" {
		t.Fatalf("exists = %s, want false", exists)
	}
}

func TestNativeFileBase64(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bytes.bin")
	contents := []byte{0, 1, 2, 255}
	if _, err := executeNativeFileMethod("fs.writeFile", nativeFilePayload(t, map[string]any{
		"path": path, "base": "absolute", "encoding": "base64",
		"data": base64.StdEncoding.EncodeToString(contents),
	})); err != nil {
		t.Fatal(err)
	}
	result, err := executeNativeFileMethod("fs.readFile", nativeFilePayload(t, map[string]any{
		"path": path, "base": "absolute", "encoding": "base64",
	}))
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal([]byte(result), &decoded); err != nil {
		t.Fatal(err)
	}
	got, err := base64.StdEncoding.DecodeString(decoded.Data)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(contents) {
		t.Fatalf("contents = %v, want %v", got, contents)
	}
}

func TestNativeFileRejectsEscapingAppData(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	_, err := executeNativeFileMethod("fs.readFile", nativeFilePayload(t, map[string]any{
		"path": "../outside.txt", "base": "appData",
	}))
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Fatalf("readFile error = %v, want path escape error", err)
	}
}

func TestNativeFileRejectsInvalidBase64(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.bin")
	_, err := executeNativeFileMethod("fs.writeFile", nativeFilePayload(t, map[string]any{
		"path": path, "base": "absolute", "encoding": "base64", "data": "%%%",
	}))
	if err == nil {
		t.Fatal("expected invalid base64 error")
	}
}

func TestNativeMkdir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a", "b")
	if _, err := executeNativeFileMethod("fs.mkdir", nativeFilePayload(t, map[string]any{
		"path": path, "base": "absolute",
	})); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		t.Fatalf("mkdir result = %v, %v", info, err)
	}
}
