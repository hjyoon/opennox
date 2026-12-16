package legacy

import "testing"

func TestWallSpanShadingAdvancesLight(t *testing.T) {
	src := [4]uint16{0xffff, 0xffff, 0xffff, 0xffff}
	dst := [4]uint16{0, 0, 0, 0xdead}
	light := [3]uint32{0x4000, 0x8000, 0xc000}
	step := [3]uint32{0x4000, 0x4000, 0}

	ShadeWallSpan_480860(dst[:], src[:], 3, light[:], step[:])

	if want := [4]uint16{0x1df7, 0x3ef7, 0x5ff7, 0xdead}; dst != want {
		t.Errorf("shaded span = %04x, want %04x", dst, want)
	}
	if want := [3]uint32{0x10000, 0x14000, 0xc000}; light != want {
		t.Errorf("advanced light = %x, want %x", light, want)
	}
}
