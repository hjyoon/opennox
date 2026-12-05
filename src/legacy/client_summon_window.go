package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const summonSourceFile = `C:\NoxPost\src\Client\Gui\guisumn.c`

var summonEscortLit noxrender.ImageHandle
var summonCommands = [...]uintptr{0, 1, 3, 4, 5}

type summonWindowCallbacks struct {
	event, draw, tooltip unsafe.Pointer
}

var summonWindowProcedures [6]summonWindowCallbacks

func summonText(key string) *uint16 {
	return loadLocalizedString(key, summonSourceFile)
}
func summonCommandText(command uintptr) *uint16 {
	key := (*byte)(*memmap.PtrPtr(0x587000, 184344+4*command))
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
	if id <= 0 || id >= len(fieldGuides) {
		return nil
	}
	return front.R2().GetBag().AsImage(noxrender.ImageHandle(fieldGuides[id].cageImage))
}
func newSummonWindow(parent *gui.Window, flags gui.StatusFlags, x, y, w, h int32) *gui.Window {
	return GetClient().Cli().GUI.NewWindowRaw(parent, flags, int(x), int(y), int(w), int(h), nil)
}
func setSummonCallbacks(win *gui.Window, index int, event gui.WindowFunc, draw gui.WindowDrawFunc, tooltip gui.WindowTooltipFunc) {
	abi := summonWindowProcedures[index]
	if abi.event != nil || abi.draw != nil || abi.tooltip != nil {
		win.SetInputProcC(abi.event)
		win.SetDrawC(abi.draw)
		win.SetTooltipFunc(abi.tooltip)
		return
	}
	win.SetAllFuncs(event, draw, nil)
	win.SetTooltip(tooltip)
}
func drawBlankSummonWindow(*gui.Window, *gui.WindowData) int { return 1 }
func summonButtonEvent(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	packed, _ := ev.EventArgsC()
	return gui.RawEventResp(handleSummonButton(ev.EventCode(), packed))
}
func summonCommandEvent(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	return gui.RawEventResp(handleSummonCommand(win, ev.EventCode()))
}
func summonGridEvent(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	packed, _ := ev.EventArgsC()
	return gui.RawEventResp(handleSummonGrid(win, ev.EventCode(), packed))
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
func summonTooltipText(win *gui.Window, pos image.Point) *uint16 {
	wx, wy := summonWindowPosition(win)
	if record := summonRecordUnder(int32(pos.X), int32(pos.Y), wx, wy); record != nil {
		if thing := GetClient().Cli().Things.TypeByInd(int(int32(record.thing_id))); thing != nil {
			return thing.PrettyName
		}
	}
	return nil
}
func summonGridTooltip(win *gui.Window, _ *gui.WindowData, packed uintptr) {
	SetCursorTooltip_4776B0(alloc.GoString16(summonTooltipText(win, summonPointerPosition(packed))))
}
func summonButtonTooltip(_ *gui.Window, _ *gui.WindowData, _ uintptr) {
	var key string
	switch memmap.Uint32(0x587000, 184448) {
	case 3:
		key = "ccs:GUARD"
	case 4:
		key = "ccs:ESCORT"
	case 5:
		key = "ccs:HUNT"
	default:
		return
	}
	SetCursorTooltip_4776B0(alloc.GoString16(summonText(key)))
}

func setSummonCommand(command int32) int32 {
	*memmap.PtrUint32(0x587000, 184448) = uint32(command)
	switch command {
	case 3:
		return setSummonButtonImages(summonImage(1321020), summonImage(1321016))
	case 4:
		return setSummonButtonImages(summonImage(1321028), summonEscortLit)
	case 5:
		return setSummonButtonImages(summonImage(1321012), summonImage(1321008))
	default:
		return command - 5
	}
}

func Nox_xxx_guiSummonCreatureLoad_4C1D80() int {
	x, y := clientDisplayStorageNative.width-95, int32(-145)
	*memmap.PtrInt32(0x5D4594, 1321004) = 0
	*memmap.PtrInt32(0x5D4594, 1321000) = int32(y)
	summonCageX, summonCageY = int32(x), int32(y)
	root := newSummonWindow(nil, 8, x, y, 87, 115)
	root.AnchorToCanvas(gui.CanvasEnd, gui.CanvasStart)
	root.OnCanvasResize(func(_, size image.Point) { summonCageX = int32(size.X - 95) })
	summonWindowOwner.root = root
	root.AddCleanup(func() {
		if summonWindowOwner.root == root {
			summonWindowOwner.root, summonWindowOwner.grid = nil, nil
		}
	})
	setSummonCallbacks(root, 0, nil, drawBlankSummonWindow, nil)
	grid := newSummonWindow(root, 136, 5, 38, 76, 76)
	summonWindowOwner.grid = grid
	setSummonCallbacks(grid, 1, summonGridEvent, drawSummonBox, summonGridTooltip)
	grid.DrawData().SetTooltip(GetClient().Cli().Strings(), alloc.GoString16(summonText("ToolTipSummon")))
	*memmap.PtrPtr(0x5D4594, 1320996) = unsafe.Pointer(Nox_xxx_gLoadImg("CreatureCageBottom").C())
	top := newSummonWindow(grid, 160, 0, 0, 1, 1)
	top.DrawData().SetBackgroundImage(Nox_xxx_gLoadImg("CreatureCageTop"))
	top.DrawData().SetImagePoint(image.Pt(-5, -38))
	cage := newSummonWindow(root, 8, 19, 0, 48, 39)
	setSummonCallbacks(cage, 2, func(*gui.Window, gui.WindowEvent) gui.WindowEventResp { return gui.RawEventResp(1) }, drawBlankSummonWindow, nil)
	names := [...]string{
		"CreatureCageHuntButtonLit", "CreatureCageHuntButton",
		"CreatureCageGuardButtonLit", "CreatureCageGuardButton",
		"CreatureCageEscortButtonLit", "CreatureCageEscortButton",
	}
	for i, name := range names {
		img := Nox_xxx_gLoadImg(name).C()
		if i == 4 {
			summonEscortLit = noxrender.ImageHandle(img)
		} else {
			*memmap.PtrPtr(0x5D4594, 1321008+4*uintptr(i)) = unsafe.Pointer(img)
		}
	}
	button := newSummonWindow(nil, 168, x+27, y+12, 34, 34)
	button.AnchorToCanvas(gui.CanvasEnd, gui.CanvasStart)
	summonWindowOwner.button = button
	button.AddCleanup(func() {
		if summonWindowOwner.button == button {
			summonWindowOwner.button = nil
		}
	})
	button.DrawData().SetGroup(button.DrawData().Group() | 0x100)
	setSummonCallbacks(button, 3, summonButtonEvent, nil, summonButtonTooltip)
	setSummonButtonImages(summonImage(1321028), summonEscortLit)
	button.DrawData().SetImagePoint(image.Pt(-27, -12))
	*memmap.PtrUint8(0x5D4594, 1321200) = 0
	root.Hide()
	button.Hide()
	for i := 0; i < summonRecordCount; i++ {
		summonRecordAt(i).active = 0
	}
	clearSummonGrid()
	summonWindowOwner.popup, summonSelected, summonCount = nil, nil, 0
	return 1
}

func stepSummonCage(state byte, y, shown, hidden int32) (byte, int32) {
	// The original animation compares signed screen coordinates.
	switch state {
	case 1:
		y += 20
		if y >= shown {
			return 2, shown
		}
	case 3:
		y -= 20
		if y <= hidden {
			return 0, hidden
		}
	}
	return state, y
}

func updateSummonCage() (x, y int32) {
	root, button := summonWindowOwner.root, summonWindowOwner.button
	state := memmap.PtrUint8(0x5D4594, 1321200)
	prev := *state
	next, y := stepSummonCage(prev, summonCageY, memmap.Int32(0x5D4594, 1321004), memmap.Int32(0x5D4594, 1321000))
	summonCageY = y
	*state = next
	if prev == 3 && next == 0 {
		root.Hide()
		button.Hide()
	}
	x = summonCageX
	root.SetPos(image.Pt(int(x), int(y)))
	button.SetPos(image.Pt(int(x+27), int(y+12)))
	return x, y
}

func drawSummonCell(record *summonRecord, windowX, windowY int32) {
	if record.size != 1 && record.size != 2 && record.size != 4 {
		return
	}
	w, h := summonGridSpan(int32(record.size))
	x := windowX + 38*record.grid_x + 2
	y := windowY + 38*record.grid_y + 2
	width, height := 38*w-4, 38*h-4
	if record.highlight != 0 {
		setMeterColor(clientRenderColors.yellow)
		record.highlight = 0
		drawMeterRect(int32(x), int32(y), int32(width), int32(height))
	} else if img := summonCageImage(int32(record.thing_id)); img != nil {
		GetClient().R2().DrawImageAt(img, image.Pt(int(x), int(y)))
	} else {
		cx, cy := int32(x+width/2), int32(y+height/2)
		setMeterColor(memmap.Uint32(0x85B3FC, 956))
		renderer := GetClient().R2()
		renderer.DrawPointRad(image.Pt(int(cx), int(cy)), 9, renderer.Data().Color2())
		renderer.DrawCircle(int(cx), int(cy), 9, noxcolor.RGBA5551(memmap.Int32(0x852978, 4)))
	}
	allyHealth := lookupAllyHealth_495020(record.net_code)
	if allyHealth == nil {
		return
	}
	var fillHeight int32
	if allyHealth.maximumHP != 0 {
		fillHeight = height * int32(allyHealth.currentHP) / int32(allyHealth.maximumHP)
	}
	const healthBarWidth = 2 // GAME.EXE 004C228F draws along the right edge of the cell.
	barBackgroundColor := clientRenderColors.violet
	barFillColor := memmap.Uint32(0x85B3FC, 0x85B7A8-0x85B3FC)
	if allyHealth.poisonMarker != 0 {
		barBackgroundColor = memmap.Uint32(0x85B3FC, 0x85B7D4-0x85B3FC)
		barFillColor = uint32(worldWordStorage.clientHighlightColor_853BAC)
	}
	barLeft := x + width - healthBarWidth
	setMeterColor(barBackgroundColor)
	drawMeterRect(barLeft, y, healthBarWidth, height)
	setMeterColor(barFillColor)
	drawMeterRect(barLeft, y+height-fillHeight, healthBarWidth, fillHeight)
}

func summonRecordUnder(x, y, windowX, windowY int32) *summonRecord {
	cell := summonGridCell(int32((x-windowX)/38), int32((y-windowY)/38))
	if cell == nil {
		return nil
	}
	return *cell
}

func drawSummonBox(win *gui.Window, _ *gui.WindowData) int {
	mouse := GetClient().GetMousePos()
	x, y := updateSummonCage()
	wx, wy := summonWindowPosition(win)
	summonFontHeight()
	if img := GetClient().R2().GetBag().AsImage(summonImage(1320996)); img != nil {
		GetClient().R2().DrawImageAt(img, image.Pt(int(x), int(y)))
	}
	for i := 0; i < summonRecordCount; i++ {
		if record := summonRecordAt(i); record.active != 0 {
			drawSummonCell(record, wx, wy)
		}
	}
	hoverFlag := memmap.PtrUint32(0x5D4594, 1321212)
	overButton := summonWindowContains(summonWindowOwner.button, mouse)
	if summonWindowContains(win, mouse) || overButton || *hoverFlag == 1 {
		hovered := summonRecordUnder(int32(mouse.X), int32(mouse.Y), wx, wy)
		*hoverFlag = 0
		for record := firstSummon(); record != nil; record = nextSummon(record) {
			if sprite := GetClient().Cli().Objs.ByNetCodeDynamic(int(int32(record.net_code))); sprite != nil {
				if record == hovered || overButton {
					sprite.ObjFlags |= 0x40000000
					*hoverFlag = 1
				} else {
					sprite.ObjFlags &^= 0x40000000
				}
			}
		}
	}
	if popup := summonWindowOwner.popup; popup != nil && !summonWindowContains(popup, mouse) {
		hideSummonPopup()
	}
	return 1
}

func handleSummonButton(event int, packed uintptr) int {
	switch event {
	case 5, 6:
		return 1
	case 7:
		summonSelected = nil
		p := summonPointerPosition(packed)
		createSummonList(p)
		summonWindowOwner.button.DrawData().StateFlags |= 2
		return 1
	case 17:
		summonWindowOwner.button.DrawData().StateFlags |= 2
	case 18:
		summonWindowOwner.button.DrawData().StateFlags &^= 2
	}
	return 0
}

func createSummonList(pos image.Point) {
	legacyWords.nox_xxx_screenWidth_587000_184452 = 0
	for _, command := range summonCommands {
		text := summonCommandText(command)
		width := clientRankTextWidth(text, int(clientDisplayStorageNative.width))
		if w := legacyUint32(width); w > legacyWords.nox_xxx_screenWidth_587000_184452 {
			legacyWords.nox_xxx_screenWidth_587000_184452 = w
		}
	}
	legacyWords.nox_xxx_screenWidth_587000_184452 += 8
	row := summonFontHeight() + 2
	width, height := int32(legacyWords.nox_xxx_screenWidth_587000_184452), 5*row+12
	x := int32(pos.X) - width/2
	y := int32(pos.Y) - height/2
	if x < 0 {
		x = 0
	} else if x+width >= clientDisplayStorageNative.width {
		x = clientDisplayStorageNative.width - width - 1
	}
	if y < 0 {
		y = 0
	} else if y+height >= clientDisplayStorageNative.height {
		y = clientDisplayStorageNative.width - height - 1
	}
	popup := newSummonWindow(nil, 40, x, y, width, height)
	summonWindowOwner.popup = popup
	popup.AddCleanup(func() {
		if summonWindowOwner.popup == popup {
			summonWindowOwner.popup = nil
			summonSelected = nil
		}
	})
	setSummonCallbacks(popup, 4, nil, func(win *gui.Window, _ *gui.WindowData) int { return DrawSummonCommandPopup_4C26F0(win) }, nil)
	popup.ShowModal()
	for i, command := range summonCommands {
		button := newSummonWindow(popup, 8, 0, int32(i)*(row+2), width, row+1)
		setSummonCallbacks(button, 5, summonCommandEvent, drawSummonCommand, nil)
		*(*uintptr)(unsafe.Pointer(&button.WidgetData)) = command
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(791, 100)
}

func drawSummonOutlinedText(x, y int32, color, shadow uint32, text *uint16) int32 {
	setBriefingTextColor(shadow)
	for i := uintptr(0); i < 4; i++ {
		dx := memmap.Int32(0x587000, 184520+8*i)
		dy := memmap.Int32(0x587000, 184524+8*i)
		drawBriefingText(nil, text, int32(x)+dx, int32(y)+dy)
	}
	setBriefingTextColor(color)
	return drawBriefingText(nil, text, int32(x), int32(y))
}

func drawSummonCommand(win *gui.Window, _ *gui.WindowData) int {
	command := uintptr(win.WidgetData)
	summonCarnivorousPlant()
	selected := summonSelected
	if selected == nil && command == 1 {
		return 1
	}

	text := summonCommandText(command)
	x, y := summonWindowPosition(win)
	textWidth := clientRankTextWidth(text, 0)
	mouse := GetClient().GetMousePos()
	summonFontHeight()
	x += (int32(legacyWords.nox_xxx_screenWidth_587000_184452)-textWidth)/2 + 1
	y += 3
	shadow := clientRenderColors.black
	if summonWindowContains(win, mouse) {
		drawSummonOutlinedText(x, y, clientRenderColors.yellow, shadow, text)
		last := memmap.PtrUint32(0x587000, 184552)
		if command != uintptr(*last) {
			*last = uint32(command)
			Nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
		}
		return 1
	}
	color := memmap.Uint32(0x85B3FC, 956)
	if selected != nil {
		if summonMayMove(selected) || (command != 4 && command != 5) {
			color = clientRenderColors.white
		}
	} else if (command != 4 && command != 5) || summonHasMobile() != 0 {
		color = clientRenderColors.blue
	}
	drawSummonOutlinedText(x, y, color, shadow, text)
	return 1
}

func handleSummonCommand(win *gui.Window, event int) int {
	switch event {
	case 5, 6:
		return 1
	case 7:
		command := int32(uintptr(win.WidgetData))
		selected := summonSelected
		if command != 2 && (selected != nil || command != 1) {
			orderSummon(selected, int32(command))
		}
		return 1
	default:
		return 0
	}
}

func handleSummonGrid(win *gui.Window, event int, packed uintptr) int {
	switch event {
	case 5, 6:
		return 1
	case 7:
		pos := summonPointerPosition(packed)
		wx, wy := summonWindowPosition(win)
		record := summonRecordUnder(int32(pos.X), int32(pos.Y), wx, wy)
		summonSelected = record
		if record != nil {
			createSummonList(pos)
		}
		return 1
	default:
		return 0
	}
}
