package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
)

func TestBreakUpdate53DB30TransitionsAndNativePointer(t *testing.T) {
	s := new(Server)
	s.SetFrame(math.MaxUint32 - 5)
	s.SetTickRate(4)

	source := &Object{
		ObjClass:     object.ClassImmobile,
		ObjFlags:     0x8000,
		XStatusFlags: 0x102,
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(source)) <= math.MaxUint32 {
		t.Fatalf("source pointer = %p, want address above the ABI32 range", source)
	}
	s.BreakUpdate53DB30(source)
	if source.XStatusFlags != 0x104 || source.ObjFlags != 0x8040 || source.StateFrame != 2 {
		t.Fatalf("opening state = (%#x, %#x, %d), want (0x104, 0x8040, 2)", source.XStatusFlags, source.ObjFlags, source.StateFrame)
	}

	// The middle phase uses a strict greater-than comparison.
	s.SetFrame(2)
	s.BreakUpdate53DB30(source)
	if source.XStatusFlags != 0x104 {
		t.Fatalf("at deadline status = %#x, want 0x104", source.XStatusFlags)
	}
	s.SetFrame(3)
	s.BreakUpdate53DB30(source)
	if source.XStatusFlags != 0x108 {
		t.Fatalf("after deadline status = %#x, want 0x108", source.XStatusFlags)
	}

	s.Objs.AddToUpdatable(source)
	s.BreakUpdate53DB30(source)
	if source.InUpdateList != 0 || s.Objs.UpdatableList != nil {
		t.Fatalf("terminal source remained updatable: %d/%p", source.InUpdateList, s.Objs.UpdatableList)
	}
}

func TestBreakUpdate53DB30BitPriorityAndFlagGate(t *testing.T) {
	s := new(Server)
	s.SetFrame(100)
	s.SetTickRate(30)

	withoutFlag := &Object{ObjClass: object.ClassImmobile, XStatusFlags: 0x2}
	s.BreakUpdate53DB30(withoutFlag)
	if withoutFlag.XStatusFlags != 0x2 || withoutFlag.StateFrame != 0 {
		t.Fatalf("opening without flag = (%#x, %d), want (0x2, 0)", withoutFlag.XStatusFlags, withoutFlag.StateFrame)
	}

	// Bit 2 wins over bit 4, matching the original if/else-if chain.
	priority := &Object{ObjClass: object.ClassImmobile, ObjFlags: 0x8000, XStatusFlags: 0x6}
	s.BreakUpdate53DB30(priority)
	if priority.XStatusFlags != 0x4 || priority.StateFrame != 160 {
		t.Fatalf("priority state = (%#x, %d), want (0x4, 160)", priority.XStatusFlags, priority.StateFrame)
	}
	s.BreakUpdate53DB30(nil)
}

func TestBreakAndRemoveUpdate53DC30ExactStates(t *testing.T) {
	s := new(Server)
	s.SetFrame(100)
	s.SetTickRate(30)

	// This updater switches on the whole word: extra bits suppress every case.
	extraBits := &Object{ObjClass: object.ClassImmobile, ObjFlags: 0x8000, XStatusFlags: 0x102}
	s.BreakAndRemoveUpdate53DC30(extraBits, BreakAndRemoveUpdateRuntime53DC30{})
	if extraBits.XStatusFlags != 0x102 || extraBits.StateFrame != 0 || extraBits.ObjFlags != 0x8000 {
		t.Fatalf("extra-bit state changed: (%#x, %d, %#x)", extraBits.XStatusFlags, extraBits.StateFrame, extraBits.ObjFlags)
	}

	source := &Object{ObjClass: object.ClassImmobile, ObjFlags: 0x8000, XStatusFlags: 0x2}
	s.BreakAndRemoveUpdate53DC30(source, BreakAndRemoveUpdateRuntime53DC30{})
	if source.XStatusFlags != 0x4 || source.StateFrame != 160 || source.ObjFlags != 0x8040 {
		t.Fatalf("opening state = (%#x, %d, %#x), want (0x4, 160, 0x8040)", source.XStatusFlags, source.StateFrame, source.ObjFlags)
	}
	s.SetFrame(160)
	s.BreakAndRemoveUpdate53DC30(source, BreakAndRemoveUpdateRuntime53DC30{})
	if source.XStatusFlags != 0x4 {
		t.Fatalf("at deadline status = %#x, want 0x4", source.XStatusFlags)
	}
	s.SetFrame(161)
	s.BreakAndRemoveUpdate53DC30(source, BreakAndRemoveUpdateRuntime53DC30{})
	if source.XStatusFlags != 0x8 {
		t.Fatalf("after deadline status = %#x, want 0x8", source.XStatusFlags)
	}

	s.Objs.AddToUpdatable(source)
	var deleted *Object
	s.BreakAndRemoveUpdate53DC30(source, BreakAndRemoveUpdateRuntime53DC30{
		DelayedDelete: func(got *Object) { deleted = got },
	})
	if source.InUpdateList != 0 || s.Objs.UpdatableList != nil || deleted != source {
		t.Fatalf("terminal state = updatable %d/%p, deleted %p; want removed and %p", source.InUpdateList, s.Objs.UpdatableList, deleted, source)
	}
}

func TestBreakAndRemoveUpdate53DC30MissingDeleteStillRemoves(t *testing.T) {
	s := new(Server)
	source := &Object{XStatusFlags: 0x8}
	s.Objs.AddToUpdatable(source)
	s.BreakAndRemoveUpdate53DC30(source, BreakAndRemoveUpdateRuntime53DC30{})
	if source.InUpdateList != 0 || s.Objs.UpdatableList != nil {
		t.Fatalf("source remained updatable: %d/%p", source.InUpdateList, s.Objs.UpdatableList)
	}
	s.BreakAndRemoveUpdate53DC30(nil, BreakAndRemoveUpdateRuntime53DC30{
		DelayedDelete: func(*Object) { t.Fatal("nil source reached deletion") },
	})
}
