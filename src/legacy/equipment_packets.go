package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

const equipmentWeaponClasses = object.ClassWeapon | object.ClassWand | object.ClassFlag

func sendEquipmentPacket(recipient int32, data []byte, remove int32) int32 {
	return int32(Nox_xxx_netSendPacket_4E5030(int(recipient), data, nil, int(remove), 1))
}

func reportEquipmentCharges4D82B0(recipient int32, item *server.Object, current, maximum byte) int32 {
	payload := [5]byte{byte(netmsg.MSG_REPORT_CHARGES), 0, 0, byte(current), byte(maximum)}
	binary.LittleEndian.PutUint16(payload[1:], uint16(server.ObjectNetCode(item)))
	return sendEquipmentPacket(recipient, payload[:], 0)
}

func reportEquipmentAppearance4D82F0(recipient int32, item *server.Object) uintptr {
	class := item.Class()
	weapon := class.HasAny(equipmentWeaponClasses)
	if !weapon && !class.Has(object.ClassArmor) {
		return uintptr(unsafe.Pointer(item))
	}
	attrs := item.InitDataModifier()
	modified := attrs != nil && attrs.HasModifiers()
	holder := item.InvHolder
	code := uint16(holder.NetCode)
	if holder.Class().Has(object.ClassPlayer) {
		code |= 0x8000
	}

	var payload [11]byte
	binary.LittleEndian.PutUint16(payload[1:], code)
	var flags uint32
	if weapon {
		payload[0] = byte(netmsg.MSG_REPORT_MUNDANE_WEAPON_EQUIP)
		if modified {
			payload[0] = byte(netmsg.MSG_REPORT_MODIFIABLE_WEAPON_EQUIP)
		}
		flags = uint32(equipmentWeaponFlags(item))
	} else {
		payload[0] = byte(netmsg.MSG_REPORT_MUNDANE_ARMOR_EQUIP)
		if modified {
			payload[0] = byte(netmsg.MSG_REPORT_MODIFIABLE_ARMOR_EQUIP)
		}
		flags = uint32(equipmentArmorFlags(item))
	}
	binary.LittleEndian.PutUint32(payload[3:], flags)
	if !modified {
		return uintptr(sendEquipmentPacket(recipient, payload[:7], 0))
	}
	for i, modifier := range attrs.Modifiers {
		payload[7+i] = 0xff
		if modifier != nil {
			payload[7+i] = byte(modifier.Index())
		}
	}
	return uintptr(sendEquipmentPacket(recipient, payload[:], 0))
}

func reportEquipmentDequip4D84C0(recipient int32, item *server.Object) uintptr {
	class := item.Class()
	weapon := class.HasAny(equipmentWeaponClasses)
	if !weapon && !class.Has(object.ClassArmor) {
		return uintptr(unsafe.Pointer(item))
	}

	var payload [7]byte
	binary.LittleEndian.PutUint16(payload[1:], uint16(item.InvHolder.NetCode))
	var flags uint32
	if weapon {
		payload[0] = byte(netmsg.MSG_REPORT_WEAPON_DEQUIP)
		flags = uint32(equipmentWeaponFlags(item))
	} else {
		payload[0] = byte(netmsg.MSG_REPORT_ARMOR_DEQUIP)
		flags = uint32(equipmentArmorFlags(item))
	}
	binary.LittleEndian.PutUint32(payload[3:], flags)
	return uintptr(sendEquipmentPacket(recipient, payload[:], 0))
}

func reportEquipmentEquip4D8540(recipient int32, item *server.Object, notifyAll int32) uintptr {
	payload := [3]byte{byte(netmsg.MSG_REPORT_EQUIP)}
	binary.LittleEndian.PutUint16(payload[1:], uint16(server.ObjectNetCode(item)))
	sendEquipmentPacket(recipient, payload[:], 0)
	if notifyAll != 0 {
		return reportEquipmentAppearance4D82F0(255, item)
	}
	return 0
}

func reportInventoryDequip4D8590(recipient int32, item *server.Object) int32 {
	payload := [3]byte{byte(netmsg.MSG_REPORT_DEQUIP)}
	binary.LittleEndian.PutUint16(payload[1:], uint16(server.ObjectNetCode(item)))
	return sendEquipmentPacket(recipient, payload[:], 0)
}

func reportNPCEquipment4D93A0(recipient int32, unit *server.Object) uintptr {
	payload := [21]byte{byte(netmsg.MSG_REPORT_NPC)}
	code := uint16(unit.NetCode)
	if unit.PoisonLevel != 0 {
		code |= 0x8000
	}
	binary.LittleEndian.PutUint16(payload[1:], code)
	update := (*server.MonsterUpdateData)(unit.UpdateData)
	for i, color := range update.Color {
		pos := 3 + i*3
		payload[pos], payload[pos+1], payload[pos+2] = color.R, color.G, color.B
	}
	result := uintptr(sendEquipmentPacket(recipient, payload[:], 1))
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if item.Flags().Has(object.FlagEquipped) {
			result = reportEquipmentAppearance4D82F0(recipient, item)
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
