//go:build cgo

package legacy

import (
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestPauseFXStartExport57AF30PreservesNativePointerAndMode(t *testing.T) {
	unit := new(server.Object)
	var (
		gotUnit *server.Object
		gotMode int32
		calls   int
	)
	old := pauseFXStartCall57AF30
	pauseFXStartCall57AF30 = func(unit *server.Object, mode int32) {
		gotUnit = unit
		gotMode = mode
		calls++
	}
	t.Cleanup(func() { pauseFXStartCall57AF30 = old })

	var pin runtime.Pinner
	pin.Pin(unit)
	defer pin.Unpin()
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(unit)) <= math.MaxUint32 {
		t.Fatalf("unit pointer = %p, want native address above 4 GiB", unit)
	}

	pauseFXStartExportCall57AF30(unit, math.MinInt32)
	if calls != 1 || gotUnit != unit || gotMode != math.MinInt32 {
		t.Fatalf("C export = calls %d, unit %p, mode %d; want 1, %p, %d", calls, gotUnit, gotMode, unit, int32(math.MinInt32))
	}
	runtime.KeepAlive(unit)
}
