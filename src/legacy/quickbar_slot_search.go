package legacy

import "unsafe"

func quickbarSpellRows() (*[5][5]quickbarSpellSlot, int) {
	data := g2qMain()
	if data == nil {
		return nil, 0
	}
	start := int(*(*uint8)(unsafe.Add(data, 200)))
	if start >= 5 {
		return nil, 0
	}
	return (*[5][5]quickbarSpellSlot)(data), start
}

func findFirstQuickbarSlot() int32 {
	rows, start := quickbarSpellRows()
	if rows == nil {
		return -1
	}
	for i := range rows {
		row := (start + i) % len(rows)
		for slot, spell := range rows[row] {
			if spell.id == 0 {
				setQuickbarRow(int32(row))
				return int32(slot)
			}
		}
	}
	return -1
}

func findEmptyCurrentQuickbarSlot() int32 {
	rows, start := quickbarSpellRows()
	if rows == nil {
		return -1
	}
	for slot, spell := range rows[start] {
		if spell.id == 0 {
			return int32(slot)
		}
	}
	return -1
}

func quickbarHasSpell(id int32) int32 {
	rows, start := quickbarSpellRows()
	if rows == nil {
		return 0
	}
	for i := range rows {
		for _, spell := range rows[(start+i)%len(rows)] {
			if spell.id == uint32(id) {
				return 1
			}
		}
	}
	return 0
}

func writeQuickbarButtonPosition(slot int32, dst *[2]uint32) {
	if dst == nil {
		return
	}
	if win := quickbarButton(g2qMain(), slot); win != nil {
		pos := win.GlobalPos()
		dst[0], dst[1] = uint32(pos.X), uint32(pos.Y)
	}
}

func removeQuickbarSpell(id int32) int32 {
	rows, start := quickbarSpellRows()
	if rows == nil {
		return 0
	}
	for i := range rows {
		row := &rows[(start+i)%len(rows)]
		for slot := range row {
			if row[slot].id == uint32(id) {
				row[slot].id = 0
			}
		}
	}
	return int32(40*((start+4)%5) + 32)
}
