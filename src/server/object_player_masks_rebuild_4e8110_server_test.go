package server

import (
	"testing"

	"github.com/opennox/libs/object"
)

func TestObjectPlayerMasksRebuildNative4E8110UsesNativeFields(t *testing.T) {
	unit := &Object{TypeInd: 17}
	player := &Player{PlayerUnit: unit}
	second := &Object{ObjClass: object.ClassPlayer, StateFrame: 0x55667788, FriendListDirtyMask: 0xffffffff, FriendListPlayerMask: 0xffffffff, KnownPlayerMask: 0x99aabbcc}
	first := &Object{ObjClass: object.ClassMonster, StateFrame: 0x11223344, FriendListDirtyMask: 0x1f, FriendListPlayerMask: 0x0f, KnownPlayerMask: 0x55667788, ObjNext: second}
	got := rebuildPlayerFriendListStateNative4E8110(34, rebuildPlayerFriendListStateNativeDeps4E8110{
		playerByInd: func(ind int32) *Player {
			if ind != 34 {
				t.Fatalf("player index = %d, want 34", ind)
			}
			return player
		},
		firstObject: func() *Object { return first },
		nextObject:  func(obj *Object) *Object { return obj.Next() },
		isFriendlyForSync: func(gotUnit, obj *Object) int32 {
			if gotUnit != unit || (obj != first && obj != second) {
				t.Fatalf("friend-list relation args = (%p, %p)", gotUnit, obj)
			}
			return 1
		},
	})
	if got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
	if first.FriendListDirtyMask != 0x1f || first.FriendListPlayerMask != 0x0f || second.FriendListDirtyMask != 0xffffffff || second.FriendListPlayerMask != 0xffffffff {
		t.Fatalf("masks = (%#x, %#x), (%#x, %#x)", first.FriendListDirtyMask, first.FriendListPlayerMask, second.FriendListDirtyMask, second.FriendListPlayerMask)
	}
	if first.StateFrame != 0x11223344 || first.KnownPlayerMask != 0x55667788 || second.StateFrame != 0x55667788 || second.KnownPlayerMask != 0x99aabbcc {
		t.Fatal("native adapter changed an adjacent field")
	}
}

func TestServerRebuildObjectPlayerMasks4E8110UsesActualLists(t *testing.T) {
	s := &Server{}
	s.Players.list = []Player{{Active: 1}}
	second := &Object{FriendListDirtyMask: 0xffffffff, FriendListPlayerMask: 0xffffffff}
	first := &Object{FriendListDirtyMask: 0xffffffff, FriendListPlayerMask: 0xffffffff, ObjNext: second}
	s.Objs.List = first
	got := s.RebuildPlayerFriendListState_4E8110(0)
	if got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
	if first.FriendListDirtyMask != 0xfffffffe || first.FriendListPlayerMask != 0xfffffffe || second.FriendListDirtyMask != 0xfffffffe || second.FriendListPlayerMask != 0xfffffffe {
		t.Fatalf("masks = (%#x, %#x), (%#x, %#x), want all 0xfffffffe", first.FriendListDirtyMask, first.FriendListPlayerMask, second.FriendListDirtyMask, second.FriendListPlayerMask)
	}
}

func TestServerRebuildObjectPlayerMasks4E8110MissingPlayerSkipsObjects(t *testing.T) {
	s := &Server{}
	s.Objs.List = &Object{FriendListDirtyMask: 0x11223344, FriendListPlayerMask: 0x55667788}
	if got := s.RebuildPlayerFriendListState_4E8110(-1); got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
	if s.Objs.List.FriendListDirtyMask != 0x11223344 || s.Objs.List.FriendListPlayerMask != 0x55667788 {
		t.Fatal("missing player touched the object list")
	}
}
