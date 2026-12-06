package server

import "unsafe"

// ClientEquipPlayerNative417AA0 updates the client-side player equipment
// mirror without assuming GAME.EXE's 24-byte equipment record. EquipmentData
// contains native pointers and is 48 bytes on 64-bit hosts.
func ClientEquipPlayerNative417AA0(player *Player, weapon bool, appearanceBit uint32, modifierEffects [4]unsafe.Pointer) *Player {
	if player == nil {
		return nil
	}
	if weapon {
		// GAME.EXE updates the mask before looking for a free record.
		player.WeaponEquip |= appearanceBit
		for i := range player.Weapon {
			if player.Weapon[i].AppearanceBit != 0 {
				continue
			}
			player.Weapon[i].AppearanceBit = appearanceBit
			player.Weapon[i].ModifierEffects = modifierEffects
			break
		}
		return player
	}
	player.ArmorEquip |= appearanceBit
	for i := range player.Armor {
		if player.Armor[i].AppearanceBit != 0 {
			continue
		}
		player.Armor[i].AppearanceBit = appearanceBit
		player.Armor[i].ModifierEffects = modifierEffects
		break
	}
	return player
}

// ClientDequipPlayerNative417B80 removes the first matching equipment record.
// Modifier pointers and the trailing word intentionally remain unchanged, as
// in GAME.EXE; a later equip overwrites the pointers when reusing the slot.
func ClientDequipPlayerNative417B80(player *Player, weapon bool, appearanceBit uint32) *Player {
	if player == nil {
		return nil
	}
	if weapon {
		player.WeaponEquip &^= appearanceBit
		for i := range player.Weapon {
			if player.Weapon[i].AppearanceBit == appearanceBit {
				player.Weapon[i].AppearanceBit = 0
				break
			}
		}
		return player
	}
	player.ArmorEquip &^= appearanceBit
	for i := range player.Armor {
		if player.Armor[i].AppearanceBit == appearanceBit {
			player.Armor[i].AppearanceBit = 0
			break
		}
	}
	return player
}

// ClientEquipNPCNative49A3D0 applies already resolved modifier effects.
func ClientEquipNPCNative49A3D0(npc *NPC, weapon bool, appearanceBit uint32, modifierEffects [4]unsafe.Pointer) *NPC {
	return EquipNPCFromReport_49A3D0(npc, weapon, appearanceBit, func(index int) unsafe.Pointer {
		return modifierEffects[index]
	})
}

// EquipNPCFromReport_49A3D0 writes the first free slot and the equipment mask
// before resolving each modifier ID in packet order. GAME.EXE 0049A432 and
// 0049A48A update the PE32 masks at NPC +0x51C and +0x518, respectively.
func EquipNPCFromReport_49A3D0(npc *NPC, weapon bool, appearanceBit uint32, resolveModifier func(int) unsafe.Pointer) *NPC {
	if npc == nil {
		return nil
	}
	slots, mask := npc.ArmorSlots[:], &npc.ArmorEquipMask
	if weapon {
		slots, mask = npc.WeaponSlots[:], &npc.WeaponEquipMask
	}
	for index := range slots {
		slot := &slots[index]
		if slot.AppearanceBit != 0 {
			continue
		}
		slot.AppearanceBit = appearanceBit
		*mask |= appearanceBit
		for modifierIndex := range slot.ModifierEffects {
			slot.ModifierEffects[modifierIndex] = resolveModifier(modifierIndex)
		}
		return npc
	}
	return npc
}
