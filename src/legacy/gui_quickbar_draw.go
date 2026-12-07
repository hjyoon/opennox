package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	spelllib "github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const quickbarEmptySpellTooltipOffset_6D4A08 = 0x6D4A08 - 0x5D4594

func quickbarDataForWindow(win *gui.Window) unsafe.Pointer {
	for i := range quickbarWindowStorage {
		p := &quickbarWindowStorage[i]
		if p.root == win {
			return p.data
		}
		for j := range p.buttons {
			if p.buttons[j] == win || p.nuggets[j] == win || p.nuggetChildren[j] == win {
				return p.data
			}
		}
	}
	return nil
}

func quickbarLocalizedText(key string) *uint16 {
	return loadLocalizedString(key, quickbarStringsFile)
}

// Both set labels use a 32-WCHAR buffer and the highlighted draw path.
// GAME.EXE PE32 file offsets 0x05FA17 and 0x05FB18.
func drawQuickbarSetName(win *gui.Window, key string, setNumber int32, yOffset int) {
	position := win.GlobalPos()
	var caption [32]uint16
	values := [...]formatValue{{number: setNumber}}
	formatWithArgs(&caption[0], uintptr(len(caption)-1), quickbarLocalizedText(key), formatArguments{values: values[:]})
	render := GetClient().R2()
	textSize, _ := measureWrappedTextNative_43F840(render, nil, &caption[0], 0, noxrender.TextPlain)
	render.Data().SetTextColor(noxcolor.RGBA5551(Get_nox_color_white_2523948()))
	render.Data().SetColor(noxcolor.RGBA5551(memmap.Int32(0x852978, 4)))
	textPosition := position.Add(image.Pt((win.Size().X-textSize.X)/2, yOffset))
	drawStringNative_43F6E0(render, nil, &caption[0], textPosition, noxrender.TextHighlight)
}

// drawQuickbarSpellSet_45F9B0 draws the current spell bank while collapsed.
// GAME.EXE PE32 file offset 0x05F9B0.
func drawQuickbarSpellSet_45F9B0(win *gui.Window, _ *gui.WindowData) int {
	bar := mainQuickbarData_5A7968()
	if win == nil || bar == nil {
		return 0
	}
	if memmap.Uint32(0x5D4594, QuickbarExpandedOffset_6D4918) == 0 {
		setNumber := int32(*quickbarByteAt(bar, quickbarSelectedRowFieldOffset)) + 1
		y := GetClient().R2().FontHeight(GetClient().R2().GetFonts().AsFont(quickbarControlStorage.font)) - GetClient().R2().FontHeight(nil) + 1
		drawQuickbarSetName(win, "SpellSet", setNumber, y)
	}
	return 1
}

// drawQuickbarTrapSet_45FAC0 draws the current trap bank.
// GAME.EXE PE32 file offset 0x05FAC0.
func drawQuickbarTrapSet_45FAC0(win *gui.Window, _ *gui.WindowData) int {
	if win == nil {
		return 0
	}
	setNumber := int32(memmap.Uint8(0x5D4594, trapQuickbarSelectedRowOffset_6D43E0)) + 1
	drawQuickbarSetName(win, "TrapSet", setNumber, 0)
	return 1
}

func quickbarButtonIndex(bar unsafe.Pointer, win *gui.Window) int {
	for i := range 5 {
		if quickbarButton(bar, int32(i)) == win {
			return i
		}
	}
	return -1
}

func quickbarHighlighted(slot int) bool {
	return gameFrame() > 10 && uint32(slot) == memmap.Uint32(0x587000, 133484) &&
		gameFrame()-memmap.Uint32(0x5D4594, 1049540) < 10
}

// drawQuickbarButtonIcon follows the localized missing-image branches at
// GAME.EXE PE32 file offsets 0x05FCC1, 0x05FD0A, and 0x05FEB0.
func drawQuickbarButtonIcon(icon noxrender.ImageHandle, x, y int32) {
	render := GetClient().R2()
	if icon != nil {
		render.DrawImageAt(render.GetBag().AsImage(icon), image.Pt(int(x), int(y)))
		return
	}
	render.Data().SetTextColor(noxcolor.RGBA5551(Get_nox_color_white_2523948()))
	text := quickbarLocalizedText("NoIcon")
	drawStringNative_43F6E0(render, nil, text, image.Pt(int(x+6), int(y)+render.FontHeight(nil)+2), noxrender.TextPlain)
}

func drawQuickbarAbility(win *gui.Window, draw *gui.WindowData) int {
	if win == nil {
		return 0
	}
	bar := quickbarDataForWindow(win)
	if bar == nil {
		return 0
	}
	slot := quickbarButtonIndex(bar, win)
	row := quickbarSelectedRow(bar)
	if slot < 0 || row == nil {
		return 0
	}
	ability := *quickbarWordAt(row, 8*uintptr(slot))
	if ability == 0 {
		return 1
	}
	position := win.GlobalPos()
	x, y := int32(position.X), int32(position.Y)
	highlight := quickbarHighlighted(slot)
	icon := AbilityIcon_425310(int(int32(ability)), bool2int(highlight))
	title := AbilityDisplayName_425260(int(int32(ability)))
	if draw == nil {
		draw = win.DrawData()
	}
	draw.SetTooltip(GetClient().Cli().Strings(), title)
	drawQuickbarButtonIcon(icon, x, y)

	abilityOffset := uintptr(clientAbilityTableOffset_6D4268 + clientAbilityRecordSize*ability)
	if memmap.Uint32(0x5D4594, abilityOffset+clientAbilityActiveMaskFieldOffset) != 0 ||
		memmap.Uint32(0x5D4594, abilityOffset+clientAbilityAvailableFieldOffset) == 0 ||
		Nox_xxx_playerAnimCheck_4372B0() != 0 {
		cooldown := uint32(AbilityCooldownFrames_4252D0(int(int32(ability))))
		step := cooldown / gameFPS()
		if step != 0 && !highlight {
			passed := (gameFrame() - memmap.Uint32(0x5D4594, abilityOffset+clientAbilityCooldownStartFieldOffset)) / step
			GetClient().R2().DrawRectFilledAlpha(int(x), int(y), 34, int(int32(34-passed)))
		}
	}
	return 1
}

func drawQuickbarSpell(win *gui.Window, draw *gui.WindowData) int {
	if win == nil {
		return 0
	}
	bar := quickbarDataForWindow(win)
	row := quickbarSelectedRow(bar)
	if row == nil {
		return 0
	}
	slot := quickbarButtonIndex(bar, win)
	if slot < 0 {
		return 0
	}
	spell := int32(*quickbarWordAt(row, 8*uintptr(slot)))
	if draw == nil {
		draw = win.DrawData()
	}
	if spell == 0 {
		empty := memmap.PtrUint16(0x5D4594, quickbarEmptySpellTooltipOffset_6D4A08)
		draw.SetTooltipUTF16(GetClient().Cli().Strings(), empty)
		return 1
	}
	position := win.GlobalPos()
	x, y := int32(position.X), int32(position.Y)
	var icon noxrender.ImageHandle
	if quickbarHighlighted(slot) {
		icon = noxrender.ImageHandle(Nox_xxx_spellIconHighlight_424AB0(int(spell)))
	} else {
		icon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(int(spell)))
	}
	flash := memmap.PtrUint8(0x5D4594, uintptr(spellFlashCounterOffset_6D495C+spell))
	if int8(*flash) > 0 {
		*flash--
	}
	draw.SetTooltipUTF16(GetClient().Cli().Strings(), spellTitleWide(int(spell)))
	drawQuickbarButtonIcon(icon, x, y)

	mana := guiBarStateNative(5, 0, 0)
	cost := spellManaCost4249A0(spell, 1)
	if bar == trapQuickbarData_6D4318() {
		for i := range slot {
			if prior := int32(*quickbarWordAt(row, 8*uintptr(i))); prior != 0 {
				mana -= spellManaCost4249A0(prior, 2)
			}
		}
	}
	if !GetServer().S().Spells.DefByInd(spelllib.ID(spell)).IsEnabled() || Nox_xxx_playerAnimCheck_4372B0() != 0 ||
		AsDrawableP(*memmap.PtrPtr(0x852978, 8)).HasEnchant(29) {
		GetClient().R2().DrawRectFilledAlpha(int(x), int(y), 30, 30)
	} else if cost != 0 && mana < cost {
		GetClient().R2().DrawRectFilledAlpha(int(x), int(y), 30, int(30*(cost-mana)/cost))
	}
	return 1
}
