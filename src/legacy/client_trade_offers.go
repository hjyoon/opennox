package legacy

import (
	"encoding/binary"
	"slices"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const tradeUnstackable = 0x13001000
const tradeStringsFile = `C:\NoxPost\src\client\Gui\GUITrade.c`
const tradeGoldTextCapacity = 16

// The slot counts and gold labels use signed DWORD formatting in GAME.EXE.
// PE32 file offsets 0x1B3F9C and 0x1B4004 contain these formats.
var tradeGoldFormat = [...]uint16{'%', 'd', 0}
var tradeGoldNeededFormat = [...]uint16{'(', '%', 'd', ')', 0}

// The PE32 slot arrays are column-major. The original search and reset
// loops traverse the visible rows from left to right.
var tradeSlotVisualOrder = [...]int{0, 2, 1, 3}

func formatTradeNumber(output []uint16, format *uint16, amount int32) int32 {
	values := [...]formatValue{{number: amount}}
	return formatWithArgs(&output[0], uintptr(len(output)), format, formatArguments{values: values[:]})
}

func loadClientTradeString(key string) *uint16 {
	return loadLocalizedString(key, tradeStringsFile)
}

func removeTradeSlotItemID_4C1710(slot *tradeOfferSlot, id uint32) int32 {
	if slot == nil {
		return tradeSlotCapacity
	}
	items := slot.itemNetCodes[:]
	index := slices.Index(items, id)
	if index < 0 {
		return tradeSlotCapacity
	}
	last := len(items) - 1
	result := uint32(index)
	if index < last {
		// GAME.EXE leaves the last copied item code in EAX.
		result = items[last]
		copy(items[index:], items[index+1:])
	}
	items[last] = 0
	return int32(result)
}

func tradeSlotContainsItemID_4C1760(slot *tradeOfferSlot, id uint32) bool {
	return slot != nil && slot.itemCount != 0 && slices.Contains(slot.itemNetCodes[:], id)
}

func tradeSlotAcceptsThing_4C18E0(slot *tradeOfferSlot, thing uint32) bool {
	if slot == nil {
		return false
	}
	if slot.itemCount == 0 {
		return true
	}
	drawable := slot.displayDrawable
	return drawable != nil && drawable.TypeIDVal == thing && drawable.ObjClass&tradeUnstackable == 0
}

func findLocalTradeOfferSlot_4C1910(thing uint32) *tradeOfferSlot {
	return findTradeOfferSlot(false, thing)
}

func findRemoteTradeOfferSlot_4C19C0(thing uint32) *tradeOfferSlot {
	return findTradeOfferSlot(true, thing)
}

func findTradeOfferSlot(remote bool, thing uint32) *tradeOfferSlot {
	for _, index := range tradeSlotVisualOrder {
		slot := tradeOfferAt(remote, index)
		if item := slot.displayDrawable; item != nil && slot.itemCount < tradeSlotCapacity &&
			item.TypeIDVal == thing && item.ObjClass&tradeUnstackable == 0 {
			return slot
		}
	}
	for _, index := range tradeSlotVisualOrder {
		if slot := tradeOfferAt(remote, index); slot.displayDrawable == nil {
			return slot
		}
	}
	return nil
}

// addTradeOffer_4C1790 inserts the item into the local or remote offer.
// GAME.EXE PE32 file offset 0x0C1790.
func addTradeOffer_4C1790(packet []byte) *tradeOfferSlot {
	if tradeActive_716D98 == 0 || len(packet) < server.TradeP2PItemPacketSize50FAE0 {
		return nil
	}
	tradeLocalAccepted_716D84, tradeRemoteAccepted_716D88 = 0, 0
	thingIndex := uint32(binary.LittleEndian.Uint16(packet[3:5]))
	storage := clientItemStorageNative
	slot, remote := (*tradeOfferSlot)(storage.tradeRemote), true
	if packet[2] == 1 {
		slot, remote = (*tradeOfferSlot)(storage.tradeLocal), false
	}
	if !tradeSlotAcceptsThing_4C18E0(slot, thingIndex) || slot.itemCount >= tradeSlotCapacity {
		if remote {
			slot = findRemoteTradeOfferSlot_4C19C0(thingIndex)
		} else {
			slot = findLocalTradeOfferSlot_4C1910(thingIndex)
		}
	}
	if slot == nil || slot.itemCount >= tradeSlotCapacity {
		return nil
	}
	if slot.displayDrawable == nil {
		slot.displayDrawable = GetClient().NewDrawableForThing_45A240(int(thingIndex))
		if slot.displayDrawable == nil {
			return nil
		}
		if slot.displayDrawable.ObjClass&tradeUnstackable != 0 {
			var modifiers [4]unsafe.Pointer
			for i, id := range packet[11:server.TradeP2PItemPacketSize50FAE0] {
				if id != 0xff {
					modifiers[i] = GetServer().S().Modif.ModifierEffectByIndex_413330(int(id)).C()
				}
			}
			fields := inventoryDrawableItemData(slot.displayDrawable)
			fields.EffectivenessModifier, fields.MaterialModifier = modifiers[0], modifiers[1]
			fields.FirstEnchantment, fields.SecondEnchantment = modifiers[2], modifiers[3]
		}
		slot.itemCount, slot.totalGoldValue = 0, 0
	}
	slot.itemNetCodes[slot.itemCount] = uint32(binary.LittleEndian.Uint16(packet[5:7]))
	slot.itemCount++
	slot.totalGoldValue += binary.LittleEndian.Uint32(packet[7:11])
	storage.tradeLocal, storage.tradeRemote = nil, nil
	return slot
}

// updateTradeGoldLabels_4C1B50 formats the two gold offers and the additional
// gold needed in a vendor trade. GAME.EXE PE32 file offset 0x0C1B50.
func updateTradeGoldLabels_4C1B50(packet []byte) int32 {
	if tradeActive_716D98 == 0 || len(packet) < server.TradeP2PBalancePacketSize50FA00 {
		return int32(clientTradeState_4C12C0())
	}
	localGold := int32(binary.LittleEndian.Uint32(packet[2:6]))
	goldNeeded := int32(binary.LittleEndian.Uint32(packet[6:10]))
	remoteGold := int32(binary.LittleEndian.Uint32(packet[10:14]))
	localLabel := memmap.PtrT[[tradeGoldTextCapacity]uint16](0x5D4594, tradeLocalGoldTextOffset_716AC4)
	formatTradeNumber(localLabel[:], &tradeGoldFormat[0], localGold)
	neededLabel := memmap.PtrT[[tradeGoldTextCapacity]uint16](0x5D4594, tradeGoldNeededTextOffset_716D38)
	if goldNeeded != 0 {
		formatTradeNumber(neededLabel[:], &tradeGoldNeededFormat[0], goldNeeded)
	} else {
		copyLegacyWide(&neededLabel[0], memmap.PtrUint16(0x5D4594, tradeNoGoldNeededTextOffset_716DAC))
	}
	remoteLabel := memmap.PtrT[[tradeGoldTextCapacity]uint16](0x5D4594, tradeRemoteGoldTextOffset_716A38)
	return formatTradeNumber(remoteLabel[:], &tradeGoldFormat[0], remoteGold)
}

// updateTradeAcceptance_4C1BC0 reads the recipient-relative acceptance bits.
// GAME.EXE PE32 file offset 0x0C1BC0.
func updateTradeAcceptance_4C1BC0(packet []byte) int32 {
	if tradeActive_716D98 != 0 && len(packet) >= server.TradeP2PStatusPacketSize50F720 {
		flags := packet[2]
		tradeLocalAccepted_716D84 = uint32(flags & 1)
		tradeRemoteAccepted_716D88 = uint32((flags >> 1) & 1)
	}
	return int32(clientTradeState_4C12C0())
}

func resetTradeOfferSlots() {
	for side := range tradeClientStorage {
		for _, index := range tradeSlotVisualOrder {
			slot := &tradeClientStorage[side][index]
			if slot.displayDrawable != nil {
				GetClient().FreeDrawable_45A4B0(slot.displayDrawable)
			}
			*slot = tradeOfferSlot{}
		}
	}
}

// removeTradeOffer_4C15D0 scans the offer grids in visual order and deducts
// one item's share of its slot value. GAME.EXE PE32 file offset 0x0C15D0.
func removeTradeOffer_4C15D0(packet []byte) int32 {
	if tradeActive_716D98 == 0 || len(packet) < server.TradeP2PRemovePacketSize50FF90 {
		return 0
	}
	itemNetCode := uint32(binary.LittleEndian.Uint16(packet[2:4]))
	for side := range tradeClientStorage {
		for _, index := range tradeSlotVisualOrder {
			slot := &tradeClientStorage[side][index]
			items := slot.itemNetCodes[:min(slot.itemCount, tradeSlotCapacity)]
			if !slices.Contains(items, itemNetCode) {
				continue
			}
			slot.totalGoldValue -= slot.totalGoldValue / slot.itemCount
			removeTradeSlotItemID_4C1710(slot, itemNetCode)
			slot.itemCount--
			if slot.itemCount == 0 {
				GetClient().FreeDrawable_45A4B0(slot.displayDrawable)
				slot.displayDrawable, slot.totalGoldValue = nil, 0
			}
			return int32(slot.itemCount)
		}
	}
	printLocalizedCenterMessage("TradeGUIItemNotFound", tradeStringsFile)
	return 0
}
