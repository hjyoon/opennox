package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

var inventorySwitchingWeapon *client.Drawable

const clientAbilityTableOffset = 1047764

type clientAbilityState struct {
	id, field4        uint32
	available, active uint32
	reward, frame     uint32
}

func clientAbilityStates() []clientAbilityState {
	return memmap.PtrT[[6]clientAbilityState](0x5D4594, clientAbilityTableOffset)[1:]
}

func clientAbilityActive(id uint32) bool {
	mask := uint32(1) << (id & 31)
	for _, state := range clientAbilityStates() {
		if state.id == id {
			return state.active&mask != 0
		}
	}
	return false
}

func inventoryEquippedWeapon(weapons uint32) *client.Drawable {
	for bit := 2; bit < 27; bit++ {
		mask := uint32(1) << bit
		if weapons&mask == 0 {
			continue
		}
		typeID := GetServer().S().Weapons.Sub_415840(mask)
		if item := inventoryStateFindType461600(uint32(typeID)); item != nil {
			return item
		}
	}
	return nil
}

func Nox_client_invAlterWeapon_4672C0() {
	local := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if local == nil || memmap.Int32(0x5D4594, 1096672) != 0 || clientAbilityActive(1) {
		return
	}
	player := Get_dword_8531A0_2576()
	if player == nil || local.AnimInd == 34 {
		return
	}
	cursor := memmap.PtrT[ntype.Point32](0x5D4594, 1062572)
	bounds := memmap.PtrT[[4]int32](0x587000, 136336)
	if guiGeometryPointInRect4281F0(cursor, bounds) == 1 {
		Nox_xxx_cursorSetDraggedItem_477690(nil)
	}
	cell := savedAlternateWeaponCell()
	alternate := inventoryAlternateWeaponDrawable()
	current := inventoryCurrentHandCodes()
	// A two-handed alternate displaces the shield. An empty alternate stows
	// both equipped items. Save the displaced shield in either case.
	stowShield := current[inventoryShieldHand] != 0 &&
		(inventoryWeaponBlocksShield(alternate) || alternate == nil && current[inventoryWeaponHand] != 0)
	if inventoryAlternateHands.shieldSelected || inventoryAlternateHands.pending != nil || stowShield {
		if switchInventoryAlternateHands(current, cell) {
			Nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
		}
		return
	}

	if alternate != nil {
		if cell.codes[0] == current[inventoryWeaponHand] {
			return
		}
		weapons := &GetServer().S().Weapons
		if weapons.Nox_xxx_ammoCheck_415880(int(int32(alternate.TypeIDVal))) == 2 {
			if equipped := inventoryStateFindType461600(uint32(weapons.Sub_415840(2))); equipped != nil {
				inventoryDequipForAlternate(equipped)
			}
			return
		}
	}
	if equipped := inventoryEquippedWeapon(player.WeaponEquip); equipped != nil {
		inventoryDequipForAlternate(equipped)
		return
	}
	if alternate != nil {
		alternate.NetCode32 = cell.codes[0]
		sendInventoryItem(netmsg.MSG_TRY_EQUIP, alternate)
		Nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
	}
}

func inventoryDequipForAlternate(equipped *client.Drawable) {
	inventorySwitchingWeapon = equipped
	sendInventoryItem(netmsg.MSG_TRY_DEQUIP, equipped)
	Nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
}
