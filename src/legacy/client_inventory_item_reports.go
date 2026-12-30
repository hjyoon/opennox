package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func setInventoryItemHealth_4675E0(code uint32, current, maximum uint16) uint16 {
	var item *client.Drawable
	if cell, _ := findInventoryCode(code); cell != nil {
		item = cell.drawable
	}
	if item == nil {
		item = findDraggedInventoryItem(code)
	}
	if item == nil {
		return 0
	}
	item.ItemDurability, item.ItemMaxDurability = current, maximum
	return maximum
}

func setInventoryItemCharges_467930(code uint32, current, maximum int32) *client.Drawable {
	if code == 0 {
		return nil
	}
	cell, _ := findInventoryCode(code)
	if cell == nil || cell.drawable == nil {
		return nil
	}
	item := cell.drawable
	data := inventoryDrawableItemData(item)
	data.CurrentCharges, data.MaxCharges = int16(current), int16(maximum)
	if cell.equipped == 1 {
		setClientCharges_470D90(current, maximum)
	}
	return item
}

func syncAlternateWeaponSelection_467750(code uint32, rejected byte) int32 {
	previous := savedAlternateWeaponCell()
	previousSelection := inventoryAlternateHands.previousSelection
	inventoryAlternateHands.previousSelection = inventoryAlternateSelection{}
	// The host can reject a temporarily unusable weapon as a secondary.
	// Keep an automatic return selection for retrying the normal equip action.
	if code == 0 && rejected == 1 && inventoryAlternateHands.returnWeapon != 0 &&
		previous != nil && previous.count != 0 && previous.codes[0] == inventoryAlternateHands.returnWeapon {
		clientItemStorageNative.secondaryPrevious = 0
		return 0
	}
	if code != 0 {
		if cell, index := findInventoryCode(code); cell != nil {
			inventoryAlternateHands.returnWeapon = 0
			inventoryAlternateHands.emptyWeapon = false
			if previous != nil {
				previous.alternate = 0
			}
			cell.codes[0], cell.codes[index] = cell.codes[index], cell.codes[0]
			if cell.drawable != nil {
				cell.drawable.NetCode32 = code
			}
			storeForeignPointer(unsafe.Pointer(&clientItemStorageNative.secondarySelected), unsafe.Pointer(cell))
			cell.alternate = 1
			return 1
		}
	} else {
		clearInventoryAlternateCell()
	}
	if rejected != 0 {
		if rejected != 1 {
			return 0
		}
		printInventoryMessage("Weapon2CantUse")
		var restoredWeapon uint32
		if code := clientItemStorageNative.secondaryPrevious; code != 0 {
			if cell, index := findInventoryCode(code); cell != nil && cell.drawable != nil {
				setInventoryAlternateItem(cell, index)
				restoredWeapon = code
			}
		}
		if code == 0 && previousSelection != (inventoryAlternateSelection{}) {
			if previousSelection.shield != 0 && !inventoryShieldDrawable(findClientInventoryDrawable_4676D0(previousSelection.shield)) {
				previousSelection.shield = 0
				previousSelection.shieldSelected = false
			}
			if previousSelection.returnWeapon != restoredWeapon {
				previousSelection.returnWeapon = 0
			}
			inventoryAlternateHands.inventoryAlternateSelection = previousSelection
		}
		if restoredWeapon != 0 {
			return 0
		}
	}
	clientItemStorageNative.secondaryPrevious = 0
	return 0
}

func reportInventoryPickupFailure(code uint16) int {
	packet := [3]byte{0xf1}
	binary.LittleEndian.PutUint16(packet[1:], code)
	return Nox_xxx_netClientSend2_4E53C0(31, packet[:], nil, 0)
}
