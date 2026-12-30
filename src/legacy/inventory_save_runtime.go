package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	inventoryBagRows  = 20
	inventoryRows     = inventoryBagRows + 1
	inventoryColumns  = 4
	inventoryStackMax = 32
)

type inventoryCell struct {
	drawable        *client.Drawable          // PE32 +0x00.
	codes           [inventoryStackMax]uint32 // PE32 +0x04. Stack item network codes.
	equipped        uint32                    // PE32 +0x84.
	alternate       uint32                    // PE32 +0x88.
	count           uint8                     // PE32 +0x8C.
	_               [3]byte
	reservedTail_90 uint32 // PE32 +0x90. Retains the 0x94-byte inventory cell stride.
}

// GAME.EXE uses the inventory grid at 006D4B38. Inventory callbacks retain
// cell addresses in equipment and drag state.
var inventoryGrid, _ = alloc.New([inventoryRows * inventoryColumns]inventoryCell{})

func saveInventoryCell(row, column int) *inventoryCell {
	return &inventoryGrid[row+inventoryRows*column]
}

func countInventoryGridItems_41B3B0() int {
	var count int
	for row := range inventoryBagRows {
		for column := range inventoryColumns {
			count += int(saveInventoryCell(row, column).count)
		}
	}
	return count
}

func inventoryPlayableCell(column, row int) *inventoryCell {
	if column < 0 || column >= inventoryColumns || row < 0 || row >= inventoryBagRows {
		return nil
	}
	return saveInventoryCell(row, column)
}

func inventoryCellItemCount_467810(column, row int) byte {
	if cell := inventoryPlayableCell(column, row); cell != nil {
		return cell.count
	}
	return 0
}

func inventoryCellItemCodes_467870(column, row int) *uint32 {
	if cell := inventoryPlayableCell(column, row); cell != nil {
		return &cell.codes[0]
	}
	return nil
}

func playerInventoryGridCodes41AC30(column, row int) []uint32 {
	count := inventoryCellItemCount_467810(column, row)
	if count == 0 {
		return nil
	}
	return append([]uint32(nil), unsafe.Slice(inventoryCellItemCodes_467870(column, row), int(count))...)
}

func savedAlternateWeaponCell() *inventoryCell {
	return *(**inventoryCell)(unsafe.Pointer(&clientItemStorageNative.secondarySelected))
}

func storeAlternateInventoryCell_6D7BE4(cell *inventoryCell) {
	storeForeignPointer(unsafe.Pointer(&clientItemStorageNative.secondarySelected), unsafe.Pointer(cell))
}

func alternateInventoryItemCode_4678B0() uint32 {
	if cell := savedAlternateWeaponCell(); cell != nil {
		return cell.codes[0]
	}
	return 0
}

func lastInventoryQuiverCode_4678C0() uint32 {
	return clientItemStorageNative.equippedItemCode
}

func playerInventorySelectedCodes41AC30() (secondary, quiver uint32) {
	return alternateInventoryItemCode_4678B0(), lastInventoryQuiverCode_4678C0()
}

func clearInventoryAlternateCell() {
	inventoryAlternateHands.returnWeapon = 0
	if previous := savedAlternateWeaponCell(); previous != nil {
		previous.alternate = 0
		storeAlternateInventoryCell_6D7BE4(nil)
	}
}

func sendSavedSecondaryWeapon(recipient int32, item *server.Object, status byte) int32 {
	code := uint16(GetServer().S().GetUnitNetCode(item))
	packet := [4]byte{0xe0, byte(code), byte(code >> 8), status}
	return enqueueImportantPacket_4E5030(recipient, packet[:], nil, 0, server.ImportantPacketSequenced)
}

func sendSavedQuiver(recipient int32, item *server.Object) int32 {
	code := uint16(GetServer().S().GetUnitNetCode(item))
	packet := [3]byte{0xe1, byte(code), byte(code >> 8)}
	return enqueueImportantPacket_4E5030(recipient, packet[:], nil, 0, server.ImportantPacketSequenced)
}

func sendInventoryLoaded(recipient int32) int32 {
	packet := [1]byte{113}
	return enqueueImportantPacket_4E5030(recipient, packet[:], nil, 0, server.ImportantPacketSequenced)
}

func playerInventoryNotifyLoaded41AC30(ind byte) {
	sendInventoryLoaded(int32(ind))
}
