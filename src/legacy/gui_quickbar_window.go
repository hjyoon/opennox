package legacy

import (
	"fmt"
	"image"
	"unsafe"

	playerlib "github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type quickbarWindowCallbacks struct {
	event, draw, tooltip unsafe.Pointer
}

var quickbarWindowABI struct {
	blankDraw, frame, slot, spell, ability, construct, trapLabel, spellLabel, key unsafe.Pointer
	arrow, activate, book, drag, nugget                                           quickbarWindowCallbacks
}

func newQuickbarWindow(parent *gui.Window, flags gui.StatusFlags, x, y, w, h int32) *gui.Window {
	return GetClient().Cli().GUI.NewWindowRaw(parent, flags, int(x), int(y), int(w), int(h), nil)
}

func newQuickbarRoot(flags gui.StatusFlags, x, y, w, h int32) *gui.Window {
	win := newQuickbarWindow(nil, flags, x, y, w, h)
	win.AnchorToCanvas(gui.CanvasCenter, gui.CanvasEnd)
	return win
}

func setQuickbarWindowCallbacks(win *gui.Window, abi quickbarWindowCallbacks, event gui.WindowFunc, draw gui.WindowDrawFunc, tooltip gui.WindowTooltipFunc) {
	if win == nil {
		return
	}
	if abi.event != nil || abi.draw != nil || abi.tooltip != nil {
		win.SetInputProcC(abi.event)
		win.SetDrawC(abi.draw)
		win.SetTooltipFunc(abi.tooltip)
		return
	}
	win.SetAllFuncs(event, draw, nil)
	win.SetTooltip(tooltip)
}

func setQuickbarDraw(win *gui.Window, abi unsafe.Pointer, draw gui.WindowDrawFunc) {
	if abi != nil {
		win.SetDrawC(abi)
	} else {
		win.SetDraw(draw)
	}
}

func quickbarFrameEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleQuickbarFrame(event.EventCode()))
}

func quickbarSlotEvent(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	pos, _ := event.EventArgsC()
	return gui.RawEventResp(handleQuickbarSlot(win, event.EventCode(), uint32(pos), LocalClientPlayer_853BB0()))
}

func quickbarArrowEvent(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleQuickbarArrow_45F630(win, uint32(event.EventCode())))
}

func quickbarActivateEvent(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	pos, _ := event.EventArgsC()
	return gui.RawEventResp(handleQuickbarTrapActivate(win, uint32(event.EventCode()), uint32(pos)))
}

func quickbarConstructEvent(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleQuickbarTrapConstruct(win, uint32(event.EventCode())))
}

func quickbarBookEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleQuickbarBookButton(uint32(event.EventCode())))
}

func quickbarNuggetEvent(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleQuickbarNugget(win, uint32(event.EventCode())))
}

func quickbarDragEvent(*gui.Window, gui.WindowEvent) gui.WindowEventResp { return gui.RawEventResp(0) }
func drawBlankQuickbarWindow(*gui.Window, *gui.WindowData) int           { return 1 }
func drawQuickbarDrag(*gui.Window, *gui.WindowData) int {
	quickbarDragModeTick()
	return 1
}

func quickbarBookHover(*gui.Window, *gui.WindowData, uintptr)           { quickbarBookTooltip() }
func quickbarNuggetHover(win *gui.Window, _ *gui.WindowData, _ uintptr) { quickbarNuggetTooltip(win) }

func registerQuickbarDragCleanup(win *gui.Window) {
	win.AddCleanup(func() {
		if quickbarControlStorage.draggedSlot == win {
			clearQuickbarDragState()
		}
	})
}

// newQuickbarRowWindow_4601F0 initializes the row at PE32 file offset 0x0601F0.
func newQuickbarRowWindow_4601F0(data unsafe.Pointer, x, y, count, spacing int32, abi quickbarWindowCallbacks, event gui.WindowFunc, draw gui.WindowDrawFunc) int32 {
	set := quickbarWindowsFor(data, true)
	if data == nil || set == nil || count < 0 || count > 5 {
		return 0
	}
	root := newQuickbarRoot(1224, x-10, y-15, 199, 59)
	set.root = root
	if root == nil {
		*set = quickbarWindowSet{}
		return 0
	}
	root.DrawData().BgImageHnd = Nox_xxx_gLoadImg("QuickBarBase").C()
	windowFieldOffset46AE40(root, -61, -18)
	setQuickbarWindowCallbacks(root, quickbarWindowCallbacks{event: quickbarWindowABI.frame}, quickbarFrameEvent, nil, nil)
	slotX := spacing + 10
	for slot := range count {
		win := newQuickbarWindow(root, 1032, slotX, 15, 34, 34)
		set.buttons[slot] = win
		if win == nil {
			return 0
		}
		registerQuickbarDragCleanup(win)
		setQuickbarWindowCallbacks(win, abi, event, draw, nil)
		if unsafe.Sizeof(uintptr(0)) == 4 {
			*(*unsafe.Pointer)(unsafe.Add(data, quickbarSlotWindowsFieldOffset+4*uintptr(slot))) = win.C()
			win.SetUserDataWord(uint32(uintptr(data)))
		}
		slotX += memmap.Int32(0x587000, quickbarSlotWidthsOffset_5A7970+4*uintptr(slot))
	}
	if unsafe.Sizeof(uintptr(0)) == 4 {
		*(*unsafe.Pointer)(unsafe.Add(data, quickbarRootWindowFieldOffset)) = root.C()
		syncQuickbarSelectedRowPointer(data)
	}
	return int32(*quickbarByteAt(data, quickbarSelectedRowFieldOffset))
}

func Nox_xxx_cliPrepareGameplay1_460E60() int {
	if quickbarControlStorage.left != nil {
		DestroyGameplayQuickbar_460D50()
	}
	if !createQuickbarWindows_45E190() {
		return 0
	}
	SetQuickbarVisible_460EA0(Nox_client_getRenderGUI())
	return 1
}

type quickbarArrowSpec struct {
	x, y, width, height int32
	iconX, iconY        int32
	image, tooltip      string
	id                  quickbarArrowID
}

func newQuickbarArrow(parent *gui.Window, spec quickbarArrowSpec) {
	win := newQuickbarWindow(parent, 1032, spec.x, spec.y, spec.width, spec.height)
	windowFieldOffset46AE40(win, spec.iconX, spec.iconY)
	win.DrawData().BgImageHnd = nil
	win.DrawData().HlImageHnd = Nox_xxx_gLoadImg(spec.image).C()
	setQuickbarWindowCallbacks(win, quickbarWindowABI.arrow, quickbarArrowEvent, drawQuickbarArrow_45F6F0, nil)
	win.SetUserDataWord(uint32(spec.id))
	setQuickbarTooltip(win, spec.tooltip)
}

func createQuickbarRight(x, y int32, player *server.Player, class playerlib.Class) {
	warrior := class == playerlib.Warrior
	style := gui.StatusFlags(1160)
	if warrior {
		style = 1672
	}
	root := newQuickbarRoot(style, x+260, y, 45, 66)
	storeGUIWindowReference(&quickbarControlStorage.right, root)
	windowFieldOffset46AE40(root, -263, 0)
	legacyWords.trapQuickbarTargetY_6D4954 = legacyUint32(y)
	setQuickbarWindowCallbacks(root, quickbarWindowCallbacks{event: quickbarWindowABI.frame}, quickbarFrameEvent, nil, nil)
	if warrior {
		setQuickbarIcons(root, "QuickBarWarriorRight", "QuickBarWarriorRight")
		return
	}

	activate := newQuickbarWindow(root, 1032, 9, 33, 32, 32)
	storeGUIWindowReference(&quickbarControlStorage.trapActivate, activate)
	registerQuickbarDragCleanup(activate)
	setQuickbarWindowCallbacks(activate, quickbarWindowABI.activate, quickbarActivateEvent, drawQuickbarTrapActivate, nil)
	construct := newQuickbarWindow(root, 1160, 0, 19, 12, 12)
	storeGUIWindowReference(&quickbarControlStorage.trapConstruct, construct)
	setQuickbarWindowCallbacks(construct, quickbarWindowCallbacks{event: quickbarWindowABI.construct}, quickbarConstructEvent, nil, nil)
	windowFieldOffset46AE40(construct, -265, -23)
	setQuickbarIcons(construct, "QuickBarTrapButton", "QuickBarTrapButtonLit")

	var icon, tooltip string
	switch class {
	case playerlib.Wizard:
		icon, tooltip = "QuickBarTrap", "ToolTipLayTrap"
	case playerlib.Conjurer:
		icon, tooltip = "QuickBarBomber", "ToolTipSummonBomber"
	default:
		return
	}
	if player.SpellLvl[34] == 0 && (!noxflags.HasGame(noxflags.GameOnline) ||
		noxflags.HasGame(noxflags.GameModeQuest) || *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 || *legacyQuestStateWord(QuestJoinSelectionOffset_750458) != 0) {
		setQuickbarIcons(root, "QuickBarWarriorRight", "QuickBarWarriorRight")
		activate.Flags &^= 8
		construct.Flags &^= 8
		setQuickbarDraw(construct, quickbarWindowABI.blankDraw, drawBlankQuickbarWindow)
		return
	}
	setQuickbarIcons(root, icon, icon+"Hit")
	setQuickbarTooltip(activate, tooltip)
	activate.Flags |= 8
	setQuickbarTooltip(construct, "ToolTipTrapConstruct")
	construct.Flags |= 8
}

func createQuickbarTrapTray(x, y, fontHeight int32) {
	bar := trapQuickbarData_6D4318()
	newQuickbarRowWindow_4601F0(bar, x+122, y-17, 3, 21, quickbarWindowCallbacks{event: quickbarWindowABI.slot, draw: quickbarWindowABI.spell}, quickbarSlotEvent, drawQuickbarSpell)
	root := quickbarRoot(bar)
	root.DrawData().BgImageHnd = Nox_xxx_gLoadImg("QuickBarTrapTray").C()
	windowFieldOffset46AE40(root, -40, -20)
	*memmap.PtrUint8(0x5D4594, 1048192) |= 1
	root.Hide()
	quickbarControlStorage.trapVisible = 0

	label := newQuickbarWindow(root, 1032, 20, -7, 110, fontHeight)
	setQuickbarDraw(label, quickbarWindowABI.trapLabel, drawQuickbarTrapSet_45FAC0)
	newQuickbarArrow(root, quickbarArrowSpec{
		x: 15, y: 12, width: 10, height: 14, iconX: -55, iconY: -32,
		image: "QuickBarTrapTrayUpLit", tooltip: "ToolTipPrevTrap", id: quickbarPreviousTrapSet,
	})
	newQuickbarArrow(root, quickbarArrowSpec{
		x: 15, y: 32, width: 10, height: 14, iconX: -55, iconY: -52,
		image: "QuickBarTrapTrayDownLit", tooltip: "ToolTipNextTrap", id: quickbarNextTrapSet,
	})
}

func createQuickbarLeft(x, y int32, warrior bool) {
	root := newQuickbarRoot(1032, x-1, y+26, 61, 48)
	storeGUIWindowReference(&quickbarControlStorage.left, root)
	windowFieldOffset46AE40(root, 1, -26)
	icon := "QuickBarSpellSetBase"
	if warrior {
		icon = "QuickBarWarriorLeft"
	}
	setQuickbarIcons(root, icon, icon)
	if !warrior {
		root.SetUserDataWord(uint32(quickbarSpellSetPanel))
	}
	setQuickbarWindowCallbacks(root, quickbarWindowCallbacks{event: quickbarWindowABI.frame, draw: quickbarWindowABI.arrow.draw}, quickbarFrameEvent, drawQuickbarArrow_45F6F0, nil)
	bookBase := newQuickbarWindow(root, 1160, 0, 9, 29, 30)
	storeGUIWindowReference(&quickbarControlStorage.bookButton, bookBase)
	setQuickbarIcons(bookBase, "SpellbookButton", "SpellbookButtonLit")
	book := newQuickbarWindow(bookBase, 1064, 1, 2, 28, 28)
	setQuickbarWindowCallbacks(book, quickbarWindowABI.book, quickbarBookEvent, drawBlankQuickbarWindow, quickbarBookHover)
	setQuickbarTooltip(book, "OpenSpellBookTT")
	if warrior {
		return
	}
	for _, spec := range [...]quickbarArrowSpec{
		{x: 30, y: 0, width: 15, height: 19, iconX: -29, iconY: -26,
			image: "QuickBarSpellSetUpLit", tooltip: "ToolTipPrevSpellSet", id: quickbarPreviousSpellSet},
		{x: 30, y: 29, width: 15, height: 19, iconX: -29, iconY: -55,
			image: "QuickBarSpellSetDownLit", tooltip: "ToolTipNextSpellSet", id: quickbarNextSpellSet},
		{x: 48, y: 16, width: 13, height: 17, iconX: -47, iconY: -42,
			image: "QuickBarSpellSetMaxLit", tooltip: "ToolTipAllSpellSets", id: quickbarToggleSpellSets},
	} {
		newQuickbarArrow(root, spec)
	}
	drag := newQuickbarWindow(nil, 1032, 0, 0, 1, 1)
	storeGUIWindowReference(&quickbarControlStorage.dragWindow, drag)
	setQuickbarWindowCallbacks(drag, quickbarWindowABI.drag, quickbarDragEvent, drawQuickbarDrag, nil)
	title := newQuickbarRoot(1152, x, y, 2, 2)
	storeGUIWindowReference(&quickbarControlStorage.title, title)
	title.DrawData().BgImageHnd = Nox_xxx_gLoadImg("QuickBarTitle").C()
	label := newQuickbarWindow(title, 8, 115, 6, 101, 14)
	setQuickbarDraw(label, quickbarWindowABI.spellLabel, drawQuickbarSpellSet_45F9B0)
}

func createQuickbarNuggets(warrior bool) bool {
	prefix, suffix := "QuickBarNugget", memmap.String(0x587000, quickbarNuggetLitSuffixOffset_5A7F54)
	if warrior {
		prefix, suffix = "QuickBarWarriorNugget", ""
	}
	for rowIndex := range 5 {
		bar := expandedQuickbarRowData_6D4418(rowIndex)
		root := quickbarRoot(bar)
		if root == nil {
			return false
		}
		x, y := int32(root.Offs().X)+10, int32(root.Offs().Y)+5
		offset := int32(0)
		for slot := range 5 {
			index := int32(0)
			if rowIndex == 4 {
				index = int32(slot)
			}
			win := newQuickbarRoot(1160, x+offset, y, 30, 10)
			image := fmt.Sprintf("%s%d", prefix, index+1)
			setQuickbarIcons(win, image, image+suffix)
			windowFieldOffset46AE40(win, -70-offset, -23)
			setQuickbarWindowCallbacks(win, quickbarWindowCallbacks{event: quickbarWindowABI.frame}, quickbarFrameEvent, nil, nil)
			quickbarWindowsFor(bar, true).nuggets[slot] = win
			updateQuickbarIcon(index, bar)
			if !warrior {
				child := newQuickbarWindow(win, 1032, 12, 0, 10, 10)
				setQuickbarWindowCallbacks(child, quickbarWindowABI.nugget, quickbarNuggetEvent, drawBlankQuickbarWindow, quickbarNuggetHover)
				child.SetUserDataWord(uint32(index) | uint32(rowIndex)<<16)
				quickbarWindowsFor(bar, true).nuggetChildren[slot] = child
			}
			if rowIndex == 4 {
				key := newQuickbarWindow(win, 1032, 13, 39, 10, 10)
				setQuickbarDraw(key, quickbarWindowABI.key, drawQuickbarKey)
				key.SetUserDataWord(uint32(index))
			} else {
				win.Hide()
			}
			offset += memmap.Int32(0x587000, quickbarSlotWidthsOffset_5A7970+4*uintptr(slot))
		}
	}
	return true
}

const (
	quickbarPanelWidth                   = 320
	quickbarPanelHeight                  = 74
	quickbarDropMarginAbovePanel         = 17
	quickbarLabelFontOffset_6D49E8       = 0x6D49E8 - 0x5D4594
	quickbarSlotWidthsOffset_5A7970      = 0x5A7970 - 0x587000 // 004602BB advances the button X by the current slot's width.
	quickbarNuggetLitSuffixOffset_5A7F54 = 0x5A7F54 - 0x587000 // 0045ED3B reads the lit image suffix.
	quickbarRootWindowFieldOffset        = 0xD0                // PE32 row state at 00460220.
	quickbarSlotWindowsFieldOffset       = 0xD4                // PE32 row state at 00460272.
)

func setQuickbarOrigin_45E1EC(x, y int32) {
	legacyWords.quickbarOriginX_6D4190 = legacyUint32(x)
	legacyWords.quickbarOriginY_6D4194 = legacyUint32(y)
}

func quickbarDropBounds_5A7A18() *[4]int32 {
	return memmap.PtrT[[4]int32](0x587000, 0x5A7A18-0x587000)
}

func updateQuickbarDropBounds_45E212(x, y, canvasHeight int32) {
	*quickbarDropBounds_5A7A18() = [4]int32{x, y - quickbarDropMarginAbovePanel, x + quickbarPanelWidth, canvasHeight}
}

func createQuickbarWindows_45E190() bool {
	*memmap.PtrUint32(0x5D4594, PendingQuickbarSpellOffset_6D4300) = 0
	*memmap.PtrUint8(0x5D4594, pendingQuickbarSpellByteOffset_6D4304) = 0
	ClearLegacyInputSlotFrame_416170(5)
	*memmap.PtrUint32(0x5D4594, pendingQuickbarCastFlagsOffset_6D4308) = 0
	*memmap.PtrUint32(0x5D4594, quickbarSpellTargetingOffset_6D430C) = 0
	*memmap.PtrUint32(0x5D4594, quickbarTrapWordOffset_6D491C) = 0
	*memmap.PtrUint8(0x5D4594, quickbarTrapByteOffset_6D4924) = 0
	fontHeight := int32(GetClient().R2().FontHeight(nil))
	setQuickbarOrigin_45E1EC((clientDisplayStorageNative.width-quickbarPanelWidth)/2, clientDisplayStorageNative.height-quickbarPanelHeight)
	quickbarControlStorage.font = GetClient().R2().GetFonts().FontPtrByName("small")
	if unsafe.Sizeof(uintptr(0)) == 4 {
		*memmap.PtrUint32(0x5D4594, quickbarLabelFontOffset_6D49E8) = uint32(uintptr(quickbarControlStorage.font))
	}
	x, y := int32(legacyWords.quickbarOriginX_6D4190), int32(legacyWords.quickbarOriginY_6D4194)
	updateQuickbarDropBounds_45E212(x, y, clientDisplayStorageNative.height)
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return false
	}
	class := player.PlayerClass()
	warrior := class == playerlib.Warrior
	drawC, draw := quickbarWindowABI.spell, drawQuickbarSpell
	if warrior {
		drawC, draw = quickbarWindowABI.ability, drawQuickbarAbility
	}
	newQuickbarRowWindow_4601F0(mainQuickbarData_5A7968(), x+69, y+32, 5, 0, quickbarWindowCallbacks{event: quickbarWindowABI.slot, draw: drawC}, quickbarSlotEvent, draw)
	quickbarRoot(mainQuickbarData_5A7968()).OnCanvasResize(func(previous, size image.Point) {
		x, y := int32((size.X-quickbarPanelWidth)/2), int32(size.Y-quickbarPanelHeight)
		setQuickbarOrigin_45E1EC(x, y)
		updateQuickbarDropBounds_45E212(x, y, int32(size.Y))
		if !warrior {
			legacyWords.trapQuickbarTargetY_6D4954 += legacyUint32(size.Y - previous.Y)
		}
	})
	for row := 3; row >= 0; row-- {
		bar := expandedQuickbarRowData_6D4418(row)
		newQuickbarRowWindow_4601F0(bar, x+69, y+32-int32(60*(4-row)), 5, 0,
			quickbarWindowCallbacks{event: quickbarWindowABI.slot, draw: quickbarWindowABI.spell}, quickbarSlotEvent, drawQuickbarSpell)
		quickbarRoot(bar).Hide()
		*quickbarByteAt(bar, quickbarSelectedRowFieldOffset) = 0
		syncQuickbarSelectedRowPointer(bar)
	}
	createQuickbarRight(x, y, player, class)
	if !warrior {
		createQuickbarTrapTray(x, y, fontHeight)
	}
	createQuickbarLeft(x, y, warrior)
	if !createQuickbarNuggets(warrior) {
		return false
	}
	initializeQuickbarAbilities_45EEAE(warrior)
	setQuickbarRow(0)
	return true
}
