package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

// GAME.EXE 00462508 pairs this drawable with the dequip report.
var weaponAwaitingDequip_6D7BF0 *client.Drawable

func inventoryEquippedWeapon(weapons uint32) *client.Drawable {
	for bit := 2; bit < 27; bit++ {
		mask := uint32(1) << bit
		if weapons&mask == 0 {
			continue
		}
		typeID := GetServer().S().Weapons.WeaponTypeIndexForEquipBit_415840(mask)
		if item := findEquippedDrawableByType_461600(uint32(typeID)); item != nil {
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
	dragOrigin := memmap.PtrT[ntype.Point32](0x5D4594, inventoryDragOriginOffset_6D7C40)
	bounds := memmap.PtrT[[4]int32](0x587000, inventoryDollBoundsOffset_5A8490)
	if guiGeometryPointInRect4281F0(dragOrigin, bounds) == 1 {
		GetClient().Cli().SetDraggedItem_477690(nil)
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
	swapSingleAlternateWeapon_46732F(alternateCell, alternate, current[inventoryWeaponHand], player.WeaponEquip, quiver)
}

// GAME.EXE 0046732F–004673E6 (PE32 0x06732F–0x0673E6) uses the
// secondary inventory cell to reload a quiver or dequip and equip a weapon.
func swapSingleAlternateWeapon_46732F(alternateCell *inventoryCell, alternate *client.Drawable, equippedCode, weaponEquip uint32, quiver bool) {
	if alternate != nil {
		// The alternate loadout extension permits retaining the same weapon.
		if alternateCell.codes[0] == equippedCode {
			return
		}
		if quiver {
			weapons := &GetServer().S().Weapons
			if equipped := findEquippedDrawableByType_461600(uint32(weapons.WeaponTypeIndexForEquipBit_415840(2))); equipped != nil {
				inventoryDequipForAlternate(equipped)
			}
			return
		}
	}
	if equipped := inventoryEquippedWeapon(weaponEquip); equipped != nil {
		inventoryDequipForAlternate(equipped)
		return
	}
	if alternate != nil {
		alternate.NetCode32 = alternateCell.codes[0]
		sendInventoryItem(netmsg.MSG_TRY_EQUIP, alternate)
		Nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
	}
}

// GAME.EXE 00467363 (PE32 0x067363) records the item before requesting
// removal. The client's dequip report uses that item to continue the swap.
func inventoryDequipForAlternate(equipped *client.Drawable) {
	weaponAwaitingDequip_6D7BF0 = equipped
	sendInventoryItem(netmsg.MSG_TRY_DEQUIP, equipped)
	Nox_xxx_clientPlaySoundSpecial_452D80(895, 100)
}
