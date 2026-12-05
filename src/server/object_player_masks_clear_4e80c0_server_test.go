package server

import (
	"testing"

	"github.com/opennox/opennox/v1/common/ntype"
)

func TestObjectPlayerMasksClearNative4E80C0UsesNativeFields(t *testing.T) {
	second := &Object{StateFrame: 0x55667788, FriendListDirtyMask: 0xffffffff, FriendListPlayerMask: 0xffffffff, KnownPlayerMask: 0x99aabbcc}
	first := &Object{StateFrame: 0x11223344, FriendListDirtyMask: 0x1f, FriendListPlayerMask: 0x0f, KnownPlayerMask: 0x55667788, ObjNext: second}
	got := clearPlayerFriendListStateNative4E80C0(34, clearPlayerFriendListStateNativeDeps4E80C0{
		firstObject: func() *Object { return first },
		nextObject:  func(obj *Object) *Object { return obj.Next() },
	})
	if got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
	if first.FriendListDirtyMask != 0x1b || first.FriendListPlayerMask != 0x0b || second.FriendListDirtyMask != 0xfffffffb || second.FriendListPlayerMask != 0xfffffffb {
		t.Fatalf("masks = (%#x, %#x), (%#x, %#x)", first.FriendListDirtyMask, first.FriendListPlayerMask, second.FriendListDirtyMask, second.FriendListPlayerMask)
	}
	if first.StateFrame != 0x11223344 || first.KnownPlayerMask != 0x55667788 || second.StateFrame != 0x55667788 || second.KnownPlayerMask != 0x99aabbcc {
		t.Fatal("native adapter changed an adjacent field")
	}
}

func TestServerClearObjectPlayerMasks4E80C0UsesActualObjectList(t *testing.T) {
	s := &Server{}
	second := &Object{FriendListDirtyMask: 0xffffffff, FriendListPlayerMask: 0xffffffff}
	first := &Object{FriendListDirtyMask: 0xffffffff, FriendListPlayerMask: 0xffffffff, ObjNext: second}
	s.Objs.List = first
	s.ClearPlayerFriendListState_4E80C0(ntype.PlayerInd(-1))
	if first.FriendListDirtyMask != 0x7fffffff || first.FriendListPlayerMask != 0x7fffffff || second.FriendListDirtyMask != 0x7fffffff || second.FriendListPlayerMask != 0x7fffffff {
		t.Fatalf("masks = (%#x, %#x), (%#x, %#x), want all 0x7fffffff", first.FriendListDirtyMask, first.FriendListPlayerMask, second.FriendListDirtyMask, second.FriendListPlayerMask)
	}
}

func TestServerClearObjectPlayerMasks4E80C0EmptyList(t *testing.T) {
	s := &Server{}
	s.ClearPlayerFriendListState_4E80C0(7)
}
