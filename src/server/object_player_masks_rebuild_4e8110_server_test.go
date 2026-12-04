package server

import (
	"testing"

	"github.com/opennox/libs/object"
)

func TestObjectPlayerMasksRebuildNative4E8110UsesNativeFields(t *testing.T) {
	unit := &Object{TypeInd: 17}
	player := &Player{PlayerUnit: unit}
	second := &Object{ObjClass: object.ClassPlayer, StateFrame: 0x55667788, HostilityDirtyMask: 0xffffffff, HostilityMask: 0xffffffff, KnownPlayerMask: 0x99aabbcc}
	first := &Object{ObjClass: object.ClassMonster, StateFrame: 0x11223344, HostilityDirtyMask: 0x1f, HostilityMask: 0x0f, KnownPlayerMask: 0x55667788, ObjNext: second}
	got := objectPlayerMasksRebuildNative4E8110(34, objectPlayerMasksRebuildNativeDeps4E8110{
		playerByInd: func(ind int32) *Player {
			if ind != 34 {
				t.Fatalf("player index = %d, want 34", ind)
			}
			return player
		},
		firstObject: func() *Object { return first },
		nextObject:  func(obj *Object) *Object { return obj.Next() },
		isHostile: func(gotUnit, obj *Object) int32 {
			if gotUnit != unit || (obj != first && obj != second) {
				t.Fatalf("hostility args = (%p, %p)", gotUnit, obj)
			}
			return 1
		},
	})
	if got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
	if first.HostilityDirtyMask != 0x1f || first.HostilityMask != 0x0f || second.HostilityDirtyMask != 0xffffffff || second.HostilityMask != 0xffffffff {
		t.Fatalf("masks = (%#x, %#x), (%#x, %#x)", first.HostilityDirtyMask, first.HostilityMask, second.HostilityDirtyMask, second.HostilityMask)
	}
	if first.StateFrame != 0x11223344 || first.KnownPlayerMask != 0x55667788 || second.StateFrame != 0x55667788 || second.KnownPlayerMask != 0x99aabbcc {
		t.Fatal("native adapter changed an adjacent field")
	}
}

func TestServerRebuildObjectPlayerMasks4E8110UsesActualLists(t *testing.T) {
	s := &Server{}
	s.Players.list = []Player{{Active: 1}}
	second := &Object{HostilityDirtyMask: 0xffffffff, HostilityMask: 0xffffffff}
	first := &Object{HostilityDirtyMask: 0xffffffff, HostilityMask: 0xffffffff, ObjNext: second}
	s.Objs.List = first
	got := s.RebuildObjectPlayerMasks4E8110(0)
	if got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
	if first.HostilityDirtyMask != 0xfffffffe || first.HostilityMask != 0xfffffffe || second.HostilityDirtyMask != 0xfffffffe || second.HostilityMask != 0xfffffffe {
		t.Fatalf("masks = (%#x, %#x), (%#x, %#x), want all 0xfffffffe", first.HostilityDirtyMask, first.HostilityMask, second.HostilityDirtyMask, second.HostilityMask)
	}
}

func TestServerRebuildObjectPlayerMasks4E8110MissingPlayerSkipsObjects(t *testing.T) {
	s := &Server{}
	s.Objs.List = &Object{HostilityDirtyMask: 0x11223344, HostilityMask: 0x55667788}
	if got := s.RebuildObjectPlayerMasks4E8110(-1); got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
	if s.Objs.List.HostilityDirtyMask != 0x11223344 || s.Objs.List.HostilityMask != 0x55667788 {
		t.Fatal("missing player touched the object list")
	}
}
