package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

const inventoryStringsFile = `C:\\NoxPost\\src\\Client\\Gui\\guiinv.c`

func printInventoryMessage(key string) {
	printCenteredText445490(loadLocalizedString(key, inventoryStringsFile))
}

func reportInventorySecondary(drawable *client.Drawable) int32 {
	packet := [3]byte{0xe0}
	binary.LittleEndian.PutUint16(packet[1:], uint16(objectFieldDrawableCode578B00(drawable)))
	return int32(Nox_xxx_netClientSend2_4E53C0(31, packet[:], nil, 1))
}

func clearInventoryAlternateMarkers() {
	for row := range inventoryRows {
		for column := range inventoryColumns {
			if cell := saveInventoryCell(row, column); cell.count != 0 {
				cell.alternate = 0
			}
		}
	}
}

func setInventoryAlternate(cell *inventoryCell) int32 {
	return setInventoryAlternateItem(cell, 0)
}

func setInventoryAlternateItem(cell *inventoryCell, index uint32) int32 {
	inventoryAlternateHands.returnWeapon = 0
	inventoryAlternateHands.previousSelection = inventoryAlternateSelection{}
	clientItemStorageNative.secondaryPrevious = 0
	if previous := savedAlternateWeaponCell(); previous != nil {
		clientItemStorageNative.secondaryPrevious = previous.codes[0]
	}
	if cell != nil && cell.drawable == nil {
		cell = nil
	}
	storeForeignPointer(unsafe.Pointer(&clientItemStorageNative.secondarySelected), unsafe.Pointer(cell))
	clearInventoryAlternateMarkers()
	if cell == nil {
		return reportInventorySecondary(nil)
	}
	cell.codes[0], cell.codes[index] = cell.codes[index], cell.codes[0]
	cell.drawable.NetCode32 = cell.codes[0]
	cell.alternate = 1
	return reportInventorySecondary(cell.drawable)
}

func findInventoryCode(netCode uint32) (*inventoryCell, uint32) {
	for row := range inventoryRows {
		for column := range inventoryColumns {
			cell := saveInventoryCell(row, column)
			for index, code := range unsafe.Slice(&cell.codes[0], int(cell.count)) {
				if code == netCode {
					return cell, uint32(index)
				}
			}
		}
	}
	return nil, 0
}

func inventoryDrawableItemData(drawable *client.Drawable) *client.DrawableUnionItem {
	return (*client.DrawableUnionItem)(unsafe.Pointer(&drawable.Union))
}

func cloneInventoryDrawable(source *client.Drawable) *client.Drawable {
	drawable := GetClient().NewDrawableForThing_45A240(int(int32(source.TypeIDVal)))
	if drawable != nil {
		drawable.ObjFlags |= 0x40000000
		*inventoryDrawableItemData(drawable) = *inventoryDrawableItemData(source)
		drawable.InventoryCopyTail = source.InventoryCopyTail
		drawable.ItemDurability, drawable.ItemMaxDurability = source.ItemDurability, source.ItemMaxDurability
	}
	return drawable
}

func markInventoryEquipped(cell *inventoryCell, code uint32) {
	cell.equipped = 0
	for _, head := range inventoryStateNativeHeads() {
		for equipped := head; equipped != nil; equipped = equipped.NextDrawable {
			if equipped.NetCode32 != code {
				continue
			}
			cell.equipped = 1
			if cell.alternate != 0 {
				setInventoryAlternate(nil)
				cell.alternate = 0
			}
			return
		}
	}
}

func placeInventoryDrawable(drawable *client.Drawable, column, row int32) bool {
	if drawable == nil || inventoryStateBounds464B40(column, row) == 0 {
		return false
	}
	cell := saveInventoryCell(int(row), int(column))
	count := int(cell.count)
	if count != 0 && (drawable.ObjClass&0x4000000 != 0 ||
		cell.drawable == nil || cell.drawable.TypeIDVal != drawable.TypeIDVal) {
		return false
	}
	if count >= inventoryStackMax {
		return false
	}
	if count == 0 {
		cell.drawable = cloneInventoryDrawable(drawable)
		if cell.drawable == nil {
			printInventoryMessage("DrawablesExhausted")
			return false
		}
	}
	cell.codes[count] = drawable.NetCode32
	cell.count++
	markInventoryEquipped(cell, drawable.NetCode32)
	return true
}
