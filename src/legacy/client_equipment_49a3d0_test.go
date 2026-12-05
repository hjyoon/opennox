package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func highAddressNPC49A3D0(t *testing.T) *server.NPC {
	t.Helper()
	npc := new(server.NPC)
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(npc)) <= uintptr(math.MaxUint32) {
		t.Skipf("allocator returned a low address: %p", npc)
	}
	return npc
}

func TestClientEquipNPCNative49A3D0WeaponPreservesNativePointers(t *testing.T) {
	npc := highAddressNPC49A3D0(t)
	npc.ArmorEquipMask = 0x4000
	npc.PoisonFlag = 0x55667788
	modifiers := [4]unsafe.Pointer{
		unsafe.Pointer(new(byte)),
		unsafe.Pointer(new(byte)),
		unsafe.Pointer(new(byte)),
		unsafe.Pointer(new(byte)),
	}
	if got := clientEquipNPCNative49A3D0(npc, 81, 0x20000, modifiers); got != npc {
		t.Fatalf("result = %p, want %p", got, npc)
	}
	if npc.WeaponEquipMask != 0x20000 {
		t.Fatalf("weapon mask = %#x, want 0x20000", npc.WeaponEquipMask)
	}
	if npc.WeaponSlots[0].AppearanceBit != 0x20000 || npc.WeaponSlots[0].ModifierEffects != modifiers {
		t.Fatalf("weapon slot = %#v", npc.WeaponSlots[0])
	}
	if npc.ArmorEquipMask != 0x4000 || npc.PoisonFlag != 0x55667788 {
		t.Fatalf("adjacent state changed: armor=%#x poison=%#x", npc.ArmorEquipMask, npc.PoisonFlag)
	}
}

func TestClientEquipNPCNative49A3D0ArmorUsesFirstEmptySlot(t *testing.T) {
	npc := highAddressNPC49A3D0(t)
	npc.ArmorEquipMask = 0x10
	npc.ArmorSlots[0].AppearanceBit = 0x10
	npc.ArmorSlots[0].TrailingWord = 77
	modifiers := [4]unsafe.Pointer{nil, unsafe.Pointer(new(byte)), nil, unsafe.Pointer(new(byte))}

	clientEquipNPCNative49A3D0(npc, 82, 0x800000, modifiers)

	if npc.ArmorEquipMask != 0x800010 {
		t.Fatalf("armor mask = %#x, want 0x800010", npc.ArmorEquipMask)
	}
	if npc.ArmorSlots[0].AppearanceBit != 0x10 || npc.ArmorSlots[0].TrailingWord != 77 {
		t.Fatalf("occupied armor slot changed: %#v", npc.ArmorSlots[0])
	}
	if npc.ArmorSlots[1].AppearanceBit != 0x800000 || npc.ArmorSlots[1].ModifierEffects != modifiers {
		t.Fatalf("new armor slot = %#v", npc.ArmorSlots[1])
	}
}

func TestClientEquipNPCNative49A3D0MundaneOpcodes(t *testing.T) {
	weaponNPC := &server.NPC{}
	armorNPC := &server.NPC{}
	clientEquipNPCNative49A3D0(weaponNPC, 80, 0x400, [4]unsafe.Pointer{})
	clientEquipNPCNative49A3D0(armorNPC, 79, 0x800, [4]unsafe.Pointer{})
	if weaponNPC.WeaponEquipMask != 0x400 || weaponNPC.WeaponSlots[0].AppearanceBit != 0x400 || weaponNPC.ArmorEquipMask != 0 {
		t.Fatalf("mundane weapon state = weapon %#x/%#x, armor %#x",
			weaponNPC.WeaponEquipMask, weaponNPC.WeaponSlots[0].AppearanceBit, weaponNPC.ArmorEquipMask)
	}
	if armorNPC.ArmorEquipMask != 0x800 || armorNPC.ArmorSlots[0].AppearanceBit != 0x800 || armorNPC.WeaponEquipMask != 0 {
		t.Fatalf("mundane armor state = armor %#x/%#x, weapon %#x",
			armorNPC.ArmorEquipMask, armorNPC.ArmorSlots[0].AppearanceBit, armorNPC.WeaponEquipMask)
	}
}

func TestClientEquipNPCNative49A3D0FullInventoryDoesNotChangeMask(t *testing.T) {
	npc := &server.NPC{WeaponEquipMask: 0x20, ArmorEquipMask: 0x40}
	for i := range npc.WeaponSlots {
		npc.WeaponSlots[i].AppearanceBit = uint32(i + 1)
	}
	for i := range npc.ArmorSlots {
		npc.ArmorSlots[i].AppearanceBit = uint32(i + 1)
	}
	clientEquipNPCNative49A3D0(npc, 80, 0x10000, [4]unsafe.Pointer{})
	clientEquipNPCNative49A3D0(npc, 79, 0x20000, [4]unsafe.Pointer{})
	if npc.WeaponEquipMask != 0x20 || npc.ArmorEquipMask != 0x40 {
		t.Fatalf("full masks changed: weapon=%#x armor=%#x", npc.WeaponEquipMask, npc.ArmorEquipMask)
	}
}

func TestClientEquipNPCNative49A3D0NilNPC(t *testing.T) {
	if got := clientEquipNPCNative49A3D0(nil, 80, 1, [4]unsafe.Pointer{}); got != nil {
		t.Fatalf("result = %p, want nil", got)
	}
}
