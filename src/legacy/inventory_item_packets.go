package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

func queueInventoryPacket(packet []byte) int32 {
	return int32(bool2int(GetServer().S().NetList.AddToMsgListCli(31, 0, packet)))
}

func sendInventoryItem(op netmsg.Op, drawable *client.Drawable) int32 {
	packet := [3]byte{byte(op)}
	binary.LittleEndian.PutUint16(packet[1:], uint16(objectFieldDrawableCode578B00(drawable)))
	return queueInventoryPacket(packet[:])
}

func firstInventoryItem(typeID uint32) *inventoryCell {
	for row := range inventoryRows {
		for column := range inventoryColumns {
			if cell := inventoryItemCell(row, column, typeID); cell != nil {
				return cell
			}
		}
	}
	return nil
}

func firstInventoryStackCount_467850(typeID uint32) byte {
	if cell := firstInventoryItem(typeID); cell != nil {
		return cell.count
	}
	return 0
}

func useInventoryPotion(typeID int32) {
	if memmap.Int32(0x5D4594, InGameHUDHiddenOffset_6E0174) == 1 || checkPauseNative413A50() != 0 {
		return
	}
	if cell := firstInventoryItem(uint32(typeID)); cell != nil {
		cell.drawable.NetCode32 = cell.codes[0]
		sendInventoryItem(netmsg.MSG_TRY_USE, cell.drawable)
	}
}

func useQuickPotion(itemTypeOffset uintptr) {
	if memmap.Int32(0x5D4594, InGameHUDHiddenOffset_6E0174) == 0 {
		if item := memmap.Int32(0x5D4594, itemTypeOffset); item != 0 {
			useInventoryPotion(item)
		}
	}
}

func Nox_client_quickHealthPotion_472220()     { useQuickPotion(quickHealthItemTypeOffset_6DE898) }
func Nox_client_quickManaPotion_472240()       { useQuickPotion(quickManaItemTypeOffset_6DEAB0) }
func Nox_client_quickCurePoisonPotion_472260() { useQuickPotion(quickCureItemTypeOffset_6DECC8) }
