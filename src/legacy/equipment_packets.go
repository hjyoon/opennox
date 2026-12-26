package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

const equipmentWeaponClasses = object.ClassWeapon | object.ClassWand | object.ClassFlag

// GAME.EXE 004D82F0 (PE32 file offset 0xD82F0) reports the holder's appearance.
const (
	equipmentAppearanceHolderNetCodeOffset = 0x01 // 004D833A and 004D840E
	equipmentAppearanceTypeMaskOffset      = 0x03 // 004D8355 and 004D8429
	equipmentAppearanceModifierOffset      = 0x07 // 004D8366 and 004D843A
	equipmentAppearancePlainSize           = 7    // 004D83C7 and 004D849B
	equipmentAppearanceModifiedSize        = 11   // 004D8386 and 004D845A
)

func sendEquipmentPacket(recipient int32, data []byte, remove int32) int32 {
	return int32(Nox_xxx_netSendPacket_4E5030(int(recipient), data, nil, int(remove), 1))
}

func sendEquipmentPacketInWorld(world *server.Server, recipient int32, data []byte, remove int32) int32 {
	if usesSharedMapState(world) {
		return sendEquipmentPacket(recipient, data, remove)
	}
	return int32(world.QueueSequencedImportantPacket_4E5390(int(recipient), data, nil, int(remove)))
}

func reportEquipmentCharges4D82B0(recipient int32, item *server.Object, current, maximum byte) int32 {
	payload := [5]byte{byte(netmsg.MSG_REPORT_CHARGES), 0, 0, byte(current), byte(maximum)}
	binary.LittleEndian.PutUint16(payload[1:], uint16(server.ObjectNetCode(item)))
	return sendEquipmentPacket(recipient, payload[:], 0)
}

func reportEquipmentAppearance_4D82F0(recipient int32, item *server.Object) uintptr {
	return importantQueue.reportEquipmentAppearance_4D82F0(recipient, item)
}

func (q *ImportantPacketQueue) reportEquipmentAppearance_4D82F0(recipient int32, item *server.Object) uintptr {
	itemClass := item.Class()
	isWeapon := itemClass.HasAny(equipmentWeaponClasses)
	if !isWeapon && !itemClass.Has(object.ClassArmor) {
		return uintptr(unsafe.Pointer(item))
	}
	modifierAttributes := item.InitDataModifier()
	hasModifiers := modifierAttributes != nil && modifierAttributes.HasModifiers()
	holder := item.InvHolder
	holderNetCode := uint16(holder.NetCode)
	if holder.Class().Has(object.ClassPlayer) {
		holderNetCode |= 0x8000 // 004D8347 marks the holder as a player.
	}

	var packet [equipmentAppearanceModifiedSize]byte
	binary.LittleEndian.PutUint16(packet[equipmentAppearanceHolderNetCodeOffset:], holderNetCode)
	var equipmentTypeMask uint32
	if isWeapon {
		packet[0] = byte(netmsg.MSG_REPORT_MUNDANE_WEAPON_EQUIP)
		if hasModifiers {
			packet[0] = byte(netmsg.MSG_REPORT_MODIFIABLE_WEAPON_EQUIP)
		}
		if q.world == nil {
			equipmentTypeMask = equipmentWeaponFlags(item)
		} else {
			equipmentTypeMask = q.world.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(item)
		}
	} else {
		packet[0] = byte(netmsg.MSG_REPORT_MUNDANE_ARMOR_EQUIP)
		if hasModifiers {
			packet[0] = byte(netmsg.MSG_REPORT_MODIFIABLE_ARMOR_EQUIP)
		}
		if q.world == nil {
			equipmentTypeMask = equipmentArmorFlags(item)
		} else {
			equipmentTypeMask = q.world.Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70(item)
		}
	}
	binary.LittleEndian.PutUint32(packet[equipmentAppearanceTypeMaskOffset:], equipmentTypeMask)
	if !hasModifiers {
		return uintptr(q.enqueueImportantPacket_4E5030(recipient, packet[:equipmentAppearancePlainSize], nil, 0, server.ImportantPacketSequenced))
	}
	for slot, modifier := range modifierAttributes.Modifiers {
		packet[equipmentAppearanceModifierOffset+slot] = 0xff
		if modifier != nil {
			packet[equipmentAppearanceModifierOffset+slot] = byte(modifier.Index())
		}
	}
	return uintptr(q.enqueueImportantPacket_4E5030(recipient, packet[:], nil, 0, server.ImportantPacketSequenced))
}

func reportEquipmentDequip4D84C0(recipient int32, item *server.Object) uintptr {
	return reportEquipmentDequipInWorld4D84C0(nil, recipient, item)
}

func reportEquipmentDequipInWorld4D84C0(world *server.Server, recipient int32, item *server.Object) uintptr {
	class := item.Class()
	weapon := class.HasAny(equipmentWeaponClasses)
	if !weapon && !class.Has(object.ClassArmor) {
		return uintptr(unsafe.Pointer(item))
	}
	if world == nil {
		world = GetServer().S()
	}

	var payload [7]byte
	binary.LittleEndian.PutUint16(payload[1:], uint16(item.InvHolder.NetCode))
	var flags uint32
	if weapon {
		payload[0] = byte(netmsg.MSG_REPORT_WEAPON_DEQUIP)
		flags = world.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(item)
	} else {
		payload[0] = byte(netmsg.MSG_REPORT_ARMOR_DEQUIP)
		flags = world.Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70(item)
	}
	binary.LittleEndian.PutUint32(payload[3:], flags)
	return uintptr(sendEquipmentPacketInWorld(world, recipient, payload[:], 0))
}

func reportEquipmentEquip4D8540(recipient int32, item *server.Object, notifyAll int32) uintptr {
	payload := [3]byte{byte(netmsg.MSG_REPORT_EQUIP)}
	binary.LittleEndian.PutUint16(payload[1:], uint16(server.ObjectNetCode(item)))
	sendEquipmentPacket(recipient, payload[:], 0)
	if notifyAll != 0 {
		return reportEquipmentAppearance_4D82F0(255, item)
	}
	return 0
}

func reportInventoryDequip4D8590(recipient int32, item *server.Object) int32 {
	return reportInventoryDequipInWorld4D8590(nil, recipient, item)
}

func reportInventoryDequipInWorld4D8590(world *server.Server, recipient int32, item *server.Object) int32 {
	payload := [3]byte{byte(netmsg.MSG_REPORT_DEQUIP)}
	binary.LittleEndian.PutUint16(payload[1:], uint16(server.ObjectNetCode(item)))
	return sendEquipmentPacketInWorld(world, recipient, payload[:], 0)
}

func reportNPCEquipment4D93A0(recipient int32, unit *server.Object) uintptr {
	update := (*server.MonsterUpdateData)(unit.UpdateData)
	payload := server.NPCAppearancePayload_4D93A0(unit.NetCode, unit.PoisonLevel, update.Color)
	result := uintptr(sendEquipmentPacket(recipient, payload[:], 1))
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if item.Flags().Has(object.FlagEquipped) {
			result = reportEquipmentAppearance_4D82F0(recipient, item)
		}
	}
	return result
}

func equipmentWeaponFlags(item *server.Object) uint32 {
	return GetServer().S().Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(item)
}

func equipmentArmorFlags(item *server.Object) uint32 {
	return GetServer().S().Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70(item)
}

func Nox_xxx_netReportCharges_4D82B0(playerInd uint8, item *server.Object, charge1, charge0 uint8) {
	reportEquipmentCharges4D82B0(int32(playerInd), item, charge1, charge0)
}
