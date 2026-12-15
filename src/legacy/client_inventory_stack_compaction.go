package legacy

import "github.com/opennox/libs/object"

// compactClientInventory_461B50 visits bag cells in row order. GAME.EXE
// 00461B50 (PE32 0x061B50) excludes the reserve row from compaction.
func compactClientInventory_461B50() {
	var ordered [inventoryBagRows * inventoryColumns]*inventoryCell
	for row := range inventoryBagRows {
		for column := range inventoryColumns {
			ordered[row*inventoryColumns+column] = saveInventoryCell(row, column)
		}
	}
	for i := 0; i < len(ordered); {
		target := ordered[i]
		if target.count != 0 {
			i++
			continue
		}
		j := i + 1
		for j < len(ordered) && ordered[j].count == 0 {
			j++
		}
		if j == len(ordered) {
			for _, empty := range ordered[i:] {
				empty.equipped, empty.alternate = 0, 0
			}
			return
		}
		source := ordered[j]
		if source.drawable != nil && !source.drawable.ObjClass.Has(object.ClassNotStackable) && source.count <= inventoryStackMax {
			mergeCompactedInventoryStacks_461C37(source, ordered[:])
			if source.count == 0 {
				GetClient().FreeDrawable_45A4B0(source.drawable)
				source.drawable = nil
				continue
			}
		}
		moveCompactedInventoryCell_461D74(target, source)
		i++
	}
}

// GAME.EXE 00461C37–00461D19 (PE32 0x061C37–0x061D19) fills the first
// eligible destination in each row, taking codes from the end of the source.
func mergeCompactedInventoryStacks_461C37(source *inventoryCell, ordered []*inventoryCell) {
	itemType := source.drawable.TypeIDVal
	for rowStart := 0; rowStart < len(ordered) && source.count != 0; rowStart += inventoryColumns {
		for _, destination := range ordered[rowStart : rowStart+inventoryColumns] {
			if destination == source || destination.count == 0 || destination.count >= inventoryStackMax ||
				destination.drawable == nil || destination.drawable.TypeIDVal != itemType {
				continue
			}
			for source.count != 0 && destination.count < inventoryStackMax {
				source.count--
				destination.codes[destination.count] = source.codes[source.count]
				destination.count++
			}
			break
		}
	}
}

// GAME.EXE 00461D74 (PE32 0x061D74) copies the whole cell, then relocates the
// alternate-cell pointer before clearing the source cell's occupied fields.
func moveCompactedInventoryCell_461D74(target, source *inventoryCell) {
	*target = *source
	if target.alternate != 0 {
		storeAlternateInventoryCell_6D7BE4(target)
	}
	source.count, source.drawable, source.equipped = 0, nil, 0
}

func removeInventoryStackEntry_461E60(cell *inventoryCell, stackIndex uint32) {
	if cell == nil || stackIndex >= uint32(cell.count) || cell.count > inventoryStackMax {
		return
	}
	count := int(cell.count)
	codes := cell.codes[:]
	copy(codes[stackIndex:count-1], codes[stackIndex+1:count])
	cell.count--
	if cell.count == 0 {
		GetClient().FreeDrawable_45A4B0(cell.drawable)
		cell.drawable = nil
	}
	if cell.alternate != 0 {
		setInventoryAlternate(nil)
		cell.alternate = 0
	}
}
