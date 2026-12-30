package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const summonSourceFile = `C:\NoxPost\src\Client\Gui\guisumn.c`

const (
	summonCommandTextOffset_5B4018      = 0x5B4018 - 0x587000 // GAME.EXE 004C2571 scans the ccs: keys.
	summonCurrentCommandOffset_5B4080   = 0x5B4080 - 0x587000 // GAME.EXE 004C1CA4 stores the current command.
	summonTextOutlineOffset_5B40C8      = 0x5B40C8 - 0x587000 // GAME.EXE 004C2A1D starts iterating the four offsets.
	summonLastHoverCommandOffset_5B40E8 = 0x5B40E8 - 0x587000 // GAME.EXE 004C28E1 records the hovered command.
	summonCageBottomImageOffset_716DB8  = 0x716DB8 - 0x5D4594
	summonCageSlideLimitsOffset_716DBC  = 0x716DBC - 0x5D4594
	summonHuntLitImageOffset_716DC4     = 0x716DC4 - 0x5D4594
	summonHuntImageOffset_716DC8        = 0x716DC8 - 0x5D4594
	summonGuardLitImageOffset_716DCC    = 0x716DCC - 0x5D4594
	summonGuardImageOffset_716DD0       = 0x716DD0 - 0x5D4594
	summonEscortLitImageOffset_716DD4   = 0x716DD4 - 0x5D4594
	summonEscortImageOffset_716DD8      = 0x716DD8 - 0x5D4594
	summonGridHoverMarkerOffset_716E90  = 0x716E90 - 0x5D4594 // GAME.EXE 004C231F checks whether hover cleanup is pending.
	summonHealthFillColorOffset_85B7A8  = 0x85B7A8 - 0x85B3FC // Read at 004C22AC for an unpoisoned creature.
	summonMutedColorOffset_85B7B8       = 0x85B7B8 - 0x85B3FC
	summonPoisonBarColorOffset_85B7D4   = 0x85B7D4 - 0x85B3FC // Read at 004C226B for a poisoned creature.
	summonCageCanvasRightInset          = 95
	summonCageHiddenY                   = -145
	summonCageSlideStep                 = 20
	summonOrderButtonOffsetX            = 27
	summonOrderButtonOffsetY            = 12
	summonGridCellPixels                = 38
	summonGridCellInset                 = 2
)

type summonCageSlideLimits struct {
	hiddenTop int32 // PE32 +0x00 (00716DBC). Read by GAME.EXE 004C2007.
	shownTop  int32 // PE32 +0x04 (00716DC0). Read by GAME.EXE 004C204B.
}

func summonCageSlideLimits_716DBC() *summonCageSlideLimits {
	return memmap.PtrT[summonCageSlideLimits](0x5D4594, summonCageSlideLimitsOffset_716DBC)
}

const (
	summonCageRootCallbacks = iota
	summonGridCallbacks
	summonCageFrameCallbacks
	summonOrderButtonCallbacks
	summonPopupFrameCallbacks
	summonPopupRowCallbacks
	summonCallbackGroupCount
)

var summonEscortLitImage_716DD4 noxrender.ImageHandle
var summonCommandsByRow = [...]uintptr{summonBanishCommand, summonObserveCommand, summonGuardCommand, summonEscortCommand, summonHuntCommand}

type summonWindowCallbacks struct {
	event, draw, tooltip unsafe.Pointer
}

var summonWindowABIHandlers [summonCallbackGroupCount]summonWindowCallbacks

func summonText(key string) *uint16 {
	return loadLocalizedString(key, summonSourceFile)
}
func summonCommandText(command uintptr) *uint16 {
	key := (*byte)(*memmap.PtrPtr(0x587000, summonCommandTextOffset_5B4018+4*command))
	return summonText(alloc.GoString(key))
}
func summonImage(offset uintptr) noxrender.ImageHandle {
	return noxrender.ImageHandle(*memmap.PtrPtr(0x5D4594, offset))
}
func setSummonButtonImages(normal, lit noxrender.ImageHandle) int32 {
	button := summonWindowOwner.button
	if button == nil {
		return -2
	}
	draw := button.DrawData()
	draw.BgImageHnd, draw.SelImageHnd, draw.HlImageHnd = normal, lit, lit
	return 0
}
func summonCageImage(thingID int32) *noxrender.Image {
	front := GetClient()
	thing := front.Cli().Things.TypeByInd(int(thingID))
	if thing == nil || thing.Name == nil {
		return nil
	}
	id := server.RewardFieldGuideID4F0D20(alloc.GoString(thing.Name))
	handle := fieldGuideCageImage_427430(id)
	if handle == nil {
		return nil
	}
	return front.R2().GetBag().AsImage(noxrender.ImageHandle(handle))
}
func newSummonWindow(parent *gui.Window, flags gui.StatusFlags, x, y, w, h int32) *gui.Window {
	return GetClient().Cli().GUI.NewWindowRaw(parent, flags, int(x), int(y), int(w), int(h), nil)
}
func setSummonCallbacks(win *gui.Window, callbackGroup int, event gui.WindowFunc, draw gui.WindowDrawFunc, tooltip gui.WindowTooltipFunc) {
	abi := summonWindowABIHandlers[callbackGroup]
	if abi.event != nil || abi.draw != nil || abi.tooltip != nil {
		win.SetInputProcC(abi.event)
		win.SetDrawC(abi.draw)
		win.SetTooltipFunc(abi.tooltip)
		return
	}
	win.SetAllFuncs(event, draw, nil)
	win.SetTooltip(tooltip)
}
func drawBlankSummonWindow_4C24A0(*gui.Window, *gui.WindowData) int { return 1 }

func ignoreSummonControlRootInput_4C2BD0(*gui.Window, gui.WindowEvent) gui.WindowEventResp {
	return nil
}

func consumeSummonControlInput_4C2BE0(*gui.Window, gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(1)
}

func summonButtonEvent(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	packed, _ := ev.EventArgsC()
	return gui.RawEventResp(handleSummonOrderButton_4C24B0(ev.EventCode(), packed))
}
func summonCommandEvent(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleSummonCommand_4C2A60(win, ev.EventCode()))
}
func summonGridEvent(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	packed, _ := ev.EventArgsC()
	return gui.RawEventResp(handleSummonGrid_4C2B10(win, ev.EventCode(), packed))
}
func summonFontHeight() int32 {
	r := GetClient().R2()
	return int32(r.FontHeight(r.GetFonts().AsFont(nil)))
}
func summonWindowPosition(win *gui.Window) (int32, int32) {
	pos := win.GlobalPos()
	return int32(pos.X), int32(pos.Y)
}
func summonWindowContains(win *gui.Window, pos image.Point) bool {
	if win == nil {
		return false
	}
	min := win.GlobalPos()
	max := min.Add(win.Size())
	return min.X <= pos.X && pos.X <= max.X && min.Y <= pos.Y && pos.Y <= max.Y
}
func summonPointerPosition(packed uintptr) image.Point {
	return image.Pt(int(uint16(packed)), int(uint16(packed>>16)))
}

// summonTooltipText_4C2C60 returns the creature type's original WCHAR name
// for the grid cell under the pointer. GAME.EXE PE32 file offset 0x0C2C60.
func summonTooltipText_4C2C60(win *gui.Window, pos image.Point) *uint16 {
	gridLeft, gridTop := summonWindowPosition(win)
	if record := summonRecordUnder(int32(pos.X), int32(pos.Y), gridLeft, gridTop); record != nil {
		if thing := GetClient().Cli().Things.TypeByInd(int(int32(record.creatureTypeIndex))); thing != nil {
			return thing.PrettyName
		}
	}
	return nil
}

// summonGridTooltip_4C2C20 decodes the packed mouse coordinates.
// GAME.EXE PE32 file offset 0x0C2C20.
func summonGridTooltip_4C2C20(win *gui.Window, _ *gui.WindowData, packed uintptr) {
	SetCursorTooltipUTF16_4776B0(summonTooltipText_4C2C60(win, summonPointerPosition(packed)))
}

// summonOrderTooltip_4C2CE0 shows the name of the current cage order.
// GAME.EXE PE32 file offset 0x0C2CE0.
func summonOrderTooltip_4C2CE0(_ *gui.Window, _ *gui.WindowData, _ uintptr) {
	var key string
	switch memmap.Uint32(0x587000, summonCurrentCommandOffset_5B4080) {
	case summonGuardCommand:
		key = "ccs:GUARD"
	case summonEscortCommand:
		key = "ccs:ESCORT"
	case summonHuntCommand:
		key = "ccs:HUNT"
	default:
		return
	}
	SetCursorTooltipUTF16_4776B0(summonText(key))
}

func setSummonCommand_4C1CA0(command int32) int32 {
	*memmap.PtrUint32(0x587000, summonCurrentCommandOffset_5B4080) = uint32(command)
	switch command {
	case summonGuardCommand:
		return setSummonButtonImages(summonImage(summonGuardImageOffset_716DD0), summonImage(summonGuardLitImageOffset_716DCC))
	case summonEscortCommand:
		return setSummonButtonImages(summonImage(summonEscortImageOffset_716DD8), summonEscortLitImage_716DD4)
	case summonHuntCommand:
		return setSummonButtonImages(summonImage(summonHuntImageOffset_716DC8), summonImage(summonHuntLitImageOffset_716DC4))
	default:
		return command - summonHuntCommand
	}
}

// Nox_xxx_guiSummonCreatureLoad_4C1D80 follows the cage setup at GAME.EXE
// PE32 file offset 0x0C1D80. Window and image slots use their PE32 addresses.
func Nox_xxx_guiSummonCreatureLoad_4C1D80() int {
	cageLeft, cageTop := clientDisplayStorageNative.width-summonCageCanvasRightInset, int32(summonCageHiddenY)
	limits := summonCageSlideLimits_716DBC()
	limits.shownTop, limits.hiddenTop = 0, cageTop
	summonCageX_716DB0, summonCageY_716DB4 = cageLeft, cageTop
	root := newSummonWindow(nil, gui.StatusEnabled, cageLeft, cageTop, 87, 115)
	root.AnchorToCanvas(gui.CanvasEnd, gui.CanvasStart)
	root.OnCanvasResize(func(_, size image.Point) { summonCageX_716DB0 = int32(size.X - summonCageCanvasRightInset) })
	summonWindowOwner.root = root
	root.AddCleanup(func() {
		if summonWindowOwner.root == root {
			summonWindowOwner.root, summonWindowOwner.grid = nil, nil
		}
	})
	setSummonCallbacks(root, summonCageRootCallbacks, ignoreSummonControlRootInput_4C2BD0, drawBlankSummonWindow_4C24A0, nil)
	const gridPixels = summonGridSide * summonGridCellPixels
	grid := newSummonWindow(root, gui.StatusEnabled|gui.StatusImage, 5, 38, gridPixels, gridPixels)
	summonWindowOwner.grid = grid
	setSummonCallbacks(grid, summonGridCallbacks, summonGridEvent, drawSummonCage_4C1FE0, summonGridTooltip_4C2C20)
	grid.DrawData().SetTooltipUTF16(GetClient().Cli().Strings(), summonText("ToolTipSummon"))
	*memmap.PtrPtr(0x5D4594, summonCageBottomImageOffset_716DB8) = unsafe.Pointer(Nox_xxx_gLoadImg("CreatureCageBottom").C())
	top := newSummonWindow(grid, gui.StatusAbove|gui.StatusImage, 0, 0, 1, 1)
	top.DrawData().SetBackgroundImage(Nox_xxx_gLoadImg("CreatureCageTop"))
	top.DrawData().SetImagePoint(image.Pt(-5, -38))
	cage := newSummonWindow(root, gui.StatusEnabled, 19, 0, 48, 39)
	setSummonCallbacks(cage, summonCageFrameCallbacks, consumeSummonControlInput_4C2BE0, drawBlankSummonWindow_4C24A0, nil)
	images := [...]struct {
		name string
		slot uintptr
	}{
		{"CreatureCageHuntButtonLit", summonHuntLitImageOffset_716DC4},
		{"CreatureCageHuntButton", summonHuntImageOffset_716DC8},
		{"CreatureCageGuardButtonLit", summonGuardLitImageOffset_716DCC},
		{"CreatureCageGuardButton", summonGuardImageOffset_716DD0},
		{"CreatureCageEscortButtonLit", summonEscortLitImageOffset_716DD4},
		{"CreatureCageEscortButton", summonEscortImageOffset_716DD8},
	}
	for _, imageSlot := range images {
		handle := Nox_xxx_gLoadImg(imageSlot.name).C()
		if imageSlot.slot == summonEscortLitImageOffset_716DD4 {
			summonEscortLitImage_716DD4 = noxrender.ImageHandle(handle)
		} else {
			*memmap.PtrPtr(0x5D4594, imageSlot.slot) = unsafe.Pointer(handle)
		}
	}
	button := newSummonWindow(nil, gui.StatusEnabled|gui.StatusAbove|gui.StatusImage, cageLeft+summonOrderButtonOffsetX, cageTop+summonOrderButtonOffsetY, 34, 34)
	button.AnchorToCanvas(gui.CanvasEnd, gui.CanvasStart)
	summonWindowOwner.button = button
	button.AddCleanup(func() {
		if summonWindowOwner.button == button {
			summonWindowOwner.button = nil
		}
	})
	button.DrawData().SetGroup(button.DrawData().Group() | 0x100)
	setSummonCallbacks(button, summonOrderButtonCallbacks, summonButtonEvent, nil, summonOrderTooltip_4C2CE0)
	setSummonButtonImages(summonImage(summonEscortImageOffset_716DD8), summonEscortLitImage_716DD4)
	button.DrawData().SetImagePoint(image.Pt(-summonOrderButtonOffsetX, -summonOrderButtonOffsetY))
	*memmap.PtrUint8(0x5D4594, summonCagePhaseOffset_716E84) = summonCageHidden
	root.Hide()
	button.Hide()
	for i := 0; i < summonRecordCount; i++ {
		summonRecordAt(i).activeMarker = 0
	}
	clearSummonGrid_4C2BF0()
	summonWindowOwner.popup, selectedSummon_716E88, activeSummonCount_716E80 = nil, nil, 0
	return 1
}

func stepSummonCageSlide_4C1FE0(phase byte, cageTop, shownTop, hiddenTop int32) (byte, int32) {
	// GAME.EXE 004C2017 and 004C205B compare signed screen coordinates.
	switch phase {
	case summonCageOpening:
		cageTop += summonCageSlideStep
		if cageTop >= shownTop {
			return summonCageShown, shownTop
		}
	case summonCageClosing:
		cageTop -= summonCageSlideStep
		if cageTop <= hiddenTop {
			return summonCageHidden, hiddenTop
		}
	}
	return phase, cageTop
}

func updateSummonCagePosition_4C1FEB() {
	phase := memmap.PtrUint8(0x5D4594, summonCagePhaseOffset_716E84)
	previousPhase := *phase
	limits := summonCageSlideLimits_716DBC()
	nextPhase, cageTop := stepSummonCageSlide_4C1FE0(previousPhase, summonCageY_716DB4, limits.shownTop, limits.hiddenTop)
	summonCageY_716DB4 = cageTop
	*phase = nextPhase
	if previousPhase == summonCageClosing && nextPhase == summonCageHidden {
		summonWindowOwner.root.Hide()
		summonWindowOwner.button.Hide()
	}
	summonWindowOwner.root.SetPos(image.Pt(int(summonCageX_716DB0), int(summonCageY_716DB4)))
	summonWindowOwner.button.SetPos(image.Pt(int(summonCageX_716DB0+summonOrderButtonOffsetX), int(summonCageY_716DB4+summonOrderButtonOffsetY)))
}

func drawSummonCell(record *summonRecord, gridLeft, gridTop int32) {
	if record.footprint != summonFootprintSmall && record.footprint != summonFootprintMedium && record.footprint != summonFootprintLarge {
		return
	}
	columns, rows := summonGridSpan(int32(record.footprint))
	cellLeft := gridLeft + summonGridCellPixels*record.gridColumn + summonGridCellInset
	cellTop := gridTop + summonGridCellPixels*record.gridRow + summonGridCellInset
	cellWidth := summonGridCellPixels*columns - 2*summonGridCellInset
	cellHeight := summonGridCellPixels*rows - 2*summonGridCellInset
	if record.pendingCellHighlight != 0 {
		setMeterColor(clientRenderColors.yellow)
		record.pendingCellHighlight = 0
		drawMeterRect(cellLeft, cellTop, cellWidth, cellHeight)
	} else if img := summonCageImage(int32(record.creatureTypeIndex)); img != nil {
		GetClient().R2().DrawImageAt(img, image.Pt(int(cellLeft), int(cellTop)))
	} else {
		centerX, centerY := cellLeft+cellWidth/2, cellTop+cellHeight/2
		setMeterColor(memmap.Uint32(0x85B3FC, summonMutedColorOffset_85B7B8))
		renderer := GetClient().R2()
		renderer.DrawPointRadPacked(image.Pt(int(centerX), int(centerY)), 9, renderer.Data().Color2Packed())
		drawPackedCircle_4C3270(renderer, int(centerX), int(centerY), 9, memmap.Uint32(0x852978, defaultDarkGrayColorOffset_85297C))
	}
	// GAME.EXE 004C222D reads all three values before choosing the cage palette.
	var currentHP, maximumHP uint16
	var poisonMarker byte
	if !readAllyHealthFields_495180(record.netCode, &currentHP, &maximumHP, &poisonMarker) {
		return
	}
	var fillHeight int32
	if maximumHP != 0 {
		fillHeight = cellHeight * int32(currentHP) / int32(maximumHP)
	}
	const healthBarWidth = 2 // GAME.EXE 004C228F draws along the right edge of the cell.
	barBackgroundColor := clientRenderColors.darkRed
	if poisonMarker != 0 {
		barBackgroundColor = memmap.Uint32(0x85B3FC, summonPoisonBarColorOffset_85B7D4)
	}
	barLeft := cellLeft + cellWidth - healthBarWidth
	setMeterColor(barBackgroundColor)
	drawMeterRect(barLeft, cellTop, healthBarWidth, cellHeight)
	// 004C22A3 and 004C22AC read the fill color after drawing the background.
	var barFillColor uint32
	if poisonMarker != 0 {
		barFillColor = uint32(worldWordStorage.clientHighlightColor_853BAC)
	} else {
		barFillColor = memmap.Uint32(0x85B3FC, summonHealthFillColorOffset_85B7A8)
	}
	setMeterColor(barFillColor)
	drawMeterRect(barLeft, cellTop+cellHeight-fillHeight, healthBarWidth, fillHeight)
}

func summonRecordUnder(pointerX, pointerY, gridLeft, gridTop int32) *summonRecord {
	cell := summonGridCell((pointerX-gridLeft)/summonGridCellPixels, (pointerY-gridTop)/summonGridCellPixels)
	if cell == nil {
		return nil
	}
	return *cell
}

func drawSummonCage_4C1FE0(win *gui.Window, _ *gui.WindowData) int {
	updateSummonCagePosition_4C1FEB()
	gridLeft, gridTop := summonWindowPosition(win)
	summonFontHeight()
	if img := GetClient().R2().GetBag().AsImage(summonImage(summonCageBottomImageOffset_716DB8)); img != nil {
		GetClient().R2().DrawImageAt(img, image.Pt(int(summonCageX_716DB0), int(summonCageY_716DB4)))
	}
	for recordIndex := 0; recordIndex < summonRecordCount; recordIndex++ {
		if record := summonRecordAt(recordIndex); record.activeMarker != 0 {
			drawSummonCell(record, gridLeft, gridTop)
		}
	}
	// 004C22EB samples the shared mouse coordinates after drawing the creatures.
	mouse := GetClient().GetMousePos()
	gridHoverMarker := memmap.PtrUint32(0x5D4594, summonGridHoverMarkerOffset_716E90)
	overButton := summonWindowContains(summonWindowOwner.button, mouse)
	if summonWindowContains(win, mouse) || overButton || *gridHoverMarker == 1 {
		hoveredRecord := summonRecordUnder(int32(mouse.X), int32(mouse.Y), gridLeft, gridTop)
		*gridHoverMarker = 0
		for record := firstActiveSummon_4C2D60(); record != nil; record = nextActiveSummon_4C2D90(record) {
			if drawable := GetClient().Cli().Objs.ByNetCodeDynamic(int(int32(record.netCode))); drawable != nil {
				if record == hoveredRecord || overButton {
					drawable.ObjFlags |= object.FlagSelected
					*gridHoverMarker = 1
				} else {
					drawable.ObjFlags &^= object.FlagSelected
				}
			}
		}
	}
	if popup := summonWindowOwner.popup; popup != nil && !summonWindowContains(popup, GetClient().GetMousePos()) {
		hideSummonPopup_4C2470()
	}
	return 1
}

func handleSummonOrderButton_4C24B0(event int, packedPointerPosition uintptr) int {
	switch event {
	case int(input.NOX_MOUSE_LEFT_DOWN), int(input.NOX_MOUSE_LEFT_DRAG_END):
		return 1
	case int(input.NOX_MOUSE_LEFT_UP):
		selectedSummon_716E88 = nil
		openSummonCommandPopup_4C2560(summonPointerPosition(packedPointerPosition))
		summonWindowOwner.button.DrawData().StateFlags |= summonOrderButtonHighlightBit
		return 1
	case gui.EventMouseEnter:
		summonWindowOwner.button.DrawData().StateFlags |= summonOrderButtonHighlightBit
	case gui.EventMouseLeave:
		summonWindowOwner.button.DrawData().StateFlags &^= summonOrderButtonHighlightBit
	}
	return 0
}

// summonCommandPopupOrigin_4C25EA centers the menu at the pointer. GAME.EXE
// 004C264A uses the canvas width in the lower-edge clamp.
func summonCommandPopupOrigin_4C25EA(pointerPosition image.Point, popupWidth, popupHeight, canvasWidth, canvasHeight int32) (left, top int32) {
	left = int32(pointerPosition.X) - popupWidth/2
	top = int32(pointerPosition.Y) - popupHeight/2
	if left < 0 {
		left = 0
	} else if left+popupWidth >= canvasWidth {
		left = canvasWidth - popupWidth - 1
	}
	if top < 0 {
		top = 0
	} else if top+popupHeight >= canvasHeight {
		top = canvasWidth - popupHeight - 1
	}
	return left, top
}

func openSummonCommandPopup_4C2560(pointerPosition image.Point) {
	legacyWords.summonCommandPopupWidth_5B4084 = 0
	for _, command := range summonCommandsByRow {
		text := summonCommandText(command)
		labelWidth := legacyUint32(clientRankTextWidth(text, int(clientDisplayStorageNative.width)))
		if labelWidth > legacyWords.summonCommandPopupWidth_5B4084 {
			legacyWords.summonCommandPopupWidth_5B4084 = labelWidth
		}
	}
	legacyWords.summonCommandPopupWidth_5B4084 += 8
	rowHeight := summonFontHeight() + 2
	popupWidth := int32(legacyWords.summonCommandPopupWidth_5B4084)
	popupHeight := int32(len(summonCommandsByRow))*rowHeight + 12
	popupLeft, popupTop := summonCommandPopupOrigin_4C25EA(pointerPosition, popupWidth, popupHeight, clientDisplayStorageNative.width, clientDisplayStorageNative.height)
	popup := newSummonWindow(nil, gui.StatusEnabled|gui.StatusAbove, popupLeft, popupTop, popupWidth, popupHeight)
	summonWindowOwner.popup = popup
	popup.AddCleanup(func() {
		if summonWindowOwner.popup == popup {
			summonWindowOwner.popup = nil
			selectedSummon_716E88 = nil
		}
	})
	setSummonCallbacks(popup, summonPopupFrameCallbacks, nil, func(win *gui.Window, _ *gui.WindowData) int { return DrawSummonCommandPopup_4C26F0(win) }, nil)
	popup.ShowModal()
	for rowIndex, command := range summonCommandsByRow {
		button := newSummonWindow(popup, gui.StatusEnabled, 0, int32(rowIndex)*(rowHeight+2), popupWidth, rowHeight+1)
		setSummonCallbacks(button, summonPopupRowCallbacks, summonCommandEvent, drawSummonCommand_4C27F0, nil)
		*(*uintptr)(unsafe.Pointer(&button.WidgetData)) = command
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundInventoryPickup, summonUISoundVolume)
}

func drawSummonOutlinedText_4C2A00(textLeft, textTop int32, foregroundColor, shadowColor uint32, text *uint16) int32 {
	setBriefingTextColor(shadowColor)
	shadowOffsets := memmap.PtrT[[4]ntype.Point32](0x587000, summonTextOutlineOffset_5B40C8)
	for _, offset := range shadowOffsets {
		drawBriefingText(nil, text, textLeft+offset.X, textTop+offset.Y)
	}
	setBriefingTextColor(foregroundColor)
	return drawBriefingText(nil, text, textLeft, textTop)
}

func drawSummonCommand_4C27F0(win *gui.Window, _ *gui.WindowData) int {
	command := uintptr(win.WidgetData)
	summonCarnivorousPlant()
	selectedRecord := selectedSummon_716E88
	if selectedRecord == nil && command == summonObserveCommand {
		return 1
	}

	text := summonCommandText(command)
	rowLeft, rowTop := summonWindowPosition(win)
	textWidth := clientRankTextWidth(text, 0)
	mouse := GetClient().GetMousePos()
	summonFontHeight()
	textLeft := rowLeft + (int32(legacyWords.summonCommandPopupWidth_5B4084)-textWidth)/2 + 1
	textTop := rowTop + 3
	shadowColor := clientRenderColors.black
	if summonWindowContains(win, mouse) {
		drawSummonOutlinedText_4C2A00(textLeft, textTop, clientRenderColors.yellow, shadowColor, text)
		lastHoverCommand := memmap.PtrUint32(0x587000, summonLastHoverCommandOffset_5B40E8)
		if command != uintptr(*lastHoverCommand) {
			*lastHoverCommand = uint32(command)
			Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellSelect, summonUISoundVolume)
		}
		return 1
	}
	labelColor := memmap.Uint32(0x85B3FC, summonMutedColorOffset_85B7B8)
	moveOrder := command == summonEscortCommand || command == summonHuntCommand
	if selectedRecord != nil {
		if summonCanTakeMoveOrder_4C2DD0(selectedRecord) || !moveOrder {
			labelColor = clientRenderColors.white
		}
	} else if !moveOrder || hasMobileSummon_4C2E00() != 0 {
		labelColor = clientRenderColors.skyBlue
	}
	drawSummonOutlinedText_4C2A00(textLeft, textTop, labelColor, shadowColor, text)
	return 1
}

func handleSummonCommand_4C2A60(win *gui.Window, event int) int {
	switch event {
	case int(input.NOX_MOUSE_LEFT_DOWN), int(input.NOX_MOUSE_LEFT_DRAG_END):
		return 1
	case int(input.NOX_MOUSE_LEFT_UP):
		command := int32(uintptr(win.WidgetData))
		selectedRecord := selectedSummon_716E88
		if command != summonIdleCommand && (selectedRecord != nil || command != summonObserveCommand) {
			sendSummonOrder_4C2A84(selectedRecord, command)
		}
		return 1
	default:
		return 0
	}
}

func handleSummonGrid_4C2B10(win *gui.Window, event int, packedPointerPosition uintptr) int {
	switch event {
	case int(input.NOX_MOUSE_LEFT_DOWN), int(input.NOX_MOUSE_LEFT_DRAG_END):
		return 1
	case int(input.NOX_MOUSE_LEFT_UP):
		pointerPosition := summonPointerPosition(packedPointerPosition)
		gridLeft, gridTop := summonWindowPosition(win)
		record := summonRecordUnder(int32(pointerPosition.X), int32(pointerPosition.Y), gridLeft, gridTop)
		selectedSummon_716E88 = record
		if record != nil {
			openSummonCommandPopup_4C2560(pointerPosition)
		}
		return 1
	default:
		return 0
	}
}
