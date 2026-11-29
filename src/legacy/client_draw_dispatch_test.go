//go:build cgo

package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

func TestDefaultDrawableCallDrawGoAndCABI(t *testing.T) {
	addr := Get_nox_thing_debug_draw()
	if client.ThingDrawDefault != addr {
		t.Fatalf("default draw address = %p, want %p", client.ThingDrawDefault, addr)
	}
	vp := &noxrender.Viewport{}
	dr := &client.Drawable{DrawFuncPtr: addr}
	previous := Nox_thing_debug_draw
	t.Cleanup(func() { Nox_thing_debug_draw = previous })
	const result = -1 << 31
	Nox_thing_debug_draw = func(gotVP *noxrender.Viewport, gotDR *client.Drawable) int {
		if gotVP != vp || gotDR != dr {
			t.Errorf("wrong draw arguments: %p, %p", gotVP, gotDR)
		}
		return result
	}
	if got := ccall.CallIntPtr2(addr, vp.C(), dr.C()); got != result {
		t.Fatalf("C draw result = %d, want %d", got, result)
	}
	data := 42
	dr.DrawData = unsafe.Pointer(&data)
	if got := dr.CallDraw(vp); got != result {
		t.Fatalf("Go draw result = %d, want %d", got, result)
	}
}
