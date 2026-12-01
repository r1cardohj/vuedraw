package vuedraw

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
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

func TestResolveAppendedBundle(t *testing.T) {
	executablePath := filepath.Join(t.TempDir(), "counter.exe")
	writeAppendedBundle(t, executablePath, `globalThis.bundleSource = "appended";`)

	name, source, watchPath, err := resolveBundle(Bundle{}, false, executablePath)
	if err != nil {
		t.Fatal(err)
	}
	if name != "app.js" || watchPath != "" {
		t.Fatalf("name = %q, watchPath = %q, want app.js and empty", name, watchPath)
	}
	if !strings.Contains(source, `"appended"`) {
		t.Fatalf("bundle source = %q, want appended bundle", source)
	}
}

func TestFileBundleOverridesAppendedBundle(t *testing.T) {
	directory := t.TempDir()
	executablePath := filepath.Join(directory, "counter.exe")
	writeAppendedBundle(t, executablePath, `globalThis.bundleSource = "appended";`)
	configuredPath := filepath.Join(directory, "custom.js")
	if err := os.WriteFile(configuredPath, []byte(`globalThis.bundleSource = "external";`), 0o600); err != nil {
		t.Fatal(err)
	}

	name, source, watchPath, err := resolveBundle(BundleFile(configuredPath), true, executablePath)
	if err != nil {
		t.Fatal(err)
	}
	if name != configuredPath || watchPath != configuredPath {
		t.Fatalf("name = %q, watchPath = %q, want %q", name, watchPath, configuredPath)
	}
	if !strings.Contains(source, `"external"`) {
		t.Fatalf("bundle source = %q, want external bundle", source)
	}
}

func TestAutoBundleFallsBackToAdjacentFile(t *testing.T) {
	directory := t.TempDir()
	executablePath := filepath.Join(directory, "counter.exe")
	if err := os.WriteFile(executablePath, []byte("host"), 0o600); err != nil {
		t.Fatal(err)
	}
	adjacentPath := filepath.Join(directory, "app.js")
	if err := os.WriteFile(adjacentPath, []byte(`globalThis.bundleSource = "adjacent";`), 0o600); err != nil {
		t.Fatal(err)
	}

	name, source, watchPath, err := resolveBundle(Bundle{}, true, executablePath)
	if err != nil {
		t.Fatal(err)
	}
	if name != adjacentPath || watchPath != adjacentPath {
		t.Fatalf("name = %q, watchPath = %q, want %q", name, watchPath, adjacentPath)
	}
	if !strings.Contains(source, `"adjacent"`) {
		t.Fatalf("bundle source = %q, want adjacent bundle", source)
	}
}

func TestEmbeddedBundle(t *testing.T) {
	name, source, watchPath, err := resolveBundle(BundleEmbedded("bundle();"), false, "unused.exe")
	if err != nil {
		t.Fatal(err)
	}
	if name != "app.js" || source != "bundle();" || watchPath != "" {
		t.Fatalf("name = %q, source = %q, watchPath = %q", name, source, watchPath)
	}
}

func TestWatchRequiresExternalBundle(t *testing.T) {
	executablePath := filepath.Join(t.TempDir(), "counter.exe")
	writeAppendedBundle(t, executablePath, "bundle();")
	for _, bundle := range []Bundle{BundleEmbedded("bundle();"), BundleAppended(), {}} {
		if _, _, _, err := resolveBundle(bundle, true, executablePath); err == nil {
			t.Fatalf("expected a watch error for bundle mode %d", bundle.mode)
		}
	}
}

func TestExplicitAppendedBundleRequiresBundle(t *testing.T) {
	executablePath := filepath.Join(t.TempDir(), "counter.exe")
	if err := os.WriteFile(executablePath, []byte("host"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := resolveBundle(BundleAppended(), false, executablePath); err == nil {
		t.Fatal("expected a missing appended bundle error")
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
