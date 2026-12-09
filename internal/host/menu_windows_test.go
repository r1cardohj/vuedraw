//go:build windows

package host

import (
	"strings"
	"testing"
)

func TestFormatWindowsAccelerator(t *testing.T) {
	if got := formatWindowsAccelerator("CmdOrCtrl+Shift+S"); got != "Ctrl+Shift+S" {
		t.Fatalf("got %q", got)
	}
	if got := formatWindowsAccelerator("Alt+F4"); got != "Alt+F4" {
		t.Fatalf("got %q", got)
	}
}

func TestWindowsMenuPaletteLightDefaults(t *testing.T) {
	p := windowsMenuPalette()
	if p.system {
		t.Skip("high contrast on")
	}
	if p.back != menuColorBack || p.hover != menuColorHover || p.hoverText != menuColorHoverText {
		t.Fatalf("unexpected palette: %+v", p)
	}
	if p.hover == 0x00F0F0F0 {
		t.Fatal("hover should be macOS-style blue, not Typora grey")
	}
	if p.secondary == p.text {
		t.Fatal("shortcuts should use a muted secondary color")
	}
	if menuItemHeight < 24 || menuSeparatorHeight < 5 {
		t.Fatalf("metrics too tight: item=%d sep=%d", menuItemHeight, menuSeparatorHeight)
	}
}

func TestIsSerifMenuFallback(t *testing.T) {
	for _, face := range []string{"", "SimSun", "NSimSun", "宋体", "Times New Roman"} {
		if !isSerifMenuFallback(face) {
			t.Fatalf("%q should be rejected as serif fallback", face)
		}
	}
	for _, face := range []string{"Segoe UI", "Microsoft YaHei UI", "Segoe UI Variable Text"} {
		if isSerifMenuFallback(face) {
			t.Fatalf("%q should be accepted as UI sans-serif", face)
		}
	}
	if !strings.Contains(strings.ToLower("SimSun"), "simsun") {
		t.Fatal("sanity")
	}
}
