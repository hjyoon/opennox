package legacy

import (
	"image"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/common/memmap"
)

func clientJournalColor(kind uint16) noxcolor.RGBA5551 {
	switch kind {
	case 1:
		return noxcolor.RGBA5551(Get_nox_color_white_2523948())
	case 2:
		return noxcolor.RGBA5551(memmap.Uint32(0x85B3FC, 940))
	case 4:
		return noxcolor.RGBA5551(memmap.Uint32(0x85B3FC, 956))
	case 8:
		return noxcolor.RGBA5551(Get_nox_color_yellow_2589772())
	default:
		return noxcolor.RGBA5551(ClientHighlightColor_853BAC())
	}
}

func drawClientJournal(left, top, scroll int32) {
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return
	}
	x, y := int(left), int(top)
	render := GetClient().R2()
	black := noxcolor.RGBA5551(Get_nox_color_black_2650656())
	render.Data().SetColor2(black)
	render.DrawRectFilledOpaque(x, y, clientJournalWidth, clientJournalHeight, black)
	entry := player.Journal
	if entry == nil {
		return
	}
	for entry.Next != nil {
		entry = entry.Next
	}
	sm := GetServer().S().Strings()
	fontHeight := render.FontHeight(nil)
	drawY := y - int(scroll)
	textX := x + clientJournalTextInset
	for ; entry != nil; entry = entry.Prev {
		text := clientJournalText(sm, entry)
		bottom := drawY + render.GetStringSizeWrapped(nil, text, clientJournalTextWidth).Y
		if bottom > y {
			render.Data().SetTextColor(clientJournalColor(entry.EntryType))
			render.DrawStringWrapped(nil, text, image.Rect(textX, drawY, textX+clientJournalTextWidth, drawY))
		}
		drawY = bottom + fontHeight
		if drawY > y+clientJournalHeight {
			break
		}
	}
}
