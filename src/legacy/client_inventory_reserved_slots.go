package legacy

import "github.com/opennox/opennox/v1/common/memmap"

const (
	questGoldChestThingIndexOffset_6D4A10 = 1049724 // GAME.EXE 0x461682 checks this reserved inventory type.
	questGoldPileThingIndexOffset_6D4A14  = 1049728 // GAME.EXE 0x461676 checks this reserved inventory type.
)

func clientInventoryInitializeReservedCells() {
	front := GetClient()
	things := &front.Cli().Things
	for column := range inventoryColumns {
		for row := range inventoryRows {
			*saveInventoryCell(row, column) = inventoryCell{}
		}
	}
	if legacyAddressableWords.inventoryGoldThingIndex_6D7C34 == 0 {
		legacyAddressableWords.inventoryGoldThingIndex_6D7C34 = uint32(things.IndByID("Gold"))
		*memmap.PtrUint32(0x5D4594, questGoldPileThingIndexOffset_6D4A14) = uint32(things.IndByID("QuestGoldPile"))
		*memmap.PtrUint32(0x5D4594, questGoldChestThingIndexOffset_6D4A10) = uint32(things.IndByID("QuestGoldChest"))
	}
	entries := []struct {
		id   *uint32
		name string
	}{
		{&legacyAddressableWords.inventoryGoldThingIndex_6D7C34, "Gold"},
		{&legacyAddressableWords.inventoryIdentifyThingIndex_6D7C38, "Identify"},
		{&legacyAddressableWords.inventoryAutoMapThingIndex_6D7C30, "AutoMap"},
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
