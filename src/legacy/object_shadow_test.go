package legacy

import (
	"container/list"
	"slices"
	"testing"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestShadowObjectList4DA9A0(t *testing.T) {
	checkShadowObjectList4DA9A0(t, AddObjectShadow_4DA9A0, RemoveObjectShadow_4DA9F0)
}

func checkShadowObjectList4DA9A0(t *testing.T, add, remove func(*server.Object)) {
	t.Helper()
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
	add(skipped)
	check(skipped, object.FlagActive|object.FlagTransient, 17, 18)
	order()
	for _, sequence := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		for _, obj := range objs[:3] {
			add(obj)
			check(obj, object.FlagActive|object.FlagShadow, 0, 0)
		}
		middle.ShadowNextPE32, middle.ShadowPrevPE32 = 23, 24
		add(middle)
		check(middle, object.FlagActive|object.FlagShadow, 23, 24)
		want := []*server.Object{last, middle, first}
		order(want...)
		for _, i := range sequence {
			obj := objs[i]
			previousNext, previousPrev := obj.ShadowNextPE32, obj.ShadowPrevPE32
			remove(obj)
			check(obj, object.FlagActive, previousNext, previousPrev)
			j := slices.Index(want, obj)
			want = slices.Delete(want, j, j+1)
			order(want...)
		}
	}
	skipped.ObjFlags |= object.FlagShadow
	RemoveObjectShadow_4DA9F0(skipped)
	check(skipped, object.FlagActive|object.FlagTransient, 17, 18)
	skipped.ShadowNextPE32, skipped.ShadowPrevPE32 = 31, 32
	remove(skipped)
	check(skipped, object.FlagActive|object.FlagTransient, 31, 32)
	order()
}
