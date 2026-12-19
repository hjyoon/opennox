package legacy

import (
	"image"
	"strconv"

	playerlib "github.com/opennox/libs/player"
	spelllib "github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type bookPageLayout struct {
	x, y, fontHeight int32
	render           Render2
}

func bookLocalizedText(key string) *uint16 { return loadLocalizedString(key, bookStringsFile) }

func (page bookPageLayout) drawTitle(text string, y int32) int32 {
	size := page.render.GetStringSizeWrappedStyle(nil, text, 108)
	x := page.x + 24
	if int32(size.Y) <= page.fontHeight {
		x += (108 - int32(size.X)) / 2
	}
	page.render.DrawStringWrappedStyle(nil, text, image.Rect(int(x), int(y), int(x+128), int(y)))
	return int32(size.Y)
}

func (page bookPageLayout) drawDetail(text string) {
	height := int32(page.render.GetStringSizeWrapped(nil, text, 92).Y)
	y := min(page.y+17+(141-height)/2, page.y+52)
	page.render.DrawStringWrapped(nil, text, image.Rect(int(page.x+153), int(y), int(page.x+245), int(y)))
}

func (page bookPageLayout) drawCenteredLine(text string, y int32) {
	width := int32(page.render.GetStringSizeWrapped(nil, text, 0).X)
	x := page.x + 24 + (108-width)/2
	page.render.DrawStringWrapped(nil, text, image.Rect(int(x), int(y), int(x+128), int(y)))
}

func (page bookPageLayout) drawImage(handle noxrender.ImageHandle, x, y int32) {
	page.render.DrawImageAt(page.render.GetBag().AsImage(handle), image.Pt(int(x), int(y)))
}

func setBookTextColor(render Render2, offset uintptr) {
	render.Data().SetTextColorPacked(memmap.Uint32(0x5D4594, offset))
}

// drawContents follows the two-column list in GAME.EXE at 0045BE05.
func (page bookPageLayout) drawContents() {
	state := clientBookStateStorage
	rows := 141/int32(state.lineHeight) - 1
	if state.listPage == 0 {
		bookDetailStorage.leftArrow.Hide()
	}
	x, y := page.x+78, page.y+19
	for slot := int32(0); slot < 2*rows; slot++ {
		index := slot + 2*rows*int32(state.listPage)
		if index >= memmap.Int32(0x5D4594, 1047508)-int32(state.hiddenEntryCount) {
			break
		}
		if slot == rows {
			x, y = page.x+199, page.y+19
		}
		setBookTextColor(page.render, bookTextColorOffset_6D3EF4)
		class := currentBookPlayer().PlayerClass()
		id := int32(game2BookID(uint32(index)))
		var title func(int) *uint16
		switch {
		case state.pageMode == 1:
			if class == playerlib.Conjurer && !GetServer().S().Spells.DefByInd(spelllib.ID(id+74)).IsEnabled() {
				setBookTextColor(page.render, bookDisabledEntryColorOffset_6D3EF8)
			}
			title = fieldGuideNameWide
		case class != playerlib.Warrior:
			if !GetServer().S().Spells.DefByInd(spelllib.ID(id)).IsEnabled() {
				setBookTextColor(page.render, bookDisabledEntryColorOffset_6D3EF8)
			}
			title = spellTitleWide
		default:
			title = bookAbilityTitleWide
		}
		id = int32(game2BookID(uint32(index)))
		size, _ := measureWrappedTextNative_43F840(page.render, nil, title(int(id)), 128, noxrender.TextPlain)
		// GAME.EXE 0045BF12, 0045BF5E and 0045BFC6 read the entry again after measurement.
		id = int32(game2BookID(uint32(index)))
		drawStringNative_43F6E0(page.render, nil, title(int(id)), image.Pt(int(x-int32(size.X)/2), int(y)), noxrender.TextPlain)
		y += int32(state.lineHeight)
	}
}

func (page bookPageLayout) drawCreature(player *server.Player, id int32) {
	var sizeName string
	width, gap := int32(38), int32(0)
	switch fieldGuideUnitSize(id) {
	case 1:
		sizeName, gap = "Small", 19
	case 2:
		sizeName = "Medium"
	case 4:
		sizeName, width = "Large", 76
	}
	text := alloc.GoString16(bookLocalizedText("Size")) + " "
	if sizeName != "" {
		text += alloc.GoString16(bookLocalizedText(sizeName))
	}
	if player.PlayerClass() == playerlib.Conjurer &&
		(player.SpellLvl[134] != 0 || noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeQuest)) {
		page.drawCenteredLine(text, page.y+51)
	}
	y := page.y + 53 + page.fontHeight
	height := page.drawTitle(alloc.GoString16(fieldGuideNameWide(int(id))), y)
	var icon noxrender.ImageHandle
	if id > 0 && int(id) < len(fieldGuides) {
		icon = noxrender.ImageHandle(fieldGuides[id].bookImage)
	}
	page.drawImage(icon, page.x+24+(108-width)/2, y+gap+height+2)
	if id > 0 && int(id) < len(fieldGuides) && fieldGuides[id].description != nil {
		page.drawDetail(alloc.GoString16(fieldGuides[id].description))
	}
}

func (page bookPageLayout) drawSpell(player *server.Player, id int32) {
	flags := uint32(GetServer().S().Spells.Flags(spelllib.ID(id)))
	y := page.y + 53
	y += page.drawTitle(alloc.GoString16(spellTitleWide(int(id))), y) + 4
	cost := spellManaCost4249A0(id, 1)
	text := alloc.GoString16(bookLocalizedText("ManaCost")) + " "
	switch {
	case cost != 0:
		text += strconv.Itoa(int(cost))
	case flags&0x800000 != 0:
		text += "0"
	default:
		text += "*"
	}
	page.drawCenteredLine(text, y)
	y += page.fontHeight + 2
	for _, row := range [...]struct {
		flag uint32
		key  string
	}{
		{0x100, "SpellInstant"}, {4, "SpellTargeted"}, {8, "SpellAtLocation"}, {0x20, "SpellHostile"},
	} {
		if flags&row.flag != 0 {
			page.drawCenteredLine(alloc.GoString16(bookLocalizedText(row.key)), y)
			y += page.fontHeight
		}
	}
	var wide [256]uint16
	formatBriefingText(&wide[0], bookLocalizedText("PowerLevel"), formatValue{number: int32(player.SpellLvl[id])})
	page.drawCenteredLine(alloc.GoString16S(wide[:]), y+page.fontHeight)
	if desc, ok := Nox_xxx_spellDescription_424A30(int(id)); ok {
		page.drawDetail(desc)
	}
}

func drawBookList_45BD40(win *gui.Window, _ *gui.WindowData) int {
	pos := win.Offs()
	render := GetClient().R2()
	page := bookPageLayout{int32(pos.X), int32(pos.Y), int32(render.FontHeight(nil)), render}
	state, windows, details := clientBookStateStorage, bookWindowStorage, bookDetailStorage
	state.lineHeight = uint32(page.fontHeight + 2)
	setBookTextColor(render, bookTextColorOffset_6D3EF4)
	page.drawImage(windows.background, page.x-24, page.y-76)
	tab := windows.spellTabLit
	if state.guideMode != 0 {
		tab = windows.guideTabLit
	}
	page.drawImage(tab, page.x-24, page.y-76)
	switch state.pageMode {
	case 3:
		GetClient().Nox_video_drawAnimatedImageOrCursorAt(details.backward, image.Pt(int(page.x-24), int(page.y-76)))
	case 2:
		GetClient().Nox_video_drawAnimatedImageOrCursorAt(details.forward, image.Pt(int(page.x-24), int(page.y-76)))
	default:
		if state.showDetailPage != 0 {
			page.drawContents()
		} else {
			player := currentBookPlayer()
			id := int32(game2BookID(state.entryIndex))
			switch {
			case state.pageMode == 1:
				page.drawCreature(player, id)
			case player.PlayerClass() == playerlib.Warrior:
				AbilityFlags_425450(int(id))
				page.drawTitle(AbilityDisplayName_425260(int(id)), page.y+53)
				page.drawDetail(AbilityDescription_4252F0(int(id)))
			default:
				page.drawSpell(player, id)
			}
		}
	}
	if state.showDetailPage == 0 && int32(state.entryIndex) >= memmap.Int32(0x5D4594, 1047508)-int32(state.hiddenEntryCount)-1 {
		details.rightArrow.Hide()
	}
	return 1
}
