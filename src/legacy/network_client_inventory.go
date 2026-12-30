package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	inventoryReportObjectCodeMask_578B30 = 0x7fff
	allyHealthReportByteScale_490211     = 2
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
	applied := pickupInventoryItem(code, uint32(thing), &attrs)
	if applied {
		selectPickedUpWeaponAndShield(code, uint32(thing))
	} else {
		delete(pendingAlternateWeaponPickups, code)
		reportInventoryPickupFailure(uint16(code))
	}
	if observe, ok := GetClient().(interface{ ObserveInventoryPickup(uint32, bool) }); ok {
		observe.ObserveInventoryPickup(code, applied)
	}
}

func clientInventoryReportBook(rawCode uint16, entryID byte) {
	code := uint32(rawCode & inventoryReportObjectCodeMask_578B30)
	drawable := findShopDrawable(code)
	if drawable == nil {
		drawable = findClientInventoryDrawable_4676D0(code)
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
		code := binary.LittleEndian.Uint16(data[1:3]) & inventoryReportObjectCodeMask_578B30
		syncAlternateWeaponSelection_467750(uint32(code), data[3])
		return size
	case netmsg.MSG_REPORT_LAST_QUIVER:
		code := binary.LittleEndian.Uint16(data[1:3]) & inventoryReportObjectCodeMask_578B30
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
		setClientStamina_470D20(int32(data[1]), memmap.Int32(0x587000, 157092))
		return size
	}

	rawObjectCode := binary.LittleEndian.Uint16(data[1:3])
	objectCode := uint32(rawObjectCode & inventoryReportObjectCodeMask_578B30)
	word := func(offset int) uint16 { return binary.LittleEndian.Uint16(data[offset : offset+2]) }
	switch op {
	case netmsg.MSG_REPORT_HEALTH:
		// GAME.EXE 004901F1 looks up the unmasked code. 00490211 expands the HP byte.
		if IsAllyHealthTracked_4951F0(int(rawObjectCode)) {
			reportedHP := uint16(data[3]) * allyHealthReportByteScale_490211
			setAllyCurrentHP_495150(uint32(rawObjectCode), reportedHP)
		}
	case netmsg.MSG_REPORT_PLAYER_HEALTH:
		guiBarStateNative(2, int32(int16(rawObjectCode)), 0)
	case netmsg.MSG_REPORT_ITEM_HEALTH:
		setInventoryItemHealth_4675E0(objectCode, word(3), word(5))
	case netmsg.MSG_REPORT_MANA:
		if int(objectCode) == ClientPlayerNetCode() {
			guiBarStateNative(4, int32(word(3)), 0)
		}
	case netmsg.MSG_REPORT_ARMOR_VALUE:
		*memmap.PtrUint32(0x5D4594, inventoryArmorFactorOffset_6D7C28) = binary.LittleEndian.Uint32(data[1:5])
	case netmsg.MSG_REPORT_GOLD:
		clientUIWords.localPlayerGold_6D7C2C = binary.LittleEndian.Uint32(data[1:5])
	case netmsg.MSG_REPORT_PICKUP, netmsg.MSG_REPORT_MODIFIABLE_PICKUP:
		clientInventoryReportPickup(op, objectCode, data)
	case netmsg.MSG_REPORT_DROP:
		removeDroppedInventoryItem_461A80(objectCode)
	case netmsg.MSG_REPORT_EQUIP:
		applyInventoryEquipReport_462040(objectCode)
	case netmsg.MSG_REPORT_DEQUIP:
		applyInventoryDequipReport_4624D0(objectCode)
	case netmsg.MSG_REPORT_CHARGES:
		setInventoryItemCharges_467930(objectCode, int32(data[3]), int32(data[4]))
	case netmsg.MSG_REPORT_OBJECT_POISON:
		// GAME.EXE 00490C15 clears the static bit before updating the ally and NPC.
		poisonMarker := data[3]
		if IsAllyHealthTracked_4951F0(int(objectCode)) {
			setAllyPoisonFlag_4950F0(objectCode, poisonMarker)
		}
		GetServer().S().NPCs.SetPoisonFlag_49A3B0(int(objectCode), int(poisonMarker))
	case netmsg.MSG_REPORT_TOTAL_HEALTH:
		// GAME.EXE 00490140 compares the masked code to the local player.
		// The ally lookup at 00490168 uses the original packet word.
		if int(objectCode) == ClientPlayerNetCode() {
			guiBarStateNative(1, int32(word(3)), int32(word(5)))
		} else if IsAllyHealthTracked_4951F0(int(rawObjectCode)) {
			setAllyHealth_495120(uint32(rawObjectCode), word(3), word(5))
		}
	case netmsg.MSG_REPORT_TOTAL_MANA:
		if int(objectCode) == ClientPlayerNetCode() {
			guiBarStateNative(3, int32(word(3)), int32(word(5)))
		}
	}
	return size
}
