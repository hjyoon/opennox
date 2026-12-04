//go:build !server

package legacy

import (
	"testing"
	"unsafe"
)

func TestScreenParticleNativeLayout(t *testing.T) {
	var p ScreenParticle
	word := unsafe.Sizeof(uintptr(0))
	radiusAnimation := uintptr(40)
	next := uintptr(44)
	size := uintptr(52)
	if word == 8 {
		radiusAnimation = 44
		next = 48
		size = 64
	}
	tests := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{name: "PaletteIndex", got: unsafe.Offsetof(p.PaletteIndex), want: word},
		{name: "RadiusAnimation", got: unsafe.Offsetof(p.RadiusAnimation), want: radiusAnimation},
		{name: "Next", got: unsafe.Offsetof(p.Next), want: next},
		{name: "Previous", got: unsafe.Offsetof(p.Previous), want: next + word},
		{name: "sizeof", got: unsafe.Sizeof(p), want: size},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("ScreenParticle %s = %d, want %d", tt.name, tt.got, tt.want)
		}
	}
}
