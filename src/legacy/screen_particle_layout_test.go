//go:build !server

package legacy

import (
	"testing"
	"unsafe"
)

func TestScreenParticleNativeLayout(t *testing.T) {
	var p ScreenParticle
	word := unsafe.Sizeof(uintptr(0))
	radius := uintptr(40)
	next := uintptr(44)
	size := uintptr(52)
	if word == 8 {
		radius = 44
		next = 48
		size = 64
	}
	tests := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{name: "PaletteIndex", got: unsafe.Offsetof(p.PaletteIndex), want: word},
		{name: "RadiusPixels", got: unsafe.Offsetof(p.RadiusPixels), want: radius},
		{name: "ResizeCountdown", got: unsafe.Offsetof(p.ResizeCountdown), want: radius + 1},
		{name: "ResizeMode", got: unsafe.Offsetof(p.ResizeMode), want: radius + 2},
		{name: "ResizeInterval", got: unsafe.Offsetof(p.ResizeInterval), want: radius + 3},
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
