package server

import (
	"testing"
	"unsafe"
)

func TestDecayNativeLayout511660(t *testing.T) {
	want := map[string]uintptr{
		"Object.ObjFlags":       16,
		"Object.Field5":         20,
		"Object.Field34":        136,
		"Object.ShadowNextPE32": 468,
		"Object.InvHolder":      492,
	}
	if unsafe.Sizeof(uintptr(0)) == 8 {
		want = map[string]uintptr{
			"Object.ObjFlags":       20,
			"Object.Field5":         24,
			"Object.Field34":        140,
			"Object.ShadowNextPE32": 484,
			"Object.InvHolder":      520,
		}
	}
	got := map[string]uintptr{
		"Object.ObjFlags":       unsafe.Offsetof(Object{}.ObjFlags),
		"Object.Field5":         unsafe.Offsetof(Object{}.XStatusFlags),
		"Object.Field34":        unsafe.Offsetof(Object{}.StateFrame),
		"Object.ShadowNextPE32": unsafe.Offsetof(Object{}.ShadowNextPE32),
		"Object.InvHolder":      unsafe.Offsetof(Object{}.InvHolder),
	}
	for name, expected := range want {
		if got[name] != expected {
			t.Fatalf("%s offset = %d, want %d", name, got[name], expected)
		}
	}
}

func TestDecayNativeSetTime511660UsesSidecarAndStableEqualOrder(t *testing.T) {
	s := &Server{}
	s.SetFrame(100)
	first := &Object{ShadowNextPE32: 0x11111111}
	second := &Object{ShadowNextPE32: 0x22222222}
	equal := &Object{ShadowNextPE32: 0x33333333}

	if got := s.DecaySetTime511660(first, 5); got != decayListedFlag511660 {
		t.Fatalf("first result = %08x", got)
	}
	if got := s.DecaySetTime511660(second, 3); got != decayListedFlag511660 {
		t.Fatalf("second result = %08x", got)
	}
	if got := s.DecaySetTime511660(equal, 5); got != decayListedFlag511660 {
		t.Fatalf("equal result = %08x", got)
	}
	if s.decay.head != second || s.decay.next[second] != first || s.decay.next[first] != equal || s.decay.next[equal] != nil {
		t.Fatalf("order = %p -> %p -> %p -> %p", s.decay.head, s.decay.next[second], s.decay.next[first], s.decay.next[equal])
	}
	if first.StateFrame != 105 || second.StateFrame != 103 || equal.StateFrame != 105 {
		t.Fatalf("deadlines = %d/%d/%d", first.StateFrame, second.StateFrame, equal.StateFrame)
	}
	if first.ShadowNextPE32 != 0x11111111 || second.ShadowNextPE32 != 0x22222222 || equal.ShadowNextPE32 != 0x33333333 {
		t.Fatalf("ABI32 shared fields changed: %08x/%08x/%08x", first.ShadowNextPE32, second.ShadowNextPE32, equal.ShadowNextPE32)
	}

	s.SetFrame(102)
	s.DecaySetTime511660(equal, 0)
	if s.decay.head != equal || s.decay.next[equal] != second || s.decay.next[second] != first || s.decay.next[first] != nil {
		t.Fatalf("rescheduled order = %p -> %p -> %p -> %p", s.decay.head, s.decay.next[equal], s.decay.next[second], s.decay.next[first])
	}
	if equal.StateFrame != 102 || uint32(equal.ObjFlags)&decayListedFlag511660 == 0 {
		t.Fatalf("rescheduled state = deadline %d flags %08x", equal.StateFrame, uint32(equal.ObjFlags))
	}
}

func TestDecayNativeSetTime511660ShadowObjectIsUntouched(t *testing.T) {
	s := &Server{}
	s.SetFrame(50)
	obj := &Object{ObjFlags: 0x00010040, StateFrame: 17, ShadowNextPE32: 0xdeadbeef}
	if got := s.DecaySetTime511660(obj, 100); got != 0x00010040 {
		t.Fatalf("result = %08x", got)
	}
	if s.decay.head != nil || obj.StateFrame != 17 || obj.ShadowNextPE32 != 0xdeadbeef {
		t.Fatalf("shadow object changed: head %p deadline %d shadow link %08x", s.decay.head, obj.StateFrame, obj.ShadowNextPE32)
	}
}

func TestDecayNativeTick511750RemovesHeldDeletesDueAndStopsAtFuture(t *testing.T) {
	s := &Server{}
	s.SetFrame(10)
	owner := &Object{}
	held := &Object{InvHolder: owner, ShadowNextPE32: 0x11111111}
	due := &Object{XStatusFlags: 0x12340001, ShadowNextPE32: 0x22222222}
	future := &Object{ShadowNextPE32: 0x33333333}

	s.DecaySetTime511660(held, 0)
	s.DecaySetTime511660(due, 0)
	s.DecaySetTime511660(future, 5)
	var deleted []*Object
	s.DecayTick511750(func(obj *Object) {
		deleted = append(deleted, obj)
		// The scan must continue through the next pointer cached before this
		// callback, not through a callback mutation of the sidecar.
		s.decay.next[obj] = held
	})

	if len(deleted) != 1 || deleted[0] != due {
		t.Fatalf("deleted = %p, want [%p]", deleted, due)
	}
	if uint32(held.ObjFlags)&decayListedFlag511660 != 0 || uint32(due.ObjFlags)&decayListedFlag511660 != 0 {
		t.Fatalf("removed flags = %08x/%08x", uint32(held.ObjFlags), uint32(due.ObjFlags))
	}
	if due.XStatusFlags != 0x12340081 {
		t.Fatalf("due delete flags = %08x", due.XStatusFlags)
	}
	if s.decay.head != future || uint32(future.ObjFlags)&decayListedFlag511660 == 0 {
		t.Fatalf("future state = head %p flags %08x", s.decay.head, uint32(future.ObjFlags))
	}
	if held.ShadowNextPE32 != 0x11111111 || due.ShadowNextPE32 != 0x22222222 || future.ShadowNextPE32 != 0x33333333 {
		t.Fatalf("ABI32 shared fields changed: %08x/%08x/%08x", held.ShadowNextPE32, due.ShadowNextPE32, future.ShadowNextPE32)
	}
}

func TestDecayNativeDestroy5117B0ClearsListAndListedBits(t *testing.T) {
	s := &Server{}
	first := &Object{ShadowNextPE32: 0x11111111}
	second := &Object{ShadowNextPE32: 0x22222222}
	s.DecaySetTime511660(first, 1)
	s.DecaySetTime511660(second, 2)

	s.DecayDestroy5117B0()
	if s.decay.head != nil || uint32(first.ObjFlags)&decayListedFlag511660 != 0 || uint32(second.ObjFlags)&decayListedFlag511660 != 0 {
		t.Fatalf("destroy state = head %p flags %08x/%08x", s.decay.head, uint32(first.ObjFlags), uint32(second.ObjFlags))
	}
	if len(s.decay.next) != 0 {
		t.Fatal("map teardown retained decay links")
	}
	if first.ShadowNextPE32 != 0x11111111 || second.ShadowNextPE32 != 0x22222222 {
		t.Fatalf("ABI32 shared fields changed: %08x/%08x", first.ShadowNextPE32, second.ShadowNextPE32)
	}
}
