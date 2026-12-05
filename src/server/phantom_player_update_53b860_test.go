package server

import (
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
)

func TestPhantomPlayerUpdateDataNativeLayout53B860(t *testing.T) {
	wantSize := unsafe.Sizeof(uintptr(0)) + 8
	if got := unsafe.Offsetof(PhantomPlayerUpdateData{}.Target); got != 0 {
		t.Fatalf("Target offset = %d, want 0", got)
	}
	if got := unsafe.Offsetof(PhantomPlayerUpdateData{}.Position); got != unsafe.Sizeof(uintptr(0)) {
		t.Fatalf("Position offset = %d, want %d", got, unsafe.Sizeof(uintptr(0)))
	}
	if got := unsafe.Sizeof(PhantomPlayerUpdateData{}); got != wantSize {
		t.Fatalf("size = %d, want %d", got, wantSize)
	}

	target := new(Object)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(target)) <= math.MaxUint32 {
		t.Fatalf("target pointer = %p, want address above the PE32 range", target)
	}
	runtime.KeepAlive(target)
}

func TestPhantomPlayerUpdateNative53B860TracksTarget(t *testing.T) {
	target := &Object{
		WorldPosition:   types.Ptf(120, 250),
		FacingDirection: 200,
	}
	update := &PhantomPlayerUpdateData{
		Target:   target,
		Position: types.Ptf(100, 200),
	}
	source := &Object{
		NextPosition:        types.Ptf(-1, -2),
		NextFacingDirection: 17,
		UpdateData:          unsafe.Pointer(update),
	}
	deleted := false

	phantomPlayerUpdateNative53B860(source, func(*Object) { deleted = true })

	if deleted {
		t.Fatal("phantom was deleted inside the 400-unit radius")
	}
	if source.NextPosition != update.Position {
		t.Fatalf("NewPos = %v, want %v", source.NextPosition, update.Position)
	}
	if source.NextFacingDirection != 72 {
		t.Fatalf("Direction2 = %d, want 72", source.NextFacingDirection)
	}
	runtime.KeepAlive(target)
	runtime.KeepAlive(update)
}

func TestPhantomPlayerUpdateNative53B860KeepsExactBoundary(t *testing.T) {
	target := &Object{WorldPosition: types.Ptf(500, 200), FacingDirection: 255}
	update := &PhantomPlayerUpdateData{Target: target, Position: types.Ptf(100, 200)}
	source := &Object{UpdateData: unsafe.Pointer(update)}
	deleted := false

	phantomPlayerUpdateNative53B860(source, func(*Object) { deleted = true })

	if deleted || source.NextPosition != update.Position || source.NextFacingDirection != 127 {
		t.Fatalf("deleted/NewPos/Direction2 = %t/%v/%d, want false/%v/127", deleted, source.NextPosition, source.NextFacingDirection, update.Position)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(update.Target)) <= math.MaxUint32 {
		t.Fatalf("target pointer = %p, want address above the PE32 range", update.Target)
	}
	runtime.KeepAlive(target)
	runtime.KeepAlive(update)
}

func TestPhantomPlayerUpdateNative53B860DeletesOutsideRadius(t *testing.T) {
	target := &Object{WorldPosition: types.Ptf(501, 200), FacingDirection: 90}
	update := &PhantomPlayerUpdateData{Target: target, Position: types.Ptf(100, 200)}
	source := &Object{
		NextPosition:        types.Ptf(7, 8),
		NextFacingDirection: 33,
		UpdateData:          unsafe.Pointer(update),
	}
	var deleted *Object

	phantomPlayerUpdateNative53B860(source, func(obj *Object) { deleted = obj })

	if deleted != source {
		t.Fatalf("deleted = %p, want %p", deleted, source)
	}
	if source.NextPosition != (types.Ptf(7, 8)) || source.NextFacingDirection != 33 {
		t.Fatalf("state changed to NewPos=%v Direction2=%d", source.NextPosition, source.NextFacingDirection)
	}
	runtime.KeepAlive(target)
	runtime.KeepAlive(update)
}

func TestPhantomPlayerUpdateNative53B860DeletesNaNDistance(t *testing.T) {
	// Historical test identity retained. Complete original 0053B860 keeps
	// the unordered distance and writes 7fc00000/43480000 with direction 0080.
	target := &Object{WorldPosition: types.Ptf(float32(math.NaN()), 200)}
	update := &PhantomPlayerUpdateData{Target: target, Position: types.Ptf(100, 200)}
	source := &Object{
		NextPosition:        types.Ptf(7, 8),
		NextFacingDirection: 33,
		UpdateData:          unsafe.Pointer(update),
	}
	var deleted *Object

	phantomPlayerUpdateNative53B860(source, func(obj *Object) { deleted = obj })

	if deleted != nil {
		t.Fatalf("deleted = %p, want nil for the original unordered gate", deleted)
	}
	if math.Float32bits(source.NextPosition.X) != 0x7fc00000 || math.Float32bits(source.NextPosition.Y) != 0x43480000 || source.NextFacingDirection != 128 {
		t.Fatalf("original unordered state differs: NewPos=%v Direction2=%d", source.NextPosition, source.NextFacingDirection)
	}
	runtime.KeepAlive(target)
	runtime.KeepAlive(update)
}

func TestPhantomPlayerUpdateNative53B860DeletesInvalidTrackingData(t *testing.T) {
	for _, tc := range []struct {
		name   string
		update *PhantomPlayerUpdateData
	}{
		{name: "missing update data"},
		{name: "missing target", update: new(PhantomPlayerUpdateData)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := new(Object)
			if tc.update != nil {
				source.UpdateData = unsafe.Pointer(tc.update)
			}
			var deleted *Object
			phantomPlayerUpdateNative53B860(source, func(obj *Object) { deleted = obj })
			if deleted != source {
				t.Fatalf("deleted = %p, want %p", deleted, source)
			}
			runtime.KeepAlive(tc.update)
		})
	}
}

func TestPhantomPlayerUpdate53B860NilSource(t *testing.T) {
	called := false
	new(Server).PhantomPlayerUpdate53B860(nil, PhantomPlayerUpdateRuntime53B860{
		DelayedDelete: func(*Object) { called = true },
	})
	if called {
		t.Fatal("nil source reached delayed delete")
	}
}
