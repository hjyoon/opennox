package legacy

import "unsafe"

func compactClientInventory() {
	var ordered [(inventoryRows - 1) * inventoryColumns]*inventoryCell
	for row := range inventoryRows - 1 {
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
				empty.field132, empty.alternate = 0, 0
			}
			return
		}
		source := ordered[j]
		appearance := source.drawable
		if appearance != nil && uint32(appearance.ObjClass)&0x4000000 == 0 && source.count <= inventoryStackMax {
			codes := source.codes[:]
			for _, dest := range ordered {
				if source.count == 0 {
					break
				}
				if dest == source || dest.count == 0 || dest.count >= inventoryStackMax ||
					dest.drawable == nil || dest.drawable.TypeIDVal != appearance.TypeIDVal {
					continue
				}
				destCodes := dest.codes[:]
				for source.count > 0 && dest.count < inventoryStackMax {
					source.count--
					destCodes[dest.count] = codes[source.count]
					dest.count++
				}
			}
			if source.count == 0 {
				GetClient().Nox_xxx_spriteDelete_45A4B0(source.drawable)
				source.drawable = nil
				continue
			}
		}
		*target = *source
		if target.alternate != 0 {
			storeForeignPointer(unsafe.Pointer(&clientItemStorageNative.secondarySelected), unsafe.Pointer(target))
		}
		source.count, source.drawable, source.field132 = 0, nil, 0
		i++
	}
}

func removeInventoryStackEntry(cell *inventoryCell, stackIndex uint32) {
	if cell == nil || stackIndex >= uint32(cell.count) || cell.count > inventoryStackMax {
		return
	}
	count := int(cell.count)
	codes := cell.codes[:]
	copy(codes[stackIndex:count-1], codes[stackIndex+1:count])
	cell.count--
	if cell.count == 0 {
		GetClient().Nox_xxx_spriteDelete_45A4B0(cell.drawable)
		cell.drawable = nil
	}
	if cell.alternate != 0 {
		setInventoryAlternate(nil)
		cell.alternate = 0
	}
}
