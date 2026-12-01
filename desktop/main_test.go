package main

import (
	"encoding/binary"
	"os"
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

func writeAppendedBundle(t *testing.T, executablePath, source string) {
	t.Helper()
	bundle := []byte(source)
	footer := make([]byte, appendedBundleFooterSize)
	binary.BigEndian.PutUint64(footer[:8], uint64(len(bundle)))
	copy(footer[8:], appendedBundleMagic)
	contents := append([]byte("host"), bundle...)
	contents = append(contents, footer...)
	if err := os.WriteFile(executablePath, contents, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadAppendedBundle(t *testing.T) {
	directory := t.TempDir()
	executablePath := filepath.Join(directory, "counter.exe")
	writeAppendedBundle(t, executablePath, `
globalThis.bundleSource = "appended";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, keyDown() {}, textInput() {}, resize() {}
};
`)

	app, err := loadApplication("", executablePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("bundleSource").String(); got != "appended" {
		t.Fatalf("bundle source = %q, want appended", got)
	}
}

func TestConfiguredBundleOverridesAppendedBundle(t *testing.T) {
	directory := t.TempDir()
	executablePath := filepath.Join(directory, "counter.exe")
	writeAppendedBundle(t, executablePath, `globalThis.bundleSource = "appended";`)
	configuredPath := filepath.Join(directory, "custom.js")
	if err := os.WriteFile(configuredPath, []byte(`
globalThis.bundleSource = "external";
globalThis.__vuedrawDesktop = {
  dispatchPointer() {}, keyDown() {}, textInput() {}, resize() {}
};
`), 0o600); err != nil {
		t.Fatal(err)
	}

	app, err := loadApplication(configuredPath, executablePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := app.js.Get("bundleSource").String(); got != "external" {
		t.Fatalf("bundle source = %q, want external", got)
	}
}

func TestAppendedBundleRejectsInvalidLength(t *testing.T) {
	executablePath := filepath.Join(t.TempDir(), "counter.exe")
	writeAppendedBundle(t, executablePath, "app")
	file, err := os.OpenFile(executablePath, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if _, err := file.Seek(-appendedBundleFooterSize, 2); err != nil {
		t.Fatal(err)
	}
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], 9999)
	if _, err := file.Write(length[:]); err != nil {
		t.Fatal(err)
	}
	if _, err := readAppendedBundle(executablePath); err == nil {
		t.Fatal("expected an invalid bundle length error")
	}
}
