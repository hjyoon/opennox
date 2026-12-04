package server

import (
	"testing"

	"github.com/opennox/opennox/v1/common/ntype"
)

func TestObjectPlayerMasksClearNative4E80C0UsesNativeFields(t *testing.T) {
	second := &Object{StateFrame: 0x55667788, HostilityDirtyMask: 0xffffffff, HostilityMask: 0xffffffff, KnownPlayerMask: 0x99aabbcc}
	first := &Object{StateFrame: 0x11223344, HostilityDirtyMask: 0x1f, HostilityMask: 0x0f, KnownPlayerMask: 0x55667788, ObjNext: second}
	got := objectPlayerMasksClearNative4E80C0(34, objectPlayerMasksClearNativeDeps4E80C0{
		firstObject: func() *Object { return first },
		nextObject:  func(obj *Object) *Object { return obj.Next() },
	})
	if got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
	if first.HostilityDirtyMask != 0x1b || first.HostilityMask != 0x0b || second.HostilityDirtyMask != 0xfffffffb || second.HostilityMask != 0xfffffffb {
		t.Fatalf("masks = (%#x, %#x), (%#x, %#x)", first.HostilityDirtyMask, first.HostilityMask, second.HostilityDirtyMask, second.HostilityMask)
	}
	if first.StateFrame != 0x11223344 || first.KnownPlayerMask != 0x55667788 || second.StateFrame != 0x55667788 || second.KnownPlayerMask != 0x99aabbcc {
		t.Fatal("native adapter changed an adjacent field")
	}
}

func TestServerClearObjectPlayerMasks4E80C0UsesActualObjectList(t *testing.T) {
	s := &Server{}
	second := &Object{HostilityDirtyMask: 0xffffffff, HostilityMask: 0xffffffff}
	first := &Object{HostilityDirtyMask: 0xffffffff, HostilityMask: 0xffffffff, ObjNext: second}
	s.Objs.List = first
	s.ClearObjectPlayerMasks4E80C0(ntype.PlayerInd(-1))
	if first.HostilityDirtyMask != 0x7fffffff || first.HostilityMask != 0x7fffffff || second.HostilityDirtyMask != 0x7fffffff || second.HostilityMask != 0x7fffffff {
		t.Fatalf("masks = (%#x, %#x), (%#x, %#x), want all 0x7fffffff", first.HostilityDirtyMask, first.HostilityMask, second.HostilityDirtyMask, second.HostilityMask)
	}
}

func TestServerClearObjectPlayerMasks4E80C0EmptyList(t *testing.T) {
	s := &Server{}
	s.ClearObjectPlayerMasks4E80C0(7)
}
