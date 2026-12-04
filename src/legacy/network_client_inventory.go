package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/memmap"
)

func clientInventoryReportSize(op netmsg.Op) int {
	switch op {
	case netmsg.MSG_REPORT_STAMINA:
		return 2
	case netmsg.MSG_REPORT_PLAYER_HEALTH, netmsg.MSG_REPORT_EQUIP,
		netmsg.MSG_REPORT_DEQUIP, netmsg.MSG_REPORT_LAST_QUIVER:
		return 3
	case netmsg.MSG_REPORT_HEALTH, netmsg.MSG_REPORT_OBJECT_POISON,
		netmsg.MSG_REPORT_SECONDARY_WEAPON, netmsg.MSG_INFO_BOOK_DATA:
		return 4
	case netmsg.MSG_REPORT_HEALTH_DELTA, netmsg.MSG_REPORT_MANA,
		netmsg.MSG_REPORT_ARMOR_VALUE, netmsg.MSG_REPORT_GOLD,
		netmsg.MSG_REPORT_PICKUP, netmsg.MSG_REPORT_DROP, netmsg.MSG_REPORT_CHARGES:
		return 5
	case netmsg.MSG_REPORT_ITEM_HEALTH, netmsg.MSG_REPORT_TOTAL_HEALTH, netmsg.MSG_REPORT_TOTAL_MANA:
		return 7
	case netmsg.MSG_REPORT_MODIFIABLE_PICKUP:
		return 9
	default:
		return 0
	}
}

func clientInventoryReportPickup(op netmsg.Op, code uint32, data []byte) {
	attrs := itemAmountAttributes{packedCharges: ^uint32(0)}
	if op == netmsg.MSG_REPORT_MODIFIABLE_PICKUP {
		for i, id := range data[5:9] {
			attrs.modifiers[i] = GetServer().S().Modif.ModifierEffectByIndex_413330(int(id)).C()
		}
	}
	thing := binary.LittleEndian.Uint16(data[3:5])
	if !pickupInventoryItem(code, uint32(thing), &attrs) {
		delete(pendingAlternateWeaponPickups, code)
		reportInventoryPickupFailure(uint16(code))
		return
	}
	selectPickedUpWeaponAndShield(code, uint32(thing))
}

func clientInventoryReportBook(rawCode uint16, entryID byte) {
	code := uint32(rawCode & 0x7fff)
	drawable := findShopDrawable(code)
	if drawable == nil {
		drawable = findClientInventoryDrawable(code)
	}
	if drawable == nil {
		drawable = GetClient().Cli().Objs.ByNetCode(rawCode)
	}
	if drawable != nil {
		drawable.SetBookEntryIDFromPacket(entryID)
	}
}

func clientInventoryReportPacket(op netmsg.Op, data []byte) int {
	size := clientInventoryReportSize(op)
	if size == 0 {
		return 0
	}
	if len(data) < size {
		return -1
	}
	switch op {
	case netmsg.MSG_REPORT_HEALTH_DELTA:
		code := binary.LittleEndian.Uint16(data[1:3])
		delta := binary.LittleEndian.Uint16(data[3:5])
		addHealthChange(uint32(code), int16(delta))
		return size
	case netmsg.MSG_REPORT_SECONDARY_WEAPON:
		code := binary.LittleEndian.Uint16(data[1:3]) & 0x7fff
		reportInventoryAlternate(uint32(code), data[3])
		return size
	case netmsg.MSG_REPORT_LAST_QUIVER:
		code := binary.LittleEndian.Uint16(data[1:3]) & 0x7fff
		setLastQuiverCode_467740(int32(code))
		return size
	case netmsg.MSG_INFO_BOOK_DATA:
		clientInventoryReportBook(binary.LittleEndian.Uint16(data[1:3]), data[3])
		return size
	}

	if !Nox_client_isConnected() {
		return size
	}
	if op == netmsg.MSG_REPORT_STAMINA {
		setClientStamina(int32(data[1]), memmap.Int32(0x587000, 157092))
		return size
	}

	rawCode := binary.LittleEndian.Uint16(data[1:3])
	code := uint32(rawCode & 0x7fff)
	word := func(offset int) uint16 { return binary.LittleEndian.Uint16(data[offset : offset+2]) }
	switch op {
	case netmsg.MSG_REPORT_HEALTH:
		if IsAllyHealthTracked_4951F0(int(rawCode)) {
			setAllyCurrentHP_495150(uint32(rawCode), 2*uint16(data[3]))
		}
	case netmsg.MSG_REPORT_PLAYER_HEALTH:
		guiBarStateNative(2, int32(int16(rawCode)), 0)
	case netmsg.MSG_REPORT_ITEM_HEALTH:
		setInventoryItemHealth_4675E0(code, word(3), word(5))
	case netmsg.MSG_REPORT_MANA:
		if int(code) == ClientPlayerNetCode() {
			guiBarStateNative(4, int32(word(3)), 0)
		}
	case netmsg.MSG_REPORT_ARMOR_VALUE:
		*memmap.PtrUint32(0x5D4594, 1062548) = binary.LittleEndian.Uint32(data[1:5])
	case netmsg.MSG_REPORT_GOLD:
		clientUIWords.player_gold = binary.LittleEndian.Uint32(data[1:5])
	case netmsg.MSG_REPORT_PICKUP, netmsg.MSG_REPORT_MODIFIABLE_PICKUP:
		clientInventoryReportPickup(op, code, data)
	case netmsg.MSG_REPORT_DROP:
		dropClientInventoryCode(code)
	case netmsg.MSG_REPORT_EQUIP:
		equipClientInventoryCode(code)
	case netmsg.MSG_REPORT_DEQUIP:
		dequipClientInventoryCode(code)
	case netmsg.MSG_REPORT_CHARGES:
		setInventoryItemCharges_467930(code, int32(data[3]), int32(data[4]))
	case netmsg.MSG_REPORT_OBJECT_POISON:
		if IsAllyHealthTracked_4951F0(int(code)) {
			setAllyPoisonFlag_4950F0(code, data[3])
		}
		GetServer().S().NPCs.SetPoisonFlag_49A3B0(int(code), int(data[3]))
	case netmsg.MSG_REPORT_TOTAL_HEALTH:
		if int(code) == ClientPlayerNetCode() {
			guiBarStateNative(1, int32(word(3)), int32(word(5)))
		} else if IsAllyHealthTracked_4951F0(int(rawCode)) {
			setAllyHealth_495120(uint32(rawCode), word(3), word(5))
		}
	case netmsg.MSG_REPORT_TOTAL_MANA:
		if int(code) == ClientPlayerNetCode() {
			guiBarStateNative(3, int32(word(3)), int32(word(5)))
		}
	}
	return size
}
