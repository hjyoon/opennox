package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

// GAME.EXE 00462508 pairs this drawable with the dequip report.
var weaponAwaitingDequip_6D7BF0 *client.Drawable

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
		typeID := GetServer().S().Weapons.WeaponTypeIndexForEquipBit_415840(mask)
		if item := inventoryStateFindType461600(uint32(typeID)); item != nil {
			return item
		}
	}
	return nil
}

func SwapAlternateEquipment_4672C0() {
	playerDrawable := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if playerDrawable == nil || memmap.Int32(0x5D4594, InGameHUDHiddenOffset_6E0174) != 0 || clientAbilityActive(1) {
		return
	}
	player := LocalClientPlayer_853BB0()
	if player == nil || playerDrawable.AnimationState == 34 {
		return
	}
	cursor := memmap.PtrT[ntype.Point32](0x5D4594, 1062572)
	bounds := memmap.PtrT[[4]int32](0x587000, 136336)
	if guiGeometryPointInRect4281F0(cursor, bounds) == 1 {
		Nox_xxx_cursorSetDraggedItem_477690(nil)
	}
	alternateCell := savedAlternateWeaponCell()
	alternate := inventoryAlternateWeaponDrawable()
	current := inventoryCurrentHandCodes()
	quiver := alternate != nil && clientInventoryAmmo(alternate.TypeIDVal) == 2
	// Save both equipped items when switching from a weapon and shield.
	swapShield := current[inventoryShieldHand] != 0 && !quiver &&
		(current[inventoryWeaponHand] != 0 || inventoryWeaponBlocksShield(alternate))
	if inventoryAlternateHands.shieldSelected || inventoryAlternateHands.pending != nil || swapShield {
		if switchInventoryAlternateHands(current, alternateCell) {
			Nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
		}
		return
	}

	if alternate != nil {
		if alternateCell.codes[0] == current[inventoryWeaponHand] {
			return
		}
		if quiver {
			weapons := &GetServer().S().Weapons
			if equipped := inventoryStateFindType461600(uint32(weapons.WeaponTypeIndexForEquipBit_415840(2))); equipped != nil {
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
		alternate.NetCode32 = alternateCell.codes[0]
		sendInventoryItem(netmsg.MSG_TRY_EQUIP, alternate)
		Nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
	}
}

func inventoryDequipForAlternate(equipped *client.Drawable) {
	weaponAwaitingDequip_6D7BF0 = equipped
	sendInventoryItem(netmsg.MSG_TRY_DEQUIP, equipped)
	Nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
}
