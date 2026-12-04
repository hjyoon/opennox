package server

import (
	"sync/atomic"
	"testing"
	"unsafe"
)

func newMoverStateServer(t *testing.T) *Server {
	t.Helper()
	handle := atomic.AddUintptr(&serverLast, 1)
	s := &Server{handle: handle}
	s.Objs.init(handle)
	servers.Store(handle, s)
	t.Cleanup(func() { servers.Delete(handle) })
	return s
}

func TestMoverUpdateDataLayoutAndNativePointerIdentity(t *testing.T) {
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{name: "size", got: unsafe.Sizeof(MoverUpdateData{}), want: 36},
		{name: "MovementState", got: unsafe.Offsetof(MoverUpdateData{}.MovementState), want: 0},
		{name: "SpeedUnitsBits", got: unsafe.Offsetof(MoverUpdateData{}.SpeedUnitsBits), want: 4},
		{name: "StartWaypointIndex", got: unsafe.Offsetof(MoverUpdateData{}.StartWaypointIndex), want: 8},
		{name: "DestinationWaypointPointerPE32", got: unsafe.Offsetof(MoverUpdateData{}.DestinationWaypointPointerPE32), want: 12},
		{name: "DestinationWaypointIndex", got: unsafe.Offsetof(MoverUpdateData{}.DestinationWaypointIndex), want: 16},
		{name: "PreviousWaypointPointerPE32", got: unsafe.Offsetof(MoverUpdateData{}.PreviousWaypointPointerPE32), want: 20},
		{name: "PreviousWaypointIndex", got: unsafe.Offsetof(MoverUpdateData{}.PreviousWaypointIndex), want: 24},
		{name: "TargetObjectPointerPE32", got: unsafe.Offsetof(MoverUpdateData{}.TargetObjectPointerPE32), want: 28},
		{name: "TargetExtent", got: unsafe.Offsetof(MoverUpdateData{}.TargetExtent), want: 32},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("Mover update-data %s = %d, want %d", check.name, check.got, check.want)
		}
	}

	s := newMoverStateServer(t)
	entryData := &MoverUpdateData{
		MovementState:                  0x7d,
		SpeedUnitsBits:                 1.25,
		StartWaypointIndex:             -7,
		DestinationWaypointPointerPE32: 0xffffffff,
		DestinationWaypointIndex:       0x11223344,
		PreviousWaypointPointerPE32:    0xeeeeeeee,
		PreviousWaypointIndex:          0x55667788,
		TargetObjectPointerPE32:        0xdddddddd,
		TargetExtent:                   0x99aabbcc,
	}
	liveData := &MoverUpdateData{DestinationWaypointIndex: 2, PreviousWaypointIndex: 3, TargetExtent: 4}
	obj := &Object{UpdateData: unsafe.Pointer(entryData), serverHandle: s.handle}
	waypoint3 := &Waypoint{Index: 0x01020304}
	waypoint5 := &Waypoint{Index: 0x05060708}
	target := &Object{serverHandle: s.handle}

	obj.SetMoverWaypointFor(entryData, 3, waypoint3)
	obj.SetMoverWaypointFor(entryData, 5, waypoint5)
	obj.SetMoverTargetFor(entryData, target)
	if entryData.DestinationWaypointPointerPE32 != 0 || entryData.PreviousWaypointPointerPE32 != 0 || entryData.TargetObjectPointerPE32 != 0 {
		t.Fatalf("entry PE32 slots = %#x/%#x/%#x, want zero", entryData.DestinationWaypointPointerPE32, entryData.PreviousWaypointPointerPE32, entryData.TargetObjectPointerPE32)
	}
	if entryData.MovementState != 0x7d || entryData.SpeedUnitsBits != 1.25 || entryData.StartWaypointIndex != -7 ||
		entryData.DestinationWaypointIndex != 0x11223344 || entryData.PreviousWaypointIndex != 0x55667788 || entryData.TargetExtent != 0x99aabbcc {
		t.Fatalf("fixed fields changed while binding native pointers: %+v", *entryData)
	}
	if got := obj.MoverWaypointFor(entryData, 3); got != waypoint3 {
		t.Fatalf("slot-3 waypoint = %p, want %p", got, waypoint3)
	}
	if got := obj.MoverWaypointFor(entryData, 5); got != waypoint5 {
		t.Fatalf("slot-5 waypoint = %p, want %p", got, waypoint5)
	}
	if got := obj.MoverTargetFor(entryData); got != target {
		t.Fatalf("target = %p, want %p", got, target)
	}

	obj.UpdateData = unsafe.Pointer(liveData)
	if obj.MoverWaypointFor(liveData, 3) != nil || obj.MoverTarget() != nil {
		t.Fatal("replacement update data inherited stale native pointers")
	}
	obj.SetMoverWaypointFor(liveData, 3, waypoint5)
	if liveData.DestinationWaypointPointerPE32 != 0 || liveData.PreviousWaypointPointerPE32 != 0 || liveData.TargetObjectPointerPE32 != 0 ||
		liveData.DestinationWaypointIndex != 2 || liveData.PreviousWaypointIndex != 3 || liveData.TargetExtent != 4 {
		t.Fatalf("live PE32/fixed fields = %#x/%#x/%#x/%#x/%#x/%#x",
			liveData.DestinationWaypointPointerPE32, liveData.PreviousWaypointPointerPE32, liveData.TargetObjectPointerPE32,
			liveData.DestinationWaypointIndex, liveData.PreviousWaypointIndex, liveData.TargetExtent)
	}
	if obj.MoverWaypointFor(entryData, 3) != nil || obj.MoverTargetFor(entryData) != nil {
		t.Fatal("replacing update-data identity retained stale native pointers")
	}

	standaloneData := &MoverUpdateData{DestinationWaypointPointerPE32: 1, PreviousWaypointPointerPE32: 2, TargetObjectPointerPE32: 3, TargetExtent: 4}
	standalone := &Object{UpdateData: unsafe.Pointer(standaloneData)}
	standalone.SetMoverWaypointFor(standaloneData, 5, waypoint5)
	standalone.SetMoverTarget(target)
	if standaloneData.DestinationWaypointPointerPE32 != 1 || standaloneData.PreviousWaypointPointerPE32 != 0 || standaloneData.TargetObjectPointerPE32 != 0 ||
		standaloneData.TargetExtent != 4 || standalone.MoverTarget() != nil {
		t.Fatalf("standalone PE32/native state = %#x/%#x/%#x/%#x/%p",
			standaloneData.DestinationWaypointPointerPE32, standaloneData.PreviousWaypointPointerPE32, standaloneData.TargetObjectPointerPE32,
			standaloneData.TargetExtent, standalone.MoverTarget())
	}
}

func TestMoverWaypointSlotRejectsUnknownField(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("unknown waypoint slot did not panic")
		}
	}()
	(&Object{}).SetMoverWaypointFor(&MoverUpdateData{}, 4, nil)
}
