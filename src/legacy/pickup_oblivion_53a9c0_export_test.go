package legacy

import (
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestPickupOblivionExport53A9C0PreservesNativePointersFourArgumentsAndResult(t *testing.T) {
	owner, freeOwner := alloc.NewHigh(server.Object{})
	defer freeOwner()
	item, freeItem := alloc.NewHigh(server.Object{})
	defer freeItem()

	if unsafe.Sizeof(uintptr(0)) == 8 {
		for index, pointer := range []unsafe.Pointer{unsafe.Pointer(owner), unsafe.Pointer(item)} {
			if uintptr(pointer) <= math.MaxUint32 {
				t.Fatalf("pointer %d = %p, want native high address", index, pointer)
			}
		}
	}

	old := Nox_xxx_pickupOblivion_53A9C0
	t.Cleanup(func() { Nox_xxx_pickupOblivion_53A9C0 = old })
	calls := 0
	Nox_xxx_pickupOblivion_53A9C0 = func(gotOwner, gotItem *server.Object, arg3, arg4 int32) int32 {
		calls++
		if gotOwner != owner || gotItem != item {
			t.Fatalf("objects = %p/%p, want %p/%p", gotOwner, gotItem, owner, item)
		}
		switch calls {
		case 1:
			if arg3 != math.MinInt32 || arg4 != math.MaxInt32 {
				t.Fatalf("first scalars = %d/%d", arg3, arg4)
			}
			return math.MinInt32
		case 2:
			if arg3 != -17 || arg4 != -23 {
				t.Fatalf("second scalars = %d/%d", arg3, arg4)
			}
			return math.MaxInt32
		default:
			t.Fatalf("unexpected call %d", calls)
			return 0
		}
	}

	if got := pickupOblivionExportCall53A9C0(owner, item, math.MinInt32, math.MaxInt32); got != math.MinInt32 {
		t.Fatalf("first result = %d, want %d", got, int32(math.MinInt32))
	}
	if got := pickupOblivionExportCall53A9C0(owner, item, -17, -23); got != math.MaxInt32 {
		t.Fatalf("second result = %d, want %d", got, int32(math.MaxInt32))
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
	runtime.KeepAlive(owner)
	runtime.KeepAlive(item)
}

func TestPickupOblivionRegistration53A9C0UsesExactFourArgumentCallback(t *testing.T) {
	owner := &server.Object{UpdateData: unsafe.Pointer(new(uint64))}
	item := &server.Object{UpdateData: unsafe.Pointer(new(uint64))}

	pickup, ok := server.ObjectPickupHandler("OblivionPickup")
	if !ok || pickup.Ptr == nil {
		t.Fatal("OblivionPickup callback is not registered")
	}
	old := Nox_xxx_pickupOblivion_53A9C0
	t.Cleanup(func() { Nox_xxx_pickupOblivion_53A9C0 = old })
	Nox_xxx_pickupOblivion_53A9C0 = func(gotOwner, gotItem *server.Object, arg3, arg4 int32) int32 {
		if gotOwner != owner || gotItem != item {
			t.Fatalf("objects = %p/%p, want %p/%p", gotOwner, gotItem, owner, item)
		}
		if arg3 != math.MinInt32 || arg4 != math.MaxInt32 {
			t.Fatalf("scalars = %d/%d", arg3, arg4)
		}
		return math.MinInt32
	}

	if got := pickup.CallInt32(owner, item, math.MinInt32, math.MaxInt32); got != math.MinInt32 {
		t.Fatalf("callback result = %d, want %d", got, int32(math.MinInt32))
	}
	if !pickup.Get()(owner, item, math.MinInt32, math.MaxInt32) {
		t.Fatal("boolean dispatch rejected a nonzero result")
	}
	runtime.KeepAlive(owner)
	runtime.KeepAlive(item)
}
