//go:build windows

package host

import "testing"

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
	if p.back != menuColorBack || p.hover != menuColorHover {
		t.Fatalf("unexpected palette: %+v", p)
	}
	if p.secondary == p.text {
		t.Fatal("shortcuts should use a muted secondary color")
	}
	if menuItemHeight < 24 || menuSeparatorHeight < 5 {
		t.Fatalf("metrics too tight: item=%d sep=%d", menuItemHeight, menuSeparatorHeight)
	}
}
