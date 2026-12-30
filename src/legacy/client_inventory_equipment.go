package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/client"
)

func clientInventoryAmmo(typeID uint32) uint32 {
	return GetServer().S().Weapons.WeaponEquipBitForTypeIndex_415880(int(int32(typeID)))
}

func detachEquippedInventoryDrawable_461F90(code uint32) *client.Drawable {
	heads := inventoryStateNativeHeads()
	for slot, head := range heads {
		for item := head; item != nil; item = item.NextDrawable {
			if item.NetCode32 != code {
				continue
			}
			prev, next := item.PreviousDrawable, item.NextDrawable
			if prev != nil {
				prev.NextDrawable = next
			} else {
				heads[slot] = next
			}
			if next != nil {
				next.PreviousDrawable = prev
			}
			if uint32(item.ObjClass)&0x1000 != 0 || clientInventoryAmmo(item.TypeIDVal) == 2 ||
				clientInventoryAmmo(item.TypeIDVal) == 128 {
				hideClientCharges_470D70()
			}
			item.NextDrawable, item.PreviousDrawable = nil, nil
			return item
		}
	}
	return nil
}

func inventoryEquipmentSlot_4622E0(drawable *client.Drawable) int {
	primary, secondary := uint32(drawable.ObjClass), uint32(drawable.SubClass())
	if primary&0x1000000 != 0 && secondary&2 != 0 {
		return 0
	}
	if primary&0x2000000 != 0 {
		switch {
		case secondary&1 != 0:
			return 1
		case secondary&0x144 != 0:
			return 2
		case secondary&0x90 != 0:
			return 3
		case secondary&0x20 != 0:
			return 4
		case secondary&2 != 0:
			return bowOrShieldInventorySlot_6D4AC4
		case secondary&8 != 0:
			return 5
		}
	}
	if primary&0x1000000 != 0 {
		if secondary&4 != 0 {
			return bowOrShieldInventorySlot_6D4AC4
		}
		return primaryWeaponInventorySlot_6D4AC0
	}
	if primary&0x1000 != 0 {
		return primaryWeaponInventorySlot_6D4AC0
	}
	return 9
}

func insertEquippedInventoryDrawable_4623E0(item *client.Drawable, slot int) *client.Drawable {
	heads := inventoryStateNativeHeads()
	if slot < 0 || slot >= len(heads) {
		return nil
	}
	head := heads[slot]
	var previous *client.Drawable
	if uint32(item.ObjClass)&0x2000000 != 0 && uint32(item.SubClass())&0x150 != 0 {
		for tail := head; tail != nil; tail = tail.NextDrawable {
			previous = tail
		}
		if previous != nil && uint32(item.SubClass())&0x40 != 0 &&
			uint32(previous.ObjClass)&0x2000000 != 0 && uint32(previous.SubClass())&0x100 != 0 {
			previous = previous.PreviousDrawable
		}
	}
	if previous != nil {
		item.NextDrawable = previous.NextDrawable
		if item.NextDrawable != nil {
			item.NextDrawable.PreviousDrawable = item
		}
		previous.NextDrawable = item
		item.PreviousDrawable = previous
		return previous
	}
	item.PreviousDrawable = nil
	item.NextDrawable = head
	if head != nil {
		head.PreviousDrawable = item
	}
	heads[slot] = item
	return head
}

func applyInventoryDequipReport_4624D0(code uint32) int {
	equipped := detachEquippedInventoryDrawable_461F90(code)
	if equipped == nil {
		return 0
	}
	source, _ := findInventoryCode(code)
	if source == nil {
		return GetClient().FreeDrawable_45A4B0(equipped)
	}
	source.equipped = 0
	if weaponAwaitingDequip_6D7BF0 != equipped {
		alternate := savedAlternateWeaponCell()
		if clientInventoryAmmo(equipped.TypeIDVal)&0xc != 0 && alternate != nil &&
			alternate.drawable != nil && clientInventoryAmmo(alternate.drawable.TypeIDVal) == 2 {
			alternate.alternate = 0
			setInventoryAlternate(nil)
		}
		return GetClient().FreeDrawable_45A4B0(equipped)
	}
	weaponAwaitingDequip_6D7BF0 = nil
	if alternate := savedAlternateWeaponCell(); alternate != nil && alternate.drawable != nil {
		legacyWords.pendingReturnWeaponCode_6D7BF4 = legacyUint32(equipped.NetCode32)
		alternate.drawable.NetCode32 = alternate.codes[0]
		sendInventoryItem(netmsg.MSG_TRY_EQUIP, alternate.drawable)
	} else {
		setInventoryAlternate(source)
		source.alternate = 1
	}
	return GetClient().FreeDrawable_45A4B0(equipped)
}

func removeDroppedInventoryItem_461A80(code uint32) {
	// Losing the return weapon should not turn its empty off-hand slot into an
	// instruction to stow the only equipped shield on the next switch.
	lostReturnWeapon := inventoryAlternateHands.returnWeapon == code && inventoryAlternateHands.shield == 0
	if code != 0 && (inventoryAlternateHands.shield == code || lostReturnWeapon) {
		clearInventoryAlternateShield()
	}
	if cell, index := findInventoryCode(code); cell != nil {
		refresh := cell.drawable != nil && uint32(cell.drawable.ObjClass)&0x10 != 0
		removeInventoryStackEntry_461E60(cell, uint32(index))
		cell.equipped = 0
		compactClientInventory_461B50()
		if drawable := detachEquippedInventoryDrawable_461F90(code); drawable != nil {
			GetClient().FreeDrawable_45A4B0(drawable)
		}
		if refresh {
			refreshQuickPotionItems_472310()
		}
		return
	}
	dragged := clientInventoryDragged
	if dragged == nil || dragged.NetCode32 != code {
		printInventoryMessage("DroppedNotFound")
		return
	}
	if uint32(dragged.ObjClass)&0x10 != 0 {
		refreshQuickPotionItems_472310()
	}
	GetClient().FreeDrawable_45A4B0(dragged)
	setInventoryDragged(nil)
	legacyWords.inventoryDraggingEquippedItem_6D4A94 = 0
	GetClient().Cli().ClearDraggedItem_4776A0()
}

func applyInventoryEquipReport_462040(code uint32) {
	cell, _ := findInventoryCode(code)
	var source *client.Drawable
	if cell != nil {
		source = cell.drawable
	} else {
		source = clientInventoryDragged
	}
	// The stack owns an item's net code until the sprite is being dragged.
	if source == nil || cell == nil && source.NetCode32 != code {
		printInventoryMessage("EquippedNotFound")
		return
	}
	slot := inventoryEquipmentSlot_4622E0(source)
	if slot == 9 {
		printInventoryMessage("TooManyEquipped")
		return
	}
	equipped := cloneInventoryDrawable(source)
	if equipped == nil {
		printInventoryMessage("DrawablesExhausted")
		return
	}
	equipped.NetCode32 = code
	insertEquippedInventoryDrawable_4623E0(equipped, slot)
	if inventoryAlternateHands.pending == nil && inventoryAlternateHands.shield == code {
		clearInventoryAlternateShield()
	}
	if cell != nil {
		cell.equipped = 1
		if cell.alternate != 0 {
			setInventoryAlternate(nil)
			cell.alternate = 0
		}
	}
	if uint32(equipped.ObjClass)&0x1000000 != 0 && uint32(equipped.SubClass())&0xc != 0 {
		equipClientInventoryAmmo()
	}
	if slot == 0 {
		clientItemStorageNative.equippedItemCode = equipped.NetCode32
	}
	if item := inventoryDrawableItemData(equipped); item.CurrentCharges >= 0 {
		setClientCharges_470D90(int32(item.CurrentCharges), int32(item.MaxCharges))
	}
	if code := legacyWords.pendingReturnWeaponCode_6D7BF4; code != 0 {
		if alternate, _ := findInventoryCode(uint32(code)); alternate != nil {
			alternate.alternate = 1
			setInventoryAlternate(alternate)
			legacyWords.pendingReturnWeaponCode_6D7BF4 = 0
		}
	}
}

func equipClientInventoryAmmo() {
	if code := clientItemStorageNative.equippedItemCode; code != 0 {
		if cell, _ := findInventoryCode(uint32(code)); cell != nil && cell.drawable != nil {
			cell.drawable.NetCode32 = cell.codes[0]
			sendInventoryItem(netmsg.MSG_TRY_EQUIP, cell.drawable)
			return
		}
	}
	for row := range inventoryRows - 1 {
		for column := range inventoryColumns {
			cell := saveInventoryCell(row, column)
			drawable := cell.drawable
			if cell.count != 0 && drawable != nil && uint32(drawable.ObjClass)&0x1000000 != 0 && uint32(drawable.SubClass()) == 2 {
				drawable.NetCode32 = cell.codes[0]
				sendInventoryItem(netmsg.MSG_TRY_EQUIP, drawable)
				return
			}
		}
	}
}
