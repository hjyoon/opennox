package legacy

import "github.com/opennox/opennox/v1/common/memmap"

func clientJournalTextColor_469E10(kind uint16) uint32 {
	switch kind {
	case 1:
		return Get_nox_color_white_2523948()
	case 2:
		return memmap.Uint32(0x85B3FC, DefaultRedColorOffset_85B7A8)
	case 4:
		return memmap.Uint32(0x85B3FC, DefaultGrayColorOffset_85B7B8)
	case 8:
		return Get_nox_color_yellow_2589772()
	default:
		return ClientHighlightColor_853BAC()
	}
}

func drawClientJournal_469D40(left, top, scroll int32) {
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return
	}
	render := GetClient().R2()
	black := Get_nox_color_black_2650656()
	render.Data().SetColor2Packed(black)
	render.DrawRectFilledOpaquePacked(int(left), int(top), clientJournalWidth, clientJournalHeight, black)
	entry := player.Journal
	if entry == nil {
		return
	}
	for entry.Next != nil {
		entry = entry.Next
	}
	fontHeight := int32(render.FontHeight(nil))
	drawY := top - scroll
	textX := left + clientJournalTextInset
	for ; entry != nil; entry = entry.Prev {
		key := journalEntryKey_469BFC(entry)
		kind := entry.EntryType
		// GAME.EXE reads the entry color before loading and measuring its text.
		color := clientJournalTextColor_469E10(kind)
		text := journalEntryText_469C44(key, kind)
		bottom := drawY + int32(render.GetStringSizeWrapped(nil, text, clientJournalTextWidth).Y)
		if bottom > top {
			render.Data().SetTextColorPacked(color)
			render.DrawStringWrapped(nil, text, wrappedTextRect(textX, drawY, clientJournalTextWidth, 0))
		}
		drawY = bottom + fontHeight
		if drawY > top+clientJournalHeight {
			break
		}
	}
}
