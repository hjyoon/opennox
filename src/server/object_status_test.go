package server

import (
	"sync/atomic"
	"testing"

	"github.com/opennox/libs/object"
)

func TestObjectXStatusMatchesGAMEEXEContract(t *testing.T) {
	tests := []struct {
		name      string
		set       bool
		status    uint32
		field5    uint32
		class     object.Class
		typeField uint32
	}{
		{name: "set status one skips sync", set: true, status: 1, field5: 0x20, class: object.ClassPlayer},
		{name: "unset absent skips all writes", status: 2, field5: 0x20, class: object.ClassPlayer},
		{name: "unset status one skips sync", status: 1, field5: 0x21, class: object.ClassPlayer},
		{name: "set special object", set: true, status: 2, field5: 0x20, class: object.ClassClientPersist},
		{name: "unset special object", status: 2, field5: 0x22, class: object.ClassImmobile},
		{name: "set ordinary object matching type", set: true, status: 2, field5: 0x20, class: object.ClassMissile, typeField: 0x22},
		{name: "set ordinary object differing type", set: true, status: 2, field5: 0x20, class: object.ClassMissile, typeField: 0},
		{name: "unset ordinary object matching type", status: 2, field5: 0x22, class: object.ClassMissile, typeField: 0x20},
		{name: "unset ordinary object differing type", status: 2, field5: 0x22, class: object.ClassMissile, typeField: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := &Object{
				ObjClass:        tc.class,
				ObjFlags:        object.FlagActive,
				XStatusFlags:    tc.field5,
				KnownPlayerMask: 0x80000015,
				PendingSyncMask: 0x2468ACE0,
			}
			for i := range got.RecipientSyncFlags {
				got.RecipientSyncFlags[i] = 0xA5000000 | 0x80000 | 8 | uint32(i<<4)
			}
			if !tc.class.HasAny(object.ClassClientPersist | object.ClassImmobile | object.ClassPlayer) {
				bindStatusTestType(t, got, tc.typeField)
			}
			want := *got
			applyGAMEEXEXStatus(&want, tc.set, tc.status, tc.typeField)

			if tc.set {
				got.SetXStatus(tc.status)
			} else {
				got.UnsetXStatus(tc.status)
			}
			if got.XStatusFlags != want.XStatusFlags || got.PendingSyncMask != want.PendingSyncMask {
				t.Errorf("status/sync: got (%#08x, %#08x), want (%#08x, %#08x)", got.XStatusFlags, got.PendingSyncMask, want.XStatusFlags, want.PendingSyncMask)
			}
			if got.RecipientSyncFlags != want.RecipientSyncFlags {
				t.Errorf("Field140 differs: got %#v, want %#v", got.RecipientSyncFlags, want.RecipientSyncFlags)
			}
			if got.KnownPlayerMask != want.KnownPlayerMask || got.ObjClass != want.ObjClass || got.ObjFlags != want.ObjFlags {
				t.Fatal("status update overwrote state outside the original function contract")
			}
		})
	}
}

func bindStatusTestType(t *testing.T, obj *Object, field9 uint32) {
	t.Helper()
	h := atomic.AddUintptr(&serverLast, 1)
	s := &Server{handle: h}
	s.Types.byInd = []*ObjectType{nil, {DefaultXStatusFlags: field9}}
	servers.Store(h, s)
	t.Cleanup(s.Close)
	obj.serverHandle = h
	obj.TypeInd = 1
}

func applyGAMEEXEXStatus(obj *Object, set bool, status, typeField uint32) {
	if set {
		obj.XStatusFlags |= status
	} else {
		if obj.XStatusFlags&status == 0 {
			return
		}
		obj.XStatusFlags &^= status
	}
	if status == 1 {
		return
	}
	obj.PendingSyncMask = ^uint32(0)
	if obj.Class().HasAny(object.ClassClientPersist | object.ClassImmobile | object.ClassPlayer) {
		for i := range obj.RecipientSyncFlags {
			obj.RecipientSyncFlags[i] = obj.RecipientSyncFlags[i]&0xFFFFF000 | 0x80000
		}
		return
	}
	changed := typeField != obj.XStatusFlags
	for i := range obj.RecipientSyncFlags {
		if changed {
			obj.RecipientSyncFlags[i] |= 8
		} else {
			obj.RecipientSyncFlags[i] &^= 8
		}
		if obj.KnownPlayerMask&uint32(1<<i) != 0 {
			obj.RecipientSyncFlags[i] |= 0x80000
		} else if obj.RecipientSyncFlags[i]&8 == 0 {
			obj.RecipientSyncFlags[i] &^= 0x80000
		}
	}
}
