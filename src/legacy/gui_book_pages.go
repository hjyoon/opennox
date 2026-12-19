package legacy

import (
	"image"
	"strconv"

	playerlib "github.com/opennox/libs/player"
	spelllib "github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type bookPageLayout struct {
	x, y, fontHeight int32
	render           Render2
}

func bookLocalizedText(key string) *uint16 { return loadLocalizedString(key, bookStringsFile) }

func bookSelectedEntryID() int32 { return int32(game2BookID(clientBookStateStorage.entryIndex)) }

func bookCaptionPrefix(buf []uint16, key string) []uint16 {
	buf = append(buf, alloc.String16Units(bookLocalizedText(key))...)
	return append(buf, ' ')
}

func (page bookPageLayout) drawTitle(name func(int) *uint16, y int32) int32 {
	size, _ := measureWrappedTextNative_43F840(page.render, nil, name(int(bookSelectedEntryID())), 108, noxrender.TextBold)
	x := page.x + 24
	if int32(size.Y) <= page.fontHeight {
		x += (108 - int32(size.X)) / 2
	}
	// Each original detail page reads the selected title again after measuring.
	drawWrappedTextNative_43FAF0(page.render, nil, name(int(bookSelectedEntryID())), wrappedTextRect(x, y, 128, 0), noxrender.TextBold)
	return int32(size.Y)
}

func (page bookPageLayout) drawDetail(text *uint16) {
	if text == nil {
		return
	}
	size, _ := measureWrappedTextNative_43F840(page.render, nil, text, 92, noxrender.TextPlain)
	y := min(page.y+17+(141-int32(size.Y))/2, page.y+52)
	drawWrappedTextNative_43FAF0(page.render, nil, text, wrappedTextRect(page.x+153, y, 92, 0), noxrender.TextPlain)
}

func (page bookPageLayout) drawCenteredLine(text *uint16, y int32) {
	size, _ := measureWrappedTextNative_43F840(page.render, nil, text, 0, noxrender.TextPlain)
	x := page.x + 24 + (108-int32(size.X))/2
	drawWrappedTextNative_43FAF0(page.render, nil, text, wrappedTextRect(x, y, 128, 0), noxrender.TextPlain)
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

func (page bookPageLayout) drawCreature_45C00E() {
	var buf [256]uint16
	text := bookCaptionPrefix(buf[:0], "Size")
	var sizeName string
	width, gap := int32(38), int32(0)
	switch fieldGuideUnitSize(bookSelectedEntryID()) {
	case 1:
		sizeName, gap = "Small", 19
	case 2:
		sizeName = "Medium"
	case 4:
		sizeName, width = "Large", 76
	}
	if sizeName != "" {
		text = append(text, alloc.String16Units(bookLocalizedText(sizeName))...)
	}
	player := currentBookPlayer()
	if player.PlayerClass() == playerlib.Conjurer &&
		(player.SpellLvl[134] != 0 || noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeQuest)) {
		text = append(text, 0)
		page.drawCenteredLine(&text[0], page.y+51)
	}
	y := page.y + 53 + page.fontHeight
	height := page.drawTitle(fieldGuideNameWide, y)
	var icon noxrender.ImageHandle
	if id := bookSelectedEntryID(); id > 0 && int(id) < len(fieldGuides) {
		icon = noxrender.ImageHandle(fieldGuides[id].bookImage)
	}
	page.drawImage(icon, page.x+24+(108-width)/2, y+gap+height+2)
	if id := bookSelectedEntryID(); id > 0 && int(id) < len(fieldGuides) {
		page.drawDetail(fieldGuides[id].description)
	}
}

func (page bookPageLayout) drawAbility_45C29A() {
	AbilityFlags_425450(int(bookSelectedEntryID()))
	page.drawTitle(bookAbilityTitleWide, page.y+53)
	if desc, ok := AbilityDescription_4252F0(int(bookSelectedEntryID())); ok {
		page.drawDetail(alloc.InternCString16(desc))
	}
}

func (page bookPageLayout) drawSpell_45C39D() {
	flags := GetServer().S().Spells.Flags(spelllib.ID(bookSelectedEntryID()))
	y := page.y + 53
	y += page.drawTitle(spellTitleWide, y) + 4
	cost := spellManaCost4249A0(bookSelectedEntryID(), 1)
	var mana [256]uint16
	text := bookCaptionPrefix(mana[:0], "ManaCost")
	value := "*"
	switch {
	case cost != 0:
		value = strconv.Itoa(int(cost))
	case bookSpellHasFlags(bookSelectedEntryID(), int32(things.SpellNoMana)):
		value = "0"
	}
	for _, digit := range value {
		text = append(text, uint16(digit))
	}
	text = append(text, 0)
	page.drawCenteredLine(&text[0], y)
	y += page.fontHeight + 2
	for _, row := range [...]struct {
		flag things.SpellFlags
		key  string
	}{
		{things.SpellInstant, "SpellInstant"}, {things.SpellTargeted, "SpellTargeted"},
		{things.SpellAtLocation, "SpellAtLocation"}, {things.SpellOffensive, "SpellHostile"},
	} {
		if flags.Has(row.flag) {
			page.drawCenteredLine(bookLocalizedText(row.key), y)
			y += page.fontHeight
		}
	}
	// The spell power is read before the localization lookup at 0045C6C6.
	power := int32(currentBookPlayer().SpellLvl[bookSelectedEntryID()])
	var level [256]uint16
	values := [...]formatValue{{number: power}}
	formatWithArgs(&level[0], uintptr(len(level)-1), bookLocalizedText("PowerLevel"), formatArguments{values: values[:]})
	page.drawCenteredLine(&level[0], y+page.fontHeight)
	if desc, ok := Nox_xxx_spellDescription_424A30(int(bookSelectedEntryID())); ok {
		page.drawDetail(alloc.InternCString16(desc))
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
			switch {
			case state.pageMode == 1:
				page.drawCreature_45C00E()
			case currentBookPlayer().PlayerClass() == playerlib.Warrior:
				page.drawAbility_45C29A()
			default:
				page.drawSpell_45C39D()
			}
		}
	}
	if state.showDetailPage == 0 && int32(state.entryIndex) >= memmap.Int32(0x5D4594, 1047508)-int32(state.hiddenEntryCount)-1 {
		details.rightArrow.Hide()
	}
	return 1
}
