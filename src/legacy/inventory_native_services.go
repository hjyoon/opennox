package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

func inventoryPickupPacket4D8A60(item *server.Object) []byte {
	if item.Class().HasAny(object.Class(0x13001000)) {
		packet := inventoryModifiablePickupPacket4D8AD0(item)
		return packet[:]
	}
	packet := server.ObjectTypePacket(netmsg.MSG_REPORT_PICKUP, item)
	return packet[:]
}

func inventoryModifiablePickupPacket4D8AD0(item *server.Object) [9]byte {
	var packet [9]byte
	prefix := server.ObjectTypePacket(netmsg.MSG_REPORT_MODIFIABLE_PICKUP, item)
	copy(packet[:], prefix[:])
	attrs := (*server.ModifierInitData)(item.InitData)
	for i := 0; i < 4; i++ {
		packet[5+i] = 255
		if attrs != nil && attrs.Modifiers[i] != nil {
			packet[5+i] = byte(attrs.Modifiers[i].Index())
		}
	}
	return packet
}

func reportItemHealth4D87A0(recipient int, item *server.Object, send func(int, []byte) int) uintptr {
	if item == nil {
		return 0
	}
	health := item.HealthData
	if health == nil || health.Max == 0 {
		return uintptr(unsafe.Pointer(health))
	}
	packet := server.BuildShopItemHealthPacket4D87A0(item)
	binary.LittleEndian.PutUint16(packet[1:3], uint16(server.ObjectNetCode(item)))
	return uintptr(send(recipient, packet[:]))
}

func inventoryPutImpl4F3070(owner, item *server.Object, reportPickup bool) {
	PutInventoryItemInWorld_4F3070(GetServer().S(), owner, item, int32(bool2int(reportPickup)))
}

// PutInventoryItemInWorld_4F3070 routes the inventory change and its reports
// through the world performing the pickup.
func PutInventoryItemInWorld_4F3070(s *server.Server, owner, item *server.Object, reportPickup int32) {
	s.InventoryPutImpl4F3070(owner, item, reportPickup, server.InventoryPutRuntime4F3070{
		ReportPickup: func(index uint8, item *server.Object) {
			send := func(recipient int, packet []byte) int {
				return s.QueueSequencedImportantPacket_4E5390(recipient, packet, nil, 0)
			}
			send(int(index), inventoryPickupPacket4D8A60(item))
			reportItemHealth4D87A0(int(index), item, send)
		},
		ProtectItem: func(value uint32, item *server.Object) {
			updatePlayerProtectionItem(int32(value), item)
		},
	})
}

func PutInventoryItem_4F3070(owner, item *server.Object, reportPickup int) {
	inventoryPutImpl4F3070(owner, item, reportPickup != 0)
}

var objectNPCWeaponEquipFlags = func(item *server.Object) uint32 {
	return GetServer().S().Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(item)
}

var objectNPCArmorEquipFlags = func(item *server.Object) uint32 {
	return GetServer().S().Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70(item)
}
