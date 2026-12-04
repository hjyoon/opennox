package legacy

import "github.com/opennox/opennox/v1/common/memmap"

func clientInventoryInitializeReservedCells() {
	front := GetClient()
	things := &front.Cli().Things
	for column := range inventoryColumns {
		for row := range inventoryRows {
			*saveInventoryCell(row, column) = inventoryCell{}
		}
	}
	if legacyAddressableWords.dword_5d4594_1062560 == 0 {
		legacyAddressableWords.dword_5d4594_1062560 = uint32(things.IndByID("Gold"))
		*memmap.PtrUint32(0x5D4594, 1049728) = uint32(things.IndByID("QuestGoldPile"))
		*memmap.PtrUint32(0x5D4594, 1049724) = uint32(things.IndByID("QuestGoldChest"))
	}
	entries := []struct {
		id   *uint32
		name string
	}{
		{&legacyAddressableWords.dword_5d4594_1062560, "Gold"},
		{&legacyAddressableWords.dword_5d4594_1062564, "Identify"},
		{&legacyAddressableWords.dword_5d4594_1062556, "AutoMap"},
	}
	for column, entry := range entries {
		if *entry.id == 0 && column != 0 {
			*entry.id = uint32(things.IndByID(entry.name))
		}
		cell := saveInventoryCell(inventoryRows-1, column)
		cell.drawable = front.NewDrawableForThing_45A240(int(int32(*entry.id)))
		if cell.drawable != nil {
			cell.count = 1
		}
	}
}
