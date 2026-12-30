package legacy

import "unsafe"

func quickbarSpellRows() (*[5][5]quickbarSpellSlot, int) {
	data := mainQuickbarData_5A7968()
	if data == nil {
		return nil, 0
	}
	start := int(*(*uint8)(unsafe.Add(data, quickbarSelectedRowFieldOffset)))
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
			if spell.actionID == 0 {
				setQuickbarRow(int32(row))
				return int32(slot)
			}
		}
	}
	return -1
}

func findEmptyCurrentQuickbarSlot_4612A0() int32 {
	rows, start := quickbarSpellRows()
	if rows == nil {
		return -1
	}
	for slot, spell := range rows[start] {
		if spell.actionID == 0 {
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
			if spell.actionID == uint32(id) {
				return 1
			}
		}
	}
	return 0
}

func writeQuickbarButtonPosition(slot int32, dst *rayPoint) {
	if dst == nil {
		return
	}
	if win := quickbarButton(mainQuickbarData_5A7968(), slot); win != nil {
		pos := win.GlobalPos()
		dst.x, dst.y = int32(pos.X), int32(pos.Y)
	}
}

func removeQuickbarSpell_461360(id int32) int32 {
	rows, start := quickbarSpellRows()
	if rows == nil {
		return 0
	}
	for i := range rows {
		row := &rows[(start+i)%len(rows)]
		for slot := range row {
			if row[slot].actionID == uint32(id) {
				row[slot].actionID = 0
			}
		}
	}
	return int32(40*((start+4)%5) + 32)
}
