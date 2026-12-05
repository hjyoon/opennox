package opennox

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

const playerDiedPersistentArmorMask48EA70 = uint32(0x0c0d)

// clearClientPlayerEquipmentOnDeath48EA70 handles non-Quest MSG_PLAYER_DIED.
// 004906C5 clears each weapon appearance word in GAME.EXE. The native path
// clears TrailingWord and the four modifier pointers in each weapon record.
func clearClientPlayerEquipmentOnDeath48EA70(player *server.Player) {
	player.WeaponEquip = 0
	for i := range player.Weapon {
		player.Weapon[i].ModifierEffects = [4]unsafe.Pointer{}
		player.Weapon[i].TrailingWord = 0
	}
	for i := range player.Armor {
		mask := player.Armor[i].AppearanceBit
		if mask&playerDiedPersistentArmorMask48EA70 != 0 {
			continue
		}
		player.ArmorEquip &^= mask
		player.Armor[i].AppearanceBit = 0
		player.Armor[i].ModifierEffects = [4]unsafe.Pointer{}
	}
}

func playerDiedNetCode48EA70(data []byte) (uint16, bool) {
	if len(data) < 3 {
		return 0, false
	}
	return binary.LittleEndian.Uint16(data[1:3]), true
}
