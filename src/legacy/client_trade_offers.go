package legacy

import (
	"encoding/binary"
	"slices"
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const tradeUnstackable = 0x13001000
const tradeStringsFile = `C:\NoxPost\src\client\Gui\GUITrade.c`

func loadClientTradeString(key string) *uint16 {
	return loadLocalizedString(key, tradeStringsFile)
}

func removeTradeSlotID(slot *tradeOfferSlot, id uint32) int {
	if slot == nil {
		return tradeSlotCapacity
	}
	items := slot.itemIDs[:min(slot.count, tradeSlotCapacity)]
	index := slices.Index(items, id)
	if index < 0 {
		return tradeSlotCapacity
	}
	copy(items[index:], items[index+1:])
	items[len(items)-1] = 0
	return index
}

func tradeSlotContains(slot *tradeOfferSlot, id uint32) bool {
	return slot != nil && slices.Contains(slot.itemIDs[:min(slot.count, tradeSlotCapacity)], id)
}

func tradeSlotAccepts(slot *tradeOfferSlot, thing uint32) bool {
	if slot == nil || slot.count >= tradeSlotCapacity {
		return false
	}
	if slot.count == 0 {
		return true
	}
	drawable := slot.drawable
	return drawable != nil && drawable.TypeIDVal == thing && drawable.ObjClass&tradeUnstackable == 0
}

func findTradeOfferSlot(remote bool, thing uint32) *tradeOfferSlot {
	indices := [...]int{0, 2, 1, 3}
	for _, index := range indices {
		slot := tradeOfferAt(remote, index)
		if item := slot.drawable; item != nil && slot.count < tradeSlotCapacity &&
			item.TypeIDVal == thing && item.ObjClass&tradeUnstackable == 0 {
			return slot
		}
	}
	for _, index := range indices {
		if slot := tradeOfferAt(remote, index); slot.drawable == nil {
			return slot
		}
	}
	return nil
}

func addTradeOffer(pointer unsafe.Pointer) *tradeOfferSlot {
	if tradeActive == 0 || pointer == nil {
		return nil
	}
	tradeLocalAccepted, tradeRemoteAccepted = 0, 0
	packet := unsafe.Slice((*byte)(pointer), 11)
	thing := uint32(binary.LittleEndian.Uint16(packet[3:5]))
	storage := clientItemStorageNative
	slot, remote := (*tradeOfferSlot)(storage.tradeRemote), true
	if packet[2] == 1 {
		slot, remote = (*tradeOfferSlot)(storage.tradeLocal), false
	}
	if !tradeSlotAccepts(slot, thing) {
		slot = findTradeOfferSlot(remote, thing)
	}
	if slot == nil || slot.count >= tradeSlotCapacity {
		return nil
	}
	if slot.drawable == nil {
		slot.drawable = GetClient().NewDrawableForThing_45A240(int(int32(thing)))
		if slot.drawable == nil {
			return nil
		}
		if slot.drawable.ObjClass&tradeUnstackable != 0 {
			var modifiers [4]unsafe.Pointer
			ids := (*[4]byte)(unsafe.Add(pointer, 11))
			for i, id := range ids {
				if id != 0xff {
					modifiers[i] = GetServer().S().Modif.ModifierEffectByIndex_413330(int(id)).C()
				}
			}
			fields := inventoryDrawableItemData(slot.drawable)
			fields.EffectivenessModifier, fields.MaterialModifier = modifiers[0], modifiers[1]
			fields.FirstEnchantment, fields.SecondEnchantment = modifiers[2], modifiers[3]
		}
		slot.count, slot.total = 0, 0
	}
	slot.itemIDs[slot.count] = uint32(binary.LittleEndian.Uint16(packet[5:7]))
	slot.count++
	slot.total += binary.LittleEndian.Uint32(packet[7:11])
	storage.tradeLocal, storage.tradeRemote = nil, nil
	return slot
}

func updateTradeOfferTotals(pointer unsafe.Pointer) int32 {
	if tradeActive == 0 || pointer == nil {
		return int32(tradeActive)
	}
	packet := unsafe.Slice((*byte)(pointer), 14)
	playerTotal := strconv.FormatInt(int64(int32(binary.LittleEndian.Uint32(packet[2:6]))), 10)
	itemCount := int32(binary.LittleEndian.Uint32(packet[6:10]))
	remoteTotal := strconv.FormatInt(int64(int32(binary.LittleEndian.Uint32(packet[10:14]))), 10)
	WStrCopySlice(memmap.PtrT[[16]uint16](0x5D4594, 1320240)[:], playerTotal)
	countText := memmap.PtrT[[16]uint16](0x5D4594, 1320868)
	if itemCount != 0 {
		WStrCopySlice(countText[:], "("+strconv.FormatInt(int64(itemCount), 10)+")")
	} else {
		copyLegacyWide(&countText[0], memmap.PtrUint16(0x5D4594, 1320984))
	}
	return int32(WStrCopySlice(memmap.PtrT[[16]uint16](0x5D4594, 1320100)[:], remoteTotal))
}

func updateTradeOfferAccept(pointer unsafe.Pointer) int32 {
	if tradeActive != 0 && pointer != nil {
		flags := *(*byte)(unsafe.Add(pointer, 2))
		tradeLocalAccepted = uint32(flags & 1)
		tradeRemoteAccepted = uint32((flags >> 1) & 1)
	}
	return int32(tradeActive)
}

func resetTradeOfferSlots() {
	for side := range tradeClientStorage {
		for index := range tradeClientStorage[side] {
			slot := &tradeClientStorage[side][index]
			if slot.drawable != nil {
				GetClient().FreeDrawable_45A4B0(slot.drawable)
			}
			*slot = tradeOfferSlot{}
		}
	}
}

func removeTradeOffer(pointer unsafe.Pointer) int32 {
	if tradeActive == 0 || pointer == nil {
		return 0
	}
	packet := unsafe.Slice((*byte)(pointer), 4)
	id := uint32(binary.LittleEndian.Uint16(packet[2:4]))
	for side := range tradeClientStorage {
		for index := range tradeClientStorage[side] {
			slot := &tradeClientStorage[side][index]
			if !tradeSlotContains(slot, id) {
				continue
			}
			slot.total -= slot.total / slot.count
			removeTradeSlotID(slot, id)
			slot.count--
			if slot.count == 0 {
				GetClient().FreeDrawable_45A4B0(slot.drawable)
				slot.drawable, slot.total = nil, 0
			}
			return int32(slot.count)
		}
	}
	printLocalizedCenterMessage("TradeGUIItemNotFound", tradeStringsFile)
	return 0
}
