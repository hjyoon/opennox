package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/server"
)

func clientLegacyEquipmentReport(op netmsg.Op, data []byte) int {
	size := 7
	if op == netmsg.MSG_REPORT_MODIFIABLE_WEAPON_EQUIP || op == netmsg.MSG_REPORT_MODIFIABLE_ARMOR_EQUIP {
		size = 11
	}
	if len(data) < size {
		return -1
	}
	if !Nox_client_isConnected() {
		return size
	}
	rawCode := binary.LittleEndian.Uint16(data[1:3])
	item := binary.LittleEndian.Uint32(data[3:7])
	if op == netmsg.MSG_REPORT_ARMOR_DEQUIP || op == netmsg.MSG_REPORT_WEAPON_DEQUIP {
		dequipClientPlayerItem(data[0], int(rawCode), item)
		return size
	}
	code := rawCode & 0x7fff
	// Keep the legacy ABI's in-place netcode normalization.
	binary.LittleEndian.PutUint16(data[1:3], code)
	ids := [4]byte{0xff, 0xff, 0xff, 0xff}
	if size == 11 {
		copy(ids[:], data[7:11])
	}
	if rawCode&0x8000 != 0 {
		equipClientPlayerItem(data[0], int(code), item, &ids)
	} else {
		equipClientNPCItem(data[0], int(code), item, &ids)
	}
	return size
}

func clientEquipPlayerNative417AA0(player *server.Player, opcode byte, itemType uint32, modifiers [4]unsafe.Pointer) *server.Player {
	return server.ClientEquipPlayerNative417AA0(player, opcode == 80 || opcode == 81, itemType, modifiers)
}

func clientDequipPlayerNative417B80(player *server.Player, opcode byte, itemType uint32) *server.Player {
	return server.ClientDequipPlayerNative417B80(player, opcode == 84, itemType)
}

func clientEquipNPCNative49A3D0(npc *server.NPC, opcode byte, itemType uint32, modifiers [4]unsafe.Pointer) *server.NPC {
	return server.ClientEquipNPCNative49A3D0(npc, opcode == 80 || opcode == 81, itemType, modifiers)
}

func clientEquipmentModifiers(ids *[4]byte) (result [4]unsafe.Pointer) {
	if ids != nil {
		modifiers := &GetServer().S().Modif
		for index, id := range ids {
			if descriptor := modifiers.ModifierEffectByIndex_413330(int(id)); descriptor != nil {
				result[index] = descriptor.C()
			}
		}
	}
	return result
}

func equipClientPlayerItem(opcode byte, playerID int, item uint32, ids *[4]byte) *server.Player {
	player := GetServer().S().Players.ByID(playerID)
	if player == nil {
		return nil
	}
	return clientEquipPlayerNative417AA0(player, opcode, item, clientEquipmentModifiers(ids))
}

func dequipClientPlayerItem(opcode byte, playerID int, item uint32) *server.Player {
	player := GetServer().S().Players.ByID(playerID)
	if player == nil {
		return nil
	}
	return clientDequipPlayerNative417B80(player, opcode, item)
}

func equipClientNPCItem(opcode byte, npcID int, item uint32, ids *[4]byte) *server.NPC {
	srv := GetServer().S()
	npc := srv.NPCs.ByNetCode_49A340(npcID)
	op := netmsg.Op(opcode)
	weapon := op == netmsg.MSG_REPORT_MUNDANE_WEAPON_EQUIP || op == netmsg.MSG_REPORT_MODIFIABLE_WEAPON_EQUIP
	return server.EquipNPCFromReport_49A3D0(npc, weapon, item, func(index int) unsafe.Pointer {
		if ids == nil {
			return nil
		}
		return srv.Modif.ModifierEffectByIndex_413330(int(ids[index])).C()
	})
}
