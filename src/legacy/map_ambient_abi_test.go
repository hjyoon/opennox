//go:build cgo

package legacy

import (
	"testing"
	"unsafe"
)

func TestNativeMapAmbientColorPointerUsesSharedStorage(t *testing.T) {
	old := MapAmbientColor_469BB0()
	t.Cleanup(func() { SetMapAmbientColor_469B90(old) })
	color := (*[3]uint32)(unsafe.Pointer(nox_xxx_getAmbientColor_469BB0()))
	SetMapAmbientColor_469B90([3]uint32{37, 11, 203})
	if got := *color; got != MapAmbientColor_469BB0() {
		t.Fatalf("native color = %v, live color = %v", got, MapAmbientColor_469BB0())
	}
	color[2] = 222
	if got := MapAmbientColor_469BB0()[2]; got != 222 {
		t.Fatalf("native write left the blue channel at %d", got)
	}
}
