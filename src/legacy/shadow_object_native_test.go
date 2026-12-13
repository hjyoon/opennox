//go:build cgo

package legacy

import (
	"container/list"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestShadowObjectNativeCEntries(t *testing.T) {
	old := shadowObjectList_75070C
	shadowObjectList_75070C = list.New()
	t.Cleanup(func() { shadowObjectList_75070C = old })
	var objs [4]*server.Object
	for i := range objs {
		obj, free := alloc.NewHigh(server.Object{})
		t.Cleanup(free)
		objs[i] = obj
		obj.ObjFlags = object.FlagActive
		obj.ShadowNextPE32, obj.ShadowPrevPE32 = 17, 18
	}
	first, middle, last, skipped := objs[0], objs[1], objs[2], objs[3]
	check := func(obj *server.Object, flags object.Flags, a, b uint32) {
		t.Helper()
		if obj.ObjFlags != flags || obj.ShadowNextPE32 != a || obj.ShadowPrevPE32 != b {
			t.Fatalf("object %p holds flags %#x and fields %d/%d, want %#x and %d/%d",
				obj, obj.ObjFlags, obj.ShadowNextPE32, obj.ShadowPrevPE32, flags, a, b)
		}
	}
	order := func(want ...*server.Object) {
		t.Helper()
		if shadowObjectList_75070C.Len() != len(want) {
			t.Fatalf("shadow list length %d, want %d", shadowObjectList_75070C.Len(), len(want))
		}
		link := shadowObjectList_75070C.Front()
		for i, obj := range want {
			if got := link.Value; got != obj {
				t.Fatalf("shadow list member %d = %p, want %p", i, got, obj)
			}
			link = link.Next()
		}
	}
	skipped.ObjFlags |= object.FlagTransient
	if got := addObjectShadowC(skipped); got != unsafe.Pointer(skipped) {
		t.Fatalf("transient add returned %p, want %p", got, skipped)
	}
	check(skipped, object.FlagActive|object.FlagTransient, 17, 18)
	order()
	for _, obj := range objs[:3] {
		if got := addObjectShadowC(obj); got != unsafe.Pointer(obj) {
			t.Fatalf("add returned %p, want %p", got, obj)
		}
		check(obj, object.FlagActive|object.FlagShadow, 0, 0)
	}
	order(last, middle, first)
	middle.ShadowNextPE32, middle.ShadowPrevPE32 = 23, 24
	AddObjectShadow_4DA9A0(middle)
	check(middle, object.FlagActive|object.FlagShadow, 23, 24)
	order(last, middle, first)
	for _, obj := range []*server.Object{middle, first, last} {
		previousNext, previousPrev := obj.ShadowNextPE32, obj.ShadowPrevPE32
		if got := removeObjectShadowC(obj); got != unsafe.Pointer(obj) {
			t.Fatalf("remove returned %p, want %p", got, obj)
		}
		check(obj, object.FlagActive, previousNext, previousPrev)
		switch obj {
		case middle:
			order(last, first)
		case first:
			order(last)
		case last:
			order()
		}
	}
	skipped.ObjFlags |= object.FlagShadow
	RemoveObjectShadow_4DA9F0(skipped)
	check(skipped, object.FlagActive|object.FlagTransient, 0, 0)
	skipped.ShadowNextPE32, skipped.ShadowPrevPE32 = 31, 32
	removeObjectShadowC(skipped)
	check(skipped, object.FlagActive|object.FlagTransient, 31, 32)
	order()
}
