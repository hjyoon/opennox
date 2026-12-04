package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

const shieldConflictingWeaponMask = 0x7ffe40c

var PlayerClassCanUseItem_57B3D0 func(item *server.Object, cl player.Class) bool

func reportInventoryDrop4D8B50(recipient int32, item *server.Object) int32 {
	packet := server.ObjectTypePacket(netmsg.MSG_REPORT_DROP, item)
	return sendEquipmentPacket(recipient, packet[:], 0)
}

func inventoryHasEquipment(owner, item *server.Object) bool {
	for candidate := owner.InvFirstItem; candidate != nil; candidate = candidate.InvNextItem {
		if candidate == item {
			return true
		}
	}
	return false
}

func reportEquipmentRemoval(update *server.PlayerUpdateData, local, remote *server.Object, report, broadcast int32) {
	if report != 0 {
		reportInventoryDequip4D8590(int32(update.Player.PlayerInd), local)
	}
	if broadcast != 0 {
		reportEquipmentDequip4D84C0(255, remote)
	}
}

func rejectEquipment(owner *server.Object, reason strman.ID, playSound bool) int {
	world := GetServer().S()
	world.NetPriMsgToPlayer(owner, reason, 0)
	if playSound {
		world.Audio.EventObj(925, owner, 2, owner.NetCode)
	}
	return 0
}

func Nox_xxx_itemApplyEngageEffect_4F2FF0(item, owner *server.Object) {
	server.ItemApplyEngageEffect4F2FF0(item, owner)
}

func Nox_xxx_itemApplyDisengageEffect_4F3030(item, owner *server.Object) {
	server.ItemApplyDisengageEffect4F3030(item, owner)
}

func playerCheckStrengthCall4F3180(player, item *server.Object) int32 {
	return GetServer().S().PlayerCheckStrength4F3180(player, item)
}

func playerTryEquipCall4F2F70(owner, item *server.Object) int32 {
	return server.PlayerTryEquip4F2F70(
		owner,
		item,
		func(owner, item *server.Object, flag1, flag2 int32) int32 {
			return int32(playerEquipWeapon53A420(owner, item, flag1, flag2 != 0))
		},
		func(owner, item *server.Object, flag1, flag2 int32) int32 {
			return int32(playerArmorEquip53E650(owner, item, flag1, flag2 != 0))
		},
	)
}

func Nox_xxx_playerTryEquip_4F2F70(owner, item *server.Object) bool {
	return playerTryEquipCall4F2F70(owner, item) != 0
}

func playerTryDequipCall4F2FB0(owner, item *server.Object) int32 {
	return server.PlayerTryDequip4F2FB0(
		owner,
		item,
		func(owner, item *server.Object, flag1, flag2 int32) int32 {
			return int32(playerDequipWeapon53A140(owner, item, flag1, flag2))
		},
		func(owner, item *server.Object, flag1, flag2 int32) int32 {
			return int32(playerArmorDequip53E430(owner, item, flag1, flag2))
		},
	)
}

func Nox_xxx_playerTryDequip_4F2FB0(owner, item *server.Object) bool {
	return playerTryDequipCall4F2FB0(owner, item) != 0
}

func inventoryDetachRuntime4ED0C0() server.InventoryDetachRuntime4ED0C0 {
	return server.InventoryDetachRuntime4ED0C0{
		GameFlag: func(flag uint32) uint32 {
			if noxflags.HasGame(noxflags.GameFlag(flag)) {
				return 1
			}
			return 0
		},
		NetReportDequip: func(index uint8, item *server.Object) {
			reportEquipmentDequip4D84C0(int32(index), item)
		},
		DequipArmor: func(owner, item *server.Object, mode, report int32) {
			playerArmorDequip53E430(owner, item, mode, report)
		},
		DequipWeapon: func(owner, item *server.Object, mode, report int32) {
			playerDequipWeapon53A140(owner, item, mode, report)
		},
		NetReportDrop: func(index uint8, item *server.Object) {
			reportInventoryDrop4D8B50(int32(index), item)
		},
		ProtectItem: func(value uint32, item *server.Object) {
			updatePlayerProtectionItem(int32(value), item)
		},
		NPCSetItemEquip: func(owner, item *server.Object, equipped int32) {
			owner.SetNPCItemEquipFlags(
				item,
				equipped == 1,
				objectNPCWeaponEquipFlags,
				objectNPCArmorEquipFlags,
			)
		},
	}
}

func detachInventoryItem_4ED0C0(owner, item *server.Object) {
	s := GetServer().S()
	s.DetachInventory4ED0C0(owner, item, inventoryDetachRuntime4ED0C0())
}

// DetachInventoryItem_4ED0C0 removes item from the owner's inventory and preserves
// the original dequip and drop reporting.
func DetachInventoryItem_4ED0C0(owner, item *server.Object) {
	detachInventoryItem_4ED0C0(owner, item)
}
