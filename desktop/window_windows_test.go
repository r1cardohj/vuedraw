//go:build windows

package main

import "testing"

func TestVirtualKeyName(t *testing.T) {
	tests := []struct {
		key  uintptr
		want string
	}{
		{key: 0x08, want: "Backspace"},
		{key: 0x0d, want: "Enter"},
		{key: 0x23, want: "End"},
		{key: 0x24, want: "Home"},
		{key: 0x25, want: "ArrowLeft"},
		{key: 0x27, want: "ArrowRight"},
		{key: 0x2e, want: "Delete"},
		{key: 0x41, want: ""},
	}

	for _, test := range tests {
		if got := virtualKeyName(test.key); got != test.want {
			t.Errorf("virtualKeyName(%#x) = %q, want %q", test.key, got, test.want)
		}
	}
}
