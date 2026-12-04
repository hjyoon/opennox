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

// ClientEquipNPCNative49A3D0 updates the native-width NPC equipment mirror.
// Unlike the player helper, the original NPC path changes the mask only after
// it finds a free slot.
func ClientEquipNPCNative49A3D0(npc *NPC, weapon bool, appearanceBit uint32, modifierEffects [4]unsafe.Pointer) *NPC {
	if npc == nil {
		return nil
	}
	if weapon {
		for i := range npc.Weapon {
			if npc.Weapon[i].AppearanceBit != 0 {
				continue
			}
			npc.Weapon[i].AppearanceBit = appearanceBit
			npc.Weapon[i].ModifierEffects = modifierEffects
			npc.WeaponEquip |= appearanceBit
			return npc
		}
		return npc
	}
	for i := range npc.Armor {
		if npc.Armor[i].AppearanceBit != 0 {
			continue
		}
		npc.Armor[i].AppearanceBit = appearanceBit
		npc.Armor[i].ModifierEffects = modifierEffects
		npc.ArmorEquip |= appearanceBit
		return npc
	}
	return npc
}
