package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	playerlib "github.com/opennox/libs/player"
	spelllib "github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/common/memmap"
)

func quickbarBookVisible() bool {
	win := bookWindowStorage.list
	return win != nil && !win.GetFlags().IsHidden()
}

func setQuickbarIcons(win *gui.Window, base, lit string) {
	draw := win.DrawData()
	draw.BgImageHnd = Nox_xxx_gLoadImg(base).C()
	draw.HlImageHnd = Nox_xxx_gLoadImg(lit).C()
}

func setQuickbarTooltip(win *gui.Window, key string) {
	win.DrawData().SetTooltipUTF16(GetClient().Cli().Strings(), quickbarLocalizedText(key))
}

func handleQuickbarBookButton_45F450(event uint32) int32 {
	if event >= 5 {
		if event <= 6 {
			return 1
		}
		if event == 7 {
			Nox_client_toggleSpellbook_45AC70()
			return 1
		}
	}
	return 0
}

func quickbarTargetToggleSelected_45F500(slot int32, data unsafe.Pointer) int32 {
	if w := quickbarNugget(data, slot); w != nil {
		return int32((w.DrawData().StateFlags >> 1) & 1)
	}
	return 0
}

func handleQuickbarTargetToggle_45F520(win *gui.Window, event uint32) int32 {
	if win == nil {
		return 0
	}
	ri, slot := win.UserDataWord()>>16, win.UserDataWord()&0xffff
	if ri >= 5 || slot >= 5 {
		return 0
	}
	data := expandedQuickbarRowData_6D4418(int(ri))
	row := quickbarSelectedRow(data)
	if row == nil {
		return 0
	}
	entry := unsafe.Add(row, uintptr(8*slot))
	spell := *quickbarWordAt(entry, 0)
	if spell == 0 {
		return 0
	}
	if event != 5 {
		if event > 5 && event <= 7 {
			return 1
		}
		return 0
	}
	if quickbarSpellHasFlags(spell, 0x200400) != 0 {
		playQuickbarSound(925, 100)
	} else {
		*quickbarByteAt(entry, 4) ^= 1
		updateQuickbarIcon(int32(slot), data)
		playQuickbarSound(921, 100)
	}
	return 1
}

// drawQuickbarKey_45F5D0 draws the first binding if the event has one.
// GAME.EXE PE32 file offset 0x05F5D0.
func drawQuickbarKey_45F5D0(win *gui.Window, _ *gui.WindowData) int {
	if win == nil {
		return 0
	}
	pos := win.GlobalPos()
	text := GetClient().GetCtrlEvent().BindingTitle_42E8E0(keybind.Event(win.UserDataWord()+28), 1)
	if text != "" {
		render := GetClient().R2()
		render.Data().SetTextColorPacked(clientRenderColors.white)
		render.DrawString(render.GetFonts().AsFont(quickbarControlStorage.font), text, pos)
	}
	return 1
}

type quickbarArrowID uint32

const (
	quickbarPreviousSpellSet quickbarArrowID = iota
	quickbarNextSpellSet
	quickbarToggleSpellSets
	quickbarPreviousTrapSet
	quickbarNextTrapSet
	quickbarSpellSetPanel
)

type quickbarArrowHighlight struct {
	remainingDraws int32 // PE32 +0x00, 006D49F8.
	controlID      int32 // PE32 +0x04, 006D49FC.
}

func quickbarArrowHighlight_6D49F8() *quickbarArrowHighlight {
	return memmap.PtrT[quickbarArrowHighlight](0x5D4594, 0x6D49F8-0x5D4594)
}

func handleQuickbarArrow_45F630(win *gui.Window, event uint32) int32 {
	if win == nil {
		return 0
	}
	control := quickbarArrowID(win.UserDataWord())
	if localQuickbarPlayerHasFlag(2) || inGameOptionsVisible() || gameInputBindingsVisible_4C4280() {
		return 1
	}
	switch input.MouseStateCode(event) {
	case input.NOX_MOUSE_LEFT_DOWN:
		if control <= quickbarToggleSpellSets && quickbarControlStorage.left != nil {
			quickbarControlStorage.left.DrawData().BgImageHnd = nil
		}
		switch control {
		case quickbarPreviousSpellSet:
			stepQuickbarRow(-1)
		case quickbarNextSpellSet:
			stepQuickbarRow(1)
		case quickbarToggleSpellSets:
			Nox_xxx_quickBarToggle_460920()
		case quickbarPreviousTrapSet:
			quickbarTrapPrev()
		case quickbarNextTrapSet:
			quickbarTrapNext()
		}
		highlight := quickbarArrowHighlight_6D49F8()
		highlight.remainingDraws = 2
		highlight.controlID = int32(control)
	case input.NOX_MOUSE_LEFT_DRAG_END, input.NOX_MOUSE_LEFT_UP:
	default:
		return 0
	}
	return 1
}

func drawQuickbarArrow_45F6F0(win *gui.Window, _ *gui.WindowData) int {
	if win == nil {
		return 0
	}
	controlID := int32(win.UserDataWord())
	data := win.DrawData()
	render := GetClient().R2()
	pos := win.GlobalPos().Add(data.ImgPtVal)
	highlight := quickbarArrowHighlight_6D49F8()
	if highlight.remainingDraws <= 0 || highlight.controlID != controlID {
		if data.BgImageHnd != nil {
			render.DrawImageAt(render.GetBag().AsImage(data.BgImageHnd), pos)
		}
	} else {
		if data.HlImageHnd != nil {
			render.DrawImageAt(render.GetBag().AsImage(data.HlImageHnd), pos)
		}
		highlight.remainingDraws--
		if highlight.remainingDraws == 0 && highlight.controlID <= int32(quickbarToggleSpellSets) && quickbarControlStorage.left != nil {
			draw := quickbarControlStorage.left.DrawData()
			draw.BgImageHnd = draw.HlImageHnd
		}
	}
	quickbarIconStyle(quickbarControlStorage.bookButton, int32(bool2int(quickbarBookVisible())))
	return 1
}

func handleQuickbarTrapActivate_45F7A0(win *gui.Window, event, pos uint32) int32 {
	if win == nil {
		return 0
	}
	if event < 5 {
		quickbarIconStyle(quickbarControlStorage.right, 0)
		return 0
	}
	if event <= 6 {
		return 1
	}
	if event != 7 {
		quickbarIconStyle(quickbarControlStorage.right, 0)
		return 0
	}
	if memmap.Uint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) != 0 {
		if !quickbarWindowContains(win, int32(uint16(pos)), int32(pos>>16)) {
			Nox_client_buildTrap_45E040()
		}
		win.Capture(false)
		quickbarControlStorage.draggedSlot = nil
		*memmap.PtrUint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) = 0
		return 1
	}
	quickbarIconStyle(quickbarControlStorage.right, 1)
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return 1
	}
	if player.PlayerClass() == playerlib.Wizard && quickbarTrapNeedsTarget_45F890() {
		win.Capture(true)
		quickbarControlStorage.draggedSlot = win
		*memmap.PtrUint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) = 1
	} else {
		Nox_client_buildTrap_45E040()
	}
	return 1
}

func quickbarTrapNeedsTarget_45F890() bool {
	row := quickbarTrapSelectedRow()
	if row == nil {
		return false
	}
	for _, slot := range row[:quickbarTrapSpellSlots] {
		if slot.actionID != 0 && uint32(GetServer().S().Spells.Flags(spelllib.ID(int32(slot.actionID))))&8 == 8 {
			return true
		}
	}
	return false
}

func handleQuickbarFrameEvent_45F8D0(event int) int32 {
	if event != 8 && event != 12 && event != 16 {
		return 1
	}
	return 0
}

func updateQuickbarDragMode_45F900() {
	data := mainQuickbarData_5A7968()
	if data == nil {
		return
	}
	sequence := uint32(GetClient().GetInputSeq())
	old := memmap.Uint32(0x5D4594, spellTargetInversionTickOffset_6D4928)
	if quickbarControlStorage.expanded != 0 {
		if old == sequence {
			return
		}
		quickbarControlStorage.expanded = 0
	} else {
		if old != sequence {
			return
		}
		quickbarControlStorage.expanded = 1
	}
	row := quickbarSelectedRow(data)
	if row == nil {
		return
	}
	for i := 0; i < 5; i++ {
		spell := *quickbarWordAt(row, uintptr(8*i))
		if spell != 0 && quickbarSpellHasFlags(spell, 0x200400) == 0 {
			*quickbarByteAt(row, uintptr(8*i+4)) ^= 1
			updateQuickbarIcon(int32(i), data)
		}
	}
	updateQuickbarIcons(data)
	playQuickbarSound(921, 100)
}

func handleQuickbarTrapConstruct(win *gui.Window, event uint32) int32 {
	if event >= 5 {
		if event <= 6 {
			return 1
		}
		if event == 7 {
			if win != nil && !win.GetFlags().IsHidden() {
				toggleTrapQuickbar_461060()
			}
			return 1
		}
	}
	return 0
}

func advanceTrapQuickbarSlide_460000(_ *gui.Window, _ *gui.WindowData) int {
	win := quickbarControlStorage.right
	if win == nil {
		return 0
	}
	y := int32(win.Offs().Y)
	delta := y - int32(legacyWords.trapQuickbarTargetY_6D4954)
	if delta >= 0 {
		if delta <= 0 {
			if uint32(legacyWords.trapQuickbarTargetY_6D4954) > uint32(clientDisplayStorageNative.height) {
				showQuickbarTrapControls_460070()
				legacyWords.trapQuickbarTargetY_6D4954 = legacyUint32(clientDisplayStorageNative.height - 74)
			}
		} else {
			win.SetPos(image.Pt(win.Offs().X, int(y-1)))
		}
	} else {
		win.SetPos(image.Pt(win.Offs().X, int(y+1)))
	}
	return 1
}

func quickbarTrapNext() {
	p := memmap.PtrUint8(0x5D4594, trapQuickbarSelectedRowOffset_6D43E0)
	if *p == 2 {
		*p = 0
	} else {
		*p++
	}
	syncTrapQuickbarSelectedRowPointer()
	playQuickbarSound(798, 100)
}

func quickbarTrapPrev() {
	p := memmap.PtrUint8(0x5D4594, trapQuickbarSelectedRowOffset_6D43E0)
	if *p != 0 {
		*p--
	} else {
		*p = 2
	}
	syncTrapQuickbarSelectedRowPointer()
	playQuickbarSound(798, 100)
}

func copyQuickbarBookTooltip_45F3F0() int32 {
	key := "OpenSpellbookTT"
	if quickbarBookVisible() {
		key = "CloseSpellbookTT"
	}
	SetCursorTooltipUTF16_4776B0(quickbarLocalizedText(key))
	return 1
}

func updateQuickbarTargetTooltip_45F480(win *gui.Window) int32 {
	if win == nil {
		return 0
	}
	row, slot := win.UserDataWord()>>16, win.UserDataWord()&0xffff
	if row >= 5 || slot >= 5 {
		return 0
	}
	key := "ToolTipCastAtOther"
	if quickbarTargetToggleSelected_45F500(int32(slot), expandedQuickbarRowData_6D4418(int(row))) != 0 {
		key = "ToolTipCastOnMe"
	}
	SetCursorTooltipUTF16_4776B0(quickbarLocalizedText(key))
	return 1
}

func showQuickbarTrapControls_460070() int32 {
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return 0
	}
	icon := quickbarControlStorage.right
	activate := quickbarControlStorage.trapActivate
	construct := quickbarControlStorage.trapConstruct
	if icon == nil || activate == nil || construct == nil {
		return 1
	}
	var asset, tooltip string
	switch player.PlayerClass() {
	case playerlib.Wizard:
		asset, tooltip = "QuickBarTrap", "ToolTipLayTrap"
	case playerlib.Conjurer:
		asset, tooltip = "QuickBarBomber", "ToolTipSummonBomber"
	default:
		return 1
	}
	setQuickbarIcons(icon, asset, asset+"Hit")
	setQuickbarTooltip(activate, tooltip)
	activate.Flags |= 8
	setQuickbarTooltip(construct, "ToolTipTrapConstruct")
	construct.Flags |= 8
	construct.SetDraw(nil)
	return 1
}

func addQuickbarTrapControls(show int32) unsafe.Pointer {
	if show == 0 {
		showQuickbarTrapControls_460070()
		return nil
	}
	construct := quickbarControlStorage.trapConstruct
	icon := quickbarControlStorage.right
	if construct == nil || icon == nil || construct.Flags&8 != 0 {
		return construct.C()
	}
	legacyWords.trapQuickbarTargetY_6D4954 = legacyUint32(clientDisplayStorageNative.height + 1)
	var particle *ScreenParticle
	for range 50 {
		interval := commonRandomIntMinMax(4, 6)
		radius := commonRandomIntMinMax(3, 6)
		vy := commonRandomIntMinMax(-20, -5)
		vx := commonRandomIntMinMax(-5, 5)
		y := commonRandomIntMinMax(0, 20) + int32(icon.Offs().Y) + 10
		x := commonRandomIntMinMax(0, 20) + int32(icon.Offs().X) + 10
		particle = createScreenParticle_431540(0, x, y, vx, vy, 1, byte(radius), byte(interval), 2, 1)
	}
	return unsafe.Pointer(particle)
}
