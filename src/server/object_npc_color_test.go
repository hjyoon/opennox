package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
)

func TestObjectSetNPCColorMatchesGAMEEXEContract(t *testing.T) {
	if got := unsafe.Sizeof(Color3{}); got != 3 {
		t.Fatalf("Color3 size: got %d, want 3", got)
	}
	tests := []struct {
		name     string
		class    object.Class
		subClass object.SubClass
		index    byte
		changed  bool
	}{
		{name: "client persist", class: object.ClassMonster | object.ClassClientPersist, index: 0},
		{name: "immobile", class: object.ClassMonster | object.ClassImmobile, index: 5},
		{name: "player", class: object.ClassMonster | object.ClassPlayer, index: 2},
		{name: "ordinary NPC", class: object.ClassMonster, subClass: object.SubClass(object.MonsterNPC), index: 1, changed: true},
		{name: "ordinary female NPC", class: object.ClassMonster, subClass: object.SubClass(object.MonsterFemaleNPC), index: 3, changed: true},
		{name: "ordinary monster", class: object.ClassMonster, index: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ud := &MonsterUpdateData{
				ArmorAbsorptionBits: 0x13579BDF,
				ElectricHitTicks:    0x24,
				ElectricHitPadding:  0x68,
			}
			for i := range ud.Color {
				ud.Color[i] = Color3{R: byte(0x10 + i), G: byte(0x20 + i), B: byte(0x30 + i)}
			}
			got := &Object{
				ObjClass:        tc.class,
				ObjSubClass:     tc.subClass,
				ObjFlags:        object.FlagActive,
				KnownPlayerMask: 0x80000015,
				PendingSyncMask: 0x2468ACE0,
				UpdateData:      unsafe.Pointer(ud),
			}
			for i := range got.RecipientSyncFlags {
				got.RecipientSyncFlags[i] = 0xA5000000 | 0x04000000 | 0x400 | uint32(i<<12)
			}
			if !tc.class.HasAny(object.ClassClientPersist | object.ClassImmobile | object.ClassPlayer) {
				bindStatusTestType(t, got, 0)
			}
			before := *got
			wantColors := ud.Color
			color := Color3{R: 0xAB, G: 0xCD, B: 0xEF}
			wantColors[tc.index] = color
			wantSlots := before.RecipientSyncFlags
			applyGAMEEXENPCColorSlots(&before, wantSlots[:], tc.changed)

			got.Nox_xxx_setNPCColor_4E4A90(tc.index, &color)

			if ud.Color != wantColors {
				t.Errorf("colors: got %#v, want %#v", ud.Color, wantColors)
			}
			if ud.ArmorAbsorptionBits != 0x13579BDF || ud.ElectricHitTicks != 0x24 || ud.ElectricHitPadding != 0x68 {
				t.Fatal("color copy overwrote adjacent NPC update data")
			}
			if got.PendingSyncMask != math.MaxUint32 {
				t.Errorf("sync field: got %#08x, want %#08x", got.PendingSyncMask, uint32(math.MaxUint32))
			}
			if got.RecipientSyncFlags != wantSlots {
				t.Errorf("Field140 differs: got %#v, want %#v", got.RecipientSyncFlags, wantSlots)
			}
			if got.KnownPlayerMask != before.KnownPlayerMask || got.ObjClass != before.ObjClass || got.ObjSubClass != before.ObjSubClass ||
				got.ObjFlags != before.ObjFlags || got.TypeInd != before.TypeInd || got.UpdateData != before.UpdateData {
				t.Fatal("NPC color update overwrote state outside the original function contract")
			}
		})
	}
}

func applyGAMEEXENPCColorSlots(obj *Object, slots []uint32, changed bool) {
	if obj.Class().HasAny(object.ClassPlayer | object.ClassImmobile | object.ClassClientPersist) {
		for i := range slots {
			slots[i] = slots[i]&0xFFFFF000 | 0x04000000
		}
		return
	}
	for i := range slots {
		if changed {
			slots[i] |= 0x400
		} else {
			slots[i] &^= 0x400
		}
		if obj.KnownPlayerMask&uint32(1<<i) != 0 {
			slots[i] |= 0x04000000
		} else if slots[i]&0x400 == 0 {
			slots[i] &^= 0x04000000
		}
	}
}
