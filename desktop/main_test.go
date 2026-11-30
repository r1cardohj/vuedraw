package main

import (
	"path/filepath"
	"testing"
)

func TestResolveBundlePath(t *testing.T) {
	executablePath := filepath.Join("dist", "counter.exe")
	if got := resolveBundlePath("custom.js", executablePath); got != "custom.js" {
		t.Fatalf("configured bundle path = %q, want custom.js", got)
	}
	want := filepath.Join("dist", "app.js")
	if got := resolveBundlePath("", executablePath); got != want {
		t.Fatalf("default bundle path = %q, want %q", got, want)
	}
}
