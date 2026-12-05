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

func TestWallSpanPixelsMatchGAMEEXE_480700(t *testing.T) {
	// Original RGB555 pixels in a wall span lit by ColorLight.
	want := [...]uint16{0xc6, 0x112, 0x567, 0x9b3, 0xde9, 0xe54, 0x128a, 0x16c0, 0x140b, 0x1841, 0x188c, 0xdead}
	var source [len(want) - 1]uint16
	for i := range source {
		source[i] = uint16((i&31)<<10 | ((3*i+8)&31)<<5 | (17*i+9)&31)
	}
	light := [3]uint32{52736, 53504, 48640}
	var lightStep [3]uint32
	for i, step := range [...]int32{-713, -343, -675} {
		lightStep[i] = uint32(step)
	}
	var got [len(want)]uint16
	got[len(got)-1] = 0xdead
	shadeWallSpan_480700(got[:len(source)], source[:], light, lightStep)
	if got != want {
		t.Fatalf("shaded span = %04x, want %04x", got, want)
	}
}
