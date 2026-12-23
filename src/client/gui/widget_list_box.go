package gui

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// ScrollListBoxItem follows the PE32 record initialized by GAME.EXE 004A4310.
type ScrollListBoxItem struct {
	ContentBottom uint32      // 0, 0; cumulative bottom edge in pixels
	Text          [256]uint16 // 1, 4
	TextColor     uint32      // 129, 516; text color
	LineHeight    uint32      // 130, 520; original height byte followed by padding
}

func (item *ScrollListBoxItem) renderedHeight(textOnly bool) uint32 {
	if textOnly {
		return item.LineHeight
	}
	return uint32(uint8(item.LineHeight))
}

// Stock 004A94A0 palette, indexed by the add-line event's second argument.
// Keep native color values instead of the original table of PE32 pointers.
var scrollListBoxColors = [...]noxcolor.RGBA5551{
	noxcolor.Black, noxcolor.Gray1, noxcolor.Gray2, noxcolor.Gray3, noxcolor.White,
	noxcolor.DarkRed, noxcolor.Red, noxcolor.LightRed, noxcolor.DarkGreen,
	noxcolor.Green, noxcolor.LightGreen, noxcolor.DarkBlue, noxcolor.Blue,
	noxcolor.Cyan, noxcolor.Orange, noxcolor.Yellow, noxcolor.LightYellow,
}

// ScrollListBoxData fields record the word index and byte offset in the
// original PE32 layout used by GAME.EXE 004A4310.
type ScrollListBoxData struct {
	Capacity                uint16             // 0, 0
	LineHeight              uint16             // 0, 2; nominal row height, compared as a signed word
	KeepInsertedLineVisible uint32             // 1, 4; keep the inserted line visible
	OverwriteWhenFull       uint32             // 2, 8; overwrite when full
	OwnsScrollbar           uint32             // 3, 12; constructor-owned scrollbar
	MultiSelect             uint32             // 4, 16; multiple selection
	RequireSelection        uint32             // 5, 20; selection required
	Items                   *ScrollListBoxItem // 6, 24
	ScrollUpButton          unsafe.Pointer     // 7, 28; up button
	ScrollDownButton        unsafe.Pointer     // 8, 32; down button
	ScrollSlider            unsafe.Pointer     // 9, 36; slider
	ContentHeight           uint32             // 10, 40; total content height
	ItemCount               uint16             // 11, 44; number of populated items
	InsertIndex             uint16             // 11, 46; insertion position
	SelectedIndices         *uint32            // 12, 48; selected indices, terminated by a negative PE32 word
	ViewportHeight          uint16             // 13, 52; viewport height
	ScrollOffset            uint16             // 13, 54; scroll offset
}

func (d *ScrollListBoxData) CWidgetData() unsafe.Pointer {
	return unsafe.Pointer(d)
}

// AllocatedRows returns the current item storage, including unpopulated slots.
// The slice aliases Items and uses Capacity for its length.
func (d *ScrollListBoxData) AllocatedRows() []ScrollListBoxItem {
	if d == nil || d.Items == nil || d.Capacity == 0 {
		return nil
	}
	return unsafe.Slice(d.Items, int(d.Capacity))
}

// SelectionSlots aliases the selection bank's Capacity usable entries.
// Go-owned lists reserve a separate terminator after these slots.
func (d *ScrollListBoxData) SelectionSlots() []uint32 {
	if d == nil || d.SelectedIndices == nil || d.Capacity == 0 {
		return nil
	}
	return unsafe.Slice(d.SelectedIndices, int(d.Capacity))
}

// ReserveScrollListBoxRows grows the row bank without changing its contents or selection.
func ReserveScrollListBoxRows(win *Window, capacity uint16) {
	list := scrollListBoxData(win)
	if list == nil || capacity <= list.Capacity {
		return
	}
	rows, _ := makeGUIData(win.GUI(), list.AllocatedRows(), int(capacity))
	if list.Items != nil {
		alloc.Free(list.Items)
	}
	list.Items = &rows[0]
	if list.MultiSelect != 0 {
		oldSelection := list.SelectionSlots()
		selected, _ := makeGUIData(win.GUI(), oldSelection, int(capacity)+1)
		for i := len(oldSelection); i < len(selected); i++ {
			selected[i] = ^uint32(0)
		}
		if list.SelectedIndices != nil {
			alloc.Free(list.SelectedIndices)
		}
		list.SelectedIndices = &selected[0]
	}
	list.Capacity = capacity
}

// ReflowRows_4A3A70 rebuilds the cumulative row bottoms and content height.
// Stock lists read the row count as a signed word and use the stored height
// byte. Text-only lists use the full count and height.
// GAME.EXE PE32 file offset 0x0A3A70.
func (d *ScrollListBoxData) ReflowRows_4A3A70(textOnly bool) {
	items := d.AllocatedRows()
	rowCount := int(int16(d.ItemCount))
	if textOnly {
		rowCount = int(d.ItemCount)
	}
	var contentHeight uint32
	for row := range min(rowCount, len(items)) {
		contentHeight += items[row].renderedHeight(textOnly) + 1
		items[row].ContentBottom = contentHeight
	}
	d.ContentHeight = contentHeight
}

// RowWrapWidth_4A3ACD deducts the original text and owned-scrollbar padding.
// GAME.EXE PE32 file offset 0x0A3ACD.
func (d *ScrollListBoxData) RowWrapWidth_4A3ACD(windowWidth int) int {
	width := windowWidth - 7
	if d.OwnsScrollbar != 0 {
		width -= 10
	}
	return width
}

type scrollListBoxExt struct {
	selection     int
	textOnly      bool
	minLineHeight int
}

type ScrollListBoxAssets struct {
	LoadImage func(name string) *noxrender.Image
	UpText    string
	DownText  string
}

var scrollListBoxExts = make(map[*Window]*scrollListBoxExt)

// NewScrollListBoxRaw constructs the list window and its owned scroll controls.
// GAME.EXE 004A4310, PE32 file offset 0x0A4310.
func NewScrollListBoxRaw(g *GUI, parent *Window, status StatusFlags, x, y, width, height int, draw *WindowData, options *ScrollListBoxData, assetOptions ...ScrollListBoxAssets) *Window {
	if g == nil || draw == nil || options == nil || !draw.Style.IsScrollListBox() {
		return nil
	}
	minLineHeight := max(int(int16(options.LineHeight)), 1)
	fontHeight := 0
	if render := g.Render(); render != nil {
		fontHeight = render.FontHeight(render.Fonts.AsFont(draw.FontC()))
		if int(int16(options.LineHeight)) < fontHeight {
			options.LineHeight = uint16(fontHeight)
		}
	}
	if options.LineHeight == 0 {
		options.LineHeight = 1
	}
	win := g.NewWindowRaw(parent, status, x, y, width, height, handleListBoxWindowMessage_4A30D0)
	if win == nil {
		return nil
	}
	installListBoxCallbacks_4A3C00(win, options.MultiSelect != 0)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)

	list, _ := newGUIData(g, ScrollListBoxData{})
	*list = *options
	list.Items = nil
	list.SelectedIndices = nil
	if list.Capacity != 0 {
		items, _ := makeGUIData(g, []ScrollListBoxItem(nil), int(list.Capacity))
		list.Items = &items[0]
	}
	list.ContentHeight = 0
	list.ItemCount = 0
	list.InsertIndex = 0
	viewportHeight := height
	if draw.text[0] != 0 {
		// 004A4425 subtracts the caption font height from the viewport.
		viewportHeight -= fontHeight
	}
	list.ViewportHeight = uint16(max(viewportHeight, 0))
	list.ScrollOffset = 0
	if list.MultiSelect != 0 && list.Capacity != 0 {
		// The selection query at 004A3990 exposes a terminated array. Reserve
		// its final word even when every row is selected by 004A37BD.
		selected, _ := makeGUIData(g, []uint32(nil), int(list.Capacity)+1)
		for i := range selected {
			selected[i] = ^uint32(0)
		}
		list.SelectedIndices = &selected[0]
	}
	win.WidgetData = unsafe.Pointer(list)
	scrollListBoxExts[win] = &scrollListBoxExt{selection: -1, minLineHeight: minLineHeight}
	win.AddCleanup(func() { releaseScrollListBoxStorage_4A3153(win) })
	if list.OwnsScrollbar != 0 {
		var assets ScrollListBoxAssets
		if len(assetOptions) != 0 {
			assets = assetOptions[0]
		}
		if !createListBoxScrollbar_4A44BB(g, win, list, width, height, assets) {
			win.Destroy()
			return nil
		}
	}
	return win
}

func scrollListBoxControlDraw(win *Window, style StyleFlags, imageNames [4]string, text string, assets ScrollListBoxAssets) WindowData {
	draw := WindowData{Window: win, Style: style}
	if win.Flags.Has(StatusImage) {
		if assets.LoadImage != nil {
			draw.SetBackgroundImage(assets.LoadImage(imageNames[0]))
			draw.SetHighlightImage(assets.LoadImage(imageNames[1]))
			draw.SetDisabledImage(assets.LoadImage(imageNames[2]))
			draw.SetSelectedImage(assets.LoadImage(imageNames[3]))
		}
		return draw
	}
	draw.SetBackgroundColor(color.Black)
	draw.SetDisabledColor(color.Black)
	draw.SetEnabledColor(noxcolor.RGB5551Color(240, 180, 42))
	if style.IsPushButton() {
		draw.SetHighlightColor(color.White)
		draw.SetSelectedColor(noxcolor.RGB5551Color(255, 255, 128))
		draw.SetTextColor(noxcolor.RGB5551Color(240, 180, 42))
		draw.SetText(text)
	} else {
		draw.SetHighlightColor(color.Black)
		draw.SetSelectedColor(noxcolor.RGB5551Color(240, 180, 42))
	}
	return draw
}

// createListBoxScrollbar_4A44BB builds the two arrows and vertical slider.
// GAME.EXE PE32 file offset 0x0A44BB.
func createListBoxScrollbar_4A44BB(g *GUI, win *Window, list *ScrollListBoxData, width, height int, assets ScrollListBoxAssets) bool {
	titlePadding := scrollListBoxTitleHeight(win)
	buttonHeight := 10
	sliderWidth := 10
	if win.Flags.Has(StatusImage) {
		buttonHeight = 13
		sliderWidth = 9
	}
	childStatus := (win.Flags &^ (StatusHidden | StatusBorder)) | StatusActive | StatusEnabled

	upDraw := scrollListBoxControlDraw(win, StylePushButton,
		[4]string{"DefaultLBUpButton", "DefaultLBUpButtonLit", "DefaultLBUpButtonDis", "DefaultLBUpButtonLit"},
		assets.UpText, assets)
	up := NewButtonRaw(g, win, childStatus, width-10, titlePadding, 10, buttonHeight, &upDraw)
	if up == nil {
		return false
	}
	list.ScrollUpButton = up.C()

	downDraw := scrollListBoxControlDraw(win, StylePushButton,
		[4]string{"DefaultLBDownButton", "DefaultLBDownButtonLit", "DefaultLBDownButtonDis", "DefaultLBDownButtonLit"},
		assets.DownText, assets)
	down := NewButtonRaw(g, win, childStatus, width-10, height-buttonHeight, 10, buttonHeight, &downDraw)
	if down == nil {
		return false
	}
	list.ScrollDownButton = down.C()

	sliderDraw := scrollListBoxControlDraw(win, StyleVertSlider,
		[4]string{"DefaultSliderThumb", "DefaultSliderThumbLit", "DefaultSliderThumbDis", "DefaultSliderThumbLit"},
		"", assets)
	slider := NewSliderRaw(g, win, childStatus, width-sliderWidth, titlePadding+buttonHeight,
		sliderWidth, height-titlePadding-2*buttonHeight,
		&sliderDraw, &SliderData{})
	if slider == nil {
		return false
	}
	// The empty list starts with the thumb at the origin.
	slider.LastChild().SetPos(image.Point{})
	list.ScrollSlider = slider.C()
	return true
}

// resizeListBoxControls_4A31F2 anchors the scroll controls to the right edge
// and sizes the track using the thumb height. GAME.EXE PE32 file offset 0x0A31F2.
func resizeListBoxControls_4A31F2(win *Window, list *ScrollListBoxData, size image.Point) {
	titleHeight := scrollListBoxTitleHeight(win)
	controlsTop := 0
	viewportHeight := size.Y - max(titleHeight-1, 0)
	textOnly := scrollListBoxIsText(win)
	if textOnly {
		// OpenNox text viewports reserve their title padding above the controls.
		controlsTop = titleHeight
		viewportHeight = size.Y - titleHeight
	}

	upHeight, downHeight := 0, 0
	if up := scrollListBoxWindow(list.ScrollUpButton); up != nil {
		upSize := up.Size()
		upHeight = upSize.Y
		up.SetPos(image.Pt(size.X-upSize.X, controlsTop))
	}
	if down := scrollListBoxWindow(list.ScrollDownButton); down != nil {
		downSize := down.Size()
		downHeight = downSize.Y
		bottomY := size.Y - downHeight
		if textOnly {
			bottomY = max(bottomY, controlsTop)
		}
		down.SetPos(image.Pt(size.X-downSize.X, bottomY))
	}
	if slider := scrollListBoxWindow(list.ScrollSlider); slider != nil {
		sliderWidth := slider.Size().X
		trackHeight := size.Y - controlsTop - upHeight - downHeight
		if thumb := slider.LastChild(); thumb != nil && !textOnly {
			trackHeight = size.Y - 2*thumb.Size().Y
		}
		slider.SetPos(image.Pt(size.X-sliderWidth, controlsTop+upHeight))
		slider.SetSize(image.Pt(sliderWidth, max(trackHeight, 0)))
	}
	list.ViewportHeight = uint16(min(max(viewportHeight, 0), int(^uint16(0))))
}

// setListBoxTitle_4A3297 copies the caption at PE32 Window offset 0x6C.
// GAME.EXE PE32 file offset 0x0A3297.
func setListBoxTitle_4A3297(win *Window, source *uint16) {
	caption := &win.DrawData().text
	limit := len(caption) - 1
	length := alloc.StrLenN(source, limit)
	copy(caption[:length], unsafe.Slice(source, length))
	clear(caption[length:limit])
	caption[length] = 0
}

func scrollListBoxData(win *Window) *ScrollListBoxData {
	if win == nil || win.WidgetData == nil {
		return nil
	}
	return (*ScrollListBoxData)(win.WidgetData)
}

// AttachScrollListBoxControls connects sibling controls declared in a WND file.
func AttachScrollListBoxControls(list, up, down, slider *Window) {
	d := scrollListBoxData(list)
	d.ScrollUpButton, d.ScrollDownButton, d.ScrollSlider = up.C(), down.C(), slider.C()
	up.DrawData().Window = list
	down.DrawData().Window = list
	slider.DrawData().Window = list
	reflowScrollListBox_4A3A70(list, false)
}

// SetScrollListBoxTextMode makes a list a read-only text viewport. Call it
// after attaching any scroll controls supplied by the dialog.
func SetScrollListBoxTextMode(list *Window) {
	ext := scrollListBoxExts[list]
	if ext == nil || ext.textOnly {
		return
	}
	ext.textOnly = true
	d := scrollListBoxData(list)
	if titlePadding := scrollListBoxTitleHeight(list); titlePadding > 0 {
		d.ViewportHeight = uint16(min(max(list.Size().Y-titlePadding, 0), int(^uint16(0))))
	}
	for _, ptr := range [...]unsafe.Pointer{d.ScrollUpButton, d.ScrollDownButton, d.ScrollSlider} {
		control := scrollListBoxWindow(ptr)
		if control != nil && control.Parent() != list {
			controlExt := control.ext()
			if controlExt == nil {
				continue
			}
			controlExt.wheelTarget = list
			list.AddCleanup(func() {
				if controlExt.wheelTarget == list {
					controlExt.wheelTarget = nil
				}
			})
		}
	}
	reflowScrollListBox_4A3A70(list, false)
}

func scrollListBoxIsText(win *Window) bool {
	ext := scrollListBoxExts[win]
	return ext != nil && ext.textOnly
}

func AddScrollListBoxLine(win *Window, text string) {
	insertScrollListBoxLine_4A34B8(win, text, -1)
}

// AddScrollListBoxLineColor adds a line using the list box palette. A negative
// index uses the widget's text color.
func AddScrollListBoxLineColor(win *Window, text string, colorIndex int) {
	insertScrollListBoxLine_4A34B8(win, text, colorIndex)
}

// SetScrollListBoxLineColor changes a row's text palette without moving it.
func SetScrollListBoxLineColor(win *Window, row, colorIndex int) {
	if data := scrollListBoxData(win); data != nil {
		if item := listBoxItemAtIndex(data, row); item != nil {
			item.TextColor = scrollListBoxRowColor(win, colorIndex)
		}
	}
}

func scrollListBoxRowColor(win *Window, colorIndex int) uint32 {
	if lookup := win.GUI().listBoxColor; lookup != nil {
		if color, ok := lookup(colorIndex); ok {
			return color
		}
	} else if colorIndex >= 0 && colorIndex < len(scrollListBoxColors) {
		return scrollListBoxColors[colorIndex].Color32()
	}
	return win.DrawData().TextColorVal
}

// ScrollListBoxSelection reads the stored single-selection row. InputCfg
// reads this field directly at GAME.EXE 004C3DAF and 004CC03F.
func ScrollListBoxSelection(win *Window) int {
	if ext := scrollListBoxExts[win]; ext != nil {
		return ext.selection
	}
	return -1
}

func selectedListBoxRow(win *Window, list *ScrollListBoxData) int {
	row := ScrollListBoxSelection(win)
	if row < 0 || row >= int(list.ItemCount) {
		return -1
	}
	return row
}

func scrollListBoxSetSelection(win *Window, ind int) {
	ext := scrollListBoxExts[win]
	if ext == nil {
		ext = &scrollListBoxExt{selection: -1}
		scrollListBoxExts[win] = ext
	}
	ext.selection = ind
}

func scrollListBoxTitleHeight(win *Window) int {
	if win == nil || win.DrawData().text[0] == 0 || win.GUI().Render() == nil {
		return 0
	}
	return win.GUI().Render().FontHeight(win.DrawData().Font()) + 1
}

func scrollListBoxWindow(ptr unsafe.Pointer) *Window {
	return (*Window)(ptr)
}

func scrollListBoxNotifyOwner(win *Window, event WindowEvent) {
	if owner := win.DrawData().Window; owner != nil {
		owner.DispatchWindowMessage(event)
	}
}

func scrollListBoxSelected(d *ScrollListBoxData, win *Window, ind int) bool {
	if d.MultiSelect == 0 {
		return ScrollListBoxSelection(win) == ind
	}
	for _, v := range d.SelectionSlots() {
		if int32(v) < 0 {
			break
		}
		if int(v) == ind {
			return true
		}
	}
	return false
}

func scrollListBoxClearSelection(d *ScrollListBoxData, win *Window) {
	if d.MultiSelect == 0 {
		scrollListBoxSetSelection(win, -1)
		return
	}
	selected := d.SelectionSlots()
	for i := range selected {
		selected[i] = ^uint32(0)
	}
}

func scrollListBoxToggleSelection(d *ScrollListBoxData, win *Window, ind int, multiSelect bool) {
	if !multiSelect {
		if ind == ScrollListBoxSelection(win) && d.RequireSelection == 0 {
			ind = -1
		}
		if ind < 0 && d.RequireSelection != 0 {
			return
		}
		scrollListBoxSetSelection(win, ind)
		return
	}
	if ind < 0 {
		return
	}
	selected := d.SelectionSlots()
	for i, v := range selected {
		if int32(v) < 0 {
			selected[i] = uint32(ind)
			if i+1 < len(selected) {
				selected[i+1] = ^uint32(0)
			}
			return
		}
		if int(v) == ind {
			RemoveListBoxSelectionEntry_4A3090(selected, i)
			return
		}
	}
}

// RemoveListBoxSelectionEntry_4A3090 compacts the remaining selection words.
// The original copies one extra word into the final slot before replacing it
// with the terminator. That slot can be set directly.
// GAME.EXE PE32 file offset 0x0A3090.
func RemoveListBoxSelectionEntry_4A3090(selected []uint32, position int) {
	copy(selected[position:], selected[position+1:])
	selected[len(selected)-1] = ^uint32(0)
}

// scrollListBoxRowAtY_4A2A9E uses the cumulative row bottoms tested by the
// four click paths at 004A2A9E, 004A2B6A, 004A2E75 and 004A2F79. The list's
// input dispatcher supplies the screen Y word even for a released drag.
func scrollListBoxRowAtY_4A2A9E(win *Window, d *ScrollListBoxData, screenY uint16) int {
	rowsTop := int32(win.GlobalPos().Y + scrollListBoxTitleHeight(win))
	scrollOffset := int32(int16(d.ScrollOffset))
	contentY := int32(screenY) - rowsTop + scrollOffset
	lastVisibleY := scrollOffset + int32(int16(d.ViewportHeight))
	items := d.AllocatedRows()
	for row := range min(int(d.ItemCount), len(items)) {
		bottom := int32(items[row].ContentBottom)
		if bottom > contentY {
			return row
		}
		if bottom > lastVisibleY {
			break
		}
	}
	return -1
}

func scrollListBoxSetScroll(win *Window, off int) {
	scrollListBoxSetScrollImpl(win, off, true)
}

func scrollListBoxMaxOffset(d *ScrollListBoxData) int {
	return min(max(int(d.ContentHeight)-int(d.ViewportHeight)+1, 0), int(^uint16(0)))
}

func scrollListBoxSetScrollImpl(win *Window, off int, updateSlider bool) {
	d := scrollListBoxData(win)
	if d == nil {
		return
	}
	scrollListBoxApplyScroll(d, min(max(off, 0), scrollListBoxMaxOffset(d)), updateSlider)
}

func scrollListBoxApplyScroll(d *ScrollListBoxData, off int, updateSlider bool) {
	off = min(off, int(^uint16(0)))
	d.ScrollOffset = uint16(off)
	if !updateSlider {
		return
	}
	if slider := scrollListBoxWindow(d.ScrollSlider); slider != nil {
		sd := (*SliderData)(slider.WidgetData)
		if sd != nil {
			value := int(sd.Max) - off
			if value >= int(sd.Min) {
				slider.DispatchWindowMessage(AsWindowEvent(EventSliderSetValue, uintptr(value), 0))
			}
		}
	}
}

// applyListBoxSliderValue_4A3663 updates the offset and slider range while
// keeping the current thumb position. GAME.EXE PE32 file offset 0x0A3663.
func applyListBoxSliderValue_4A3663(win *Window, list *ScrollListBoxData, reportedValue uintptr) {
	slider := scrollListBoxWindow(list.ScrollSlider)
	state := sliderData(slider)
	if state == nil {
		return
	}
	if scrollListBoxIsText(win) {
		// OpenNox text viewports use the unsigned pixel scroll range.
		scrollListBoxSetScrollImpl(win, int(state.Max)-int(reportedValue), false)
		return
	}

	contentBeyondViewport := int32(list.ContentHeight) - int32(int16(list.ViewportHeight))
	offset := int16(uint16(state.Max) - uint16(reportedValue))
	if limit := contentBeyondViewport + 1; int32(offset) > limit {
		offset = int16(limit)
	}
	list.ScrollOffset = uint16(max(offset, 0))
	UpdateListBoxScroll_4A2D10(list, 0, false)
}

func listBoxScrollOffsetForRowStep(list *ScrollListBoxData, rowDelta, rowCount int32) uint32 {
	items := list.AllocatedRows()
	row := FirstVisibleListRow_4A4800(list) + rowDelta
	row = min(max(row, 0), min(rowCount, int32(len(items)))-1)
	if row <= 0 {
		return 0
	}
	return items[row-1].ContentBottom + 1
}

// UpdateListBoxScroll_4A2D10 refreshes the slider range. When alignViewport
// is set it also aligns the first visible row and positions the thumb.
// GAME.EXE PE32 file offset 0x0A2D10.
func UpdateListBoxScroll_4A2D10(list *ScrollListBoxData, rowDelta int32, alignViewport bool) WindowEventResp {
	if list == nil {
		return nil
	}
	if alignViewport {
		list.ScrollOffset = uint16(listBoxScrollOffsetForRowStep(list, rowDelta, int32(int16(list.ItemCount))))
	}
	slider := scrollListBoxWindow(list.ScrollSlider)
	state := sliderData(slider)
	if state == nil {
		return nil
	}

	// 004A2D6E allows two spare pixels for the thumb to reach the track end.
	maximum := max(int32(list.ContentHeight)-int32(int16(list.ViewportHeight))+3, 0)
	thumbHeight := 10
	if thumb := slider.LastChild(); thumb != nil {
		thumbHeight = thumb.Size().Y
	}
	travel := int32(slider.Size().Y) - int32(thumbHeight)
	textOnly := scrollListBoxIsText(slider.DrawData().Window)
	if textOnly {
		travel = max(travel, 0)
	}
	scale := sliderRangeScale_4B514C(travel, maximum)
	if maximum == 0 && !textOnly {
		// The masked x87 division stores indefinite for 0/0 and signed infinity otherwise.
		scale = math.Float32frombits(0xffc00000)
		if travel != 0 {
			scale = float32(math.Inf(int(travel)))
		}
	}
	state.Max = uint32(maximum)
	state.PixelsPerValueBits = math.Float32bits(scale)
	if !alignViewport {
		return nil
	}
	value := maximum - int32(int16(list.ScrollOffset))
	if textOnly {
		return slider.DispatchWindowMessage(AsWindowEvent(EventSliderSetValue, uintptr(value), 0))
	}
	return slider.DispatchWindowMessage(listBoxSliderAlignment(value))
}

// listBoxSliderAlignment delivers 0x400A using the scale stored by 004A2DAD.
type listBoxSliderAlignment int32

func (v listBoxSliderAlignment) EventCode() int { return EventSliderSetValue }
func (v listBoxSliderAlignment) EventArgsC() (uintptr, uintptr) {
	return uintptr(v), 0
}

// moveListBoxWithArrow_4A3182 handles a click or hold on a registered scroll
// button. GAME.EXE PE32 file offsets 0x0A3182 and 0x0A32BE.
func moveListBoxWithArrow_4A3182(win *Window, list *ScrollListBoxData, button unsafe.Pointer) {
	if button == nil {
		return
	}
	offset, viewport := int32(int16(list.ScrollOffset)), int32(int16(list.ViewportHeight))
	textOnly := scrollListBoxIsText(win)
	if textOnly {
		offset, viewport = int32(list.ScrollOffset), int32(list.ViewportHeight)
	}
	var rowDelta int32
	switch button {
	case list.ScrollUpButton:
		if offset <= 0 {
			return
		}
		rowDelta = -1
	case list.ScrollDownButton:
		if offset+viewport > int32(list.ContentHeight) {
			return
		}
		rowDelta = 1
	default:
		return
	}
	if textOnly {
		start := listBoxScrollOffsetForRowStep(list, rowDelta, int32(list.ItemCount))
		scrollListBoxApplyScroll(list, int(start), true)
		return
	}
	UpdateListBoxScroll_4A2D10(list, rowDelta, true)
}

// FirstVisibleListRow_4A4800 looks for the first bottom past the scroll offset.
// The original loop can also see the first vacant row during a deletion.
// GAME.EXE PE32 file offset 0x0A4800.
func FirstVisibleListRow_4A4800(list *ScrollListBoxData) int32 {
	if list == nil {
		return 0
	}
	items := list.AllocatedRows()
	rowCount := int(int16(list.ItemCount))
	if rowCount <= 0 || rowCount > len(items) {
		return 0
	}
	offset := int32(int16(list.ScrollOffset))
	for row := range min(rowCount+1, len(items)) {
		if int32(items[row].ContentBottom) > offset {
			return int32(row)
		}
	}
	return 0
}

// Move by a rendered line even when a single item wraps across the viewport.
func scrollListBoxScrollText(win *Window, d *ScrollListBoxData, lines int) {
	lineHeight := int(d.LineHeight) + 1
	limit := scrollListBoxMaxOffset(d)/lineHeight + 1
	steps := min(max(lines, -limit), limit)
	scrollListBoxSetScroll(win, int(d.ScrollOffset)+steps*lineHeight)
}

// reflowScrollListBox_4A3A70 rebuilds the cumulative row bottoms. Original row
// edits also align the viewport to a row boundary. PE32 file offset 0x0A3A70.
func reflowScrollListBox_4A3A70(win *Window, alignToRow bool) {
	list := scrollListBoxData(win)
	if list == nil {
		return
	}
	list.ReflowRows_4A3A70(scrollListBoxIsText(win))
	if alignToRow {
		UpdateListBoxScroll_4A2D10(list, 0, true)
		return
	}
	// Text viewports and resizes keep a bounded pixel offset.
	if slider := scrollListBoxWindow(list.ScrollSlider); slider != nil {
		maximum := max(int(list.ContentHeight)-int(list.ViewportHeight)+3, 0)
		slider.DispatchWindowMessage(AsWindowEvent(EventSliderSetRange, 0, uintptr(maximum)))
	}
	scrollListBoxSetScroll(win, int(list.ScrollOffset))
}

// RefreshFontLayout remeasures existing rows after the renderer replaces its fonts.
func (g *GUI) RefreshFontLayout() {
	r := g.Render()
	if r == nil {
		return
	}
	for win, ext := range scrollListBoxExts {
		if win.isNilOrDead() || win.GUI() != g {
			continue
		}
		list := scrollListBoxData(win)
		if list == nil {
			continue
		}
		textOnly := ext.textOnly
		followEnd := textOnly && list.KeepInsertedLineVisible != 0 && int(list.ScrollOffset) >= scrollListBoxMaxOffset(list)
		face := win.DrawData().Font()
		fontHeight := r.FontHeight(face)
		list.LineHeight = uint16(max(ext.minLineHeight, fontHeight, 1))
		wrapWidth := scrollListBoxWrapWidth(win, list, textOnly)
		items := list.AllocatedRows()
		for i := range min(int(list.ItemCount), len(items)) {
			item := &items[i]
			height := fontHeight
			if !win.Flags.Has(StatusOneLine) {
				height = r.GetStringSizeWrappedUTF16(face, item.Text[:], wrapWidth, noxrender.TextPlain).Y
				if textOnly {
					height = max(height, int(list.LineHeight))
				}
			}
			setScrollListBoxItemHeight(item, height, textOnly)
		}
		if list.OwnsScrollbar != 0 {
			resizeListBoxControls_4A31F2(win, list, win.Size())
		} else {
			padding := scrollListBoxTitleHeight(win)
			if !textOnly {
				padding = max(padding-1, 0)
			}
			list.ViewportHeight = uint16(min(max(win.Size().Y-padding, 0), int(^uint16(0))))
		}
		reflowScrollListBox_4A3A70(win, false)
		if followEnd {
			scrollListBoxSetScroll(win, scrollListBoxMaxOffset(list))
		}
	}
}

func scrollListBoxWrapWidth(win *Window, list *ScrollListBoxData, textOnly bool) int {
	width := list.RowWrapWidth_4A3ACD(win.Size().X)
	if textOnly || width < 0 {
		return max(width, 1)
	}
	return width
}

func setScrollListBoxItemHeight(item *ScrollListBoxItem, height int, textOnly bool) {
	if textOnly {
		item.LineHeight = uint32(max(height, 1))
	} else {
		item.LineHeight = item.LineHeight&^0xff | uint32(uint8(height))
	}
}

func insertScrollListBoxLine_4A34B8(win *Window, text string, colorIndex int) bool {
	return insertScrollListBoxRow_4A34B8(win, &text, nil, colorIndex)
}

// insertScrollListBoxRow_4A34B8 handles insertion and append. An original list
// at capacity dispatches 0x401B to itself before appending. Native messages
// supply a UTF-16 pointer, while Go callers can supply a string directly.
// GAME.EXE PE32 file offset 0x0A34B8.
func insertScrollListBoxRow_4A34B8(win *Window, goText *string, source *uint16, colorIndex int) bool {
	list := scrollListBoxData(win)
	items := list.AllocatedRows()
	if len(items) == 0 || int(list.ItemCount) > len(items) {
		return false
	}
	textOnly := scrollListBoxIsText(win)
	var wrappedText string
	var wrappedUnits []uint16
	if textOnly {
		switch {
		case goText != nil:
			wrappedText = strings.TrimSuffix(*goText, "\n")
		case source != nil:
			// Inserting or evicting a row can overwrite a buffer supplied by that row.
			wrappedUnits = slices.Clone(alloc.String16Units(source))
			if last := len(wrappedUnits) - 1; last >= 0 && wrappedUnits[last] == '\n' {
				wrappedUnits = wrappedUnits[:last]
			}
		default:
			wrappedText = " "
		}
	}
	followEnd := textOnly && list.KeepInsertedLineVisible != 0 && int(list.ScrollOffset) >= scrollListBoxMaxOffset(list)
	row := min(int(list.InsertIndex), int(list.ItemCount))
	if int(list.ItemCount) == len(items) {
		if list.OverwriteWhenFull == 0 {
			return false
		}
		windowState := win.ext()
		if textOnly {
			deleteScrollListBoxRow_4A33C1(win, list, 0)
			row = max(row-1, 0)
		} else {
			win.DispatchWindowMessage(AsWindowEvent(EventListTrimFirstRows, 1, 0))
		}
		if win.ext() != windowState || win.isNilOrDead() || scrollListBoxData(win) != list {
			return false
		}
		items = list.AllocatedRows()
		if int(list.ItemCount) >= len(items) {
			return false
		}
		if !textOnly {
			row = int(list.InsertIndex)
		}
		row = min(row, int(list.ItemCount))
	}
	count := int(list.ItemCount)
	copy(items[row+1:count+1], items[row:count])
	list.ItemCount++
	list.InsertIndex = uint16(row + 1)
	item := &items[row]
	if textOnly {
		*item = ScrollListBoxItem{}
		if wrappedUnits != nil {
			copy(item.Text[:len(item.Text)-1], wrappedUnits)
		} else {
			alloc.StrCopyZero16(item.Text[:], wrappedText)
		}
	} else {
		StoreInsertedListBoxText_4A3B43(item, goText, source)
	}
	item.TextColor = scrollListBoxRowColor(win, colorIndex)
	height := int(list.LineHeight)
	if r := win.GUI().Render(); r != nil {
		face := win.DrawData().Font()
		wrapWidth := scrollListBoxWrapWidth(win, list, textOnly)
		switch {
		case win.Flags.Has(StatusOneLine):
			height = r.FontHeight(face)
		case !textOnly:
			// 004A3BB5 measures the stored row, including any truncated WCHAR.
			height = r.GetStringSizeWrappedUTF16(face, item.Text[:], wrapWidth, noxrender.TextPlain).Y
		case wrappedUnits != nil:
			height = max(height, r.GetStringSizeWrappedUTF16(face, wrappedUnits, wrapWidth, noxrender.TextPlain).Y)
		default:
			height = max(height, r.GetStringSizeWrapped(face, wrappedText, wrapWidth).Y)
		}
	}
	setScrollListBoxItemHeight(item, height, textOnly)
	reflowScrollListBox_4A3A70(win, !textOnly)
	if textOnly {
		if followEnd {
			scrollListBoxSetScroll(win, scrollListBoxMaxOffset(list))
		}
		return true
	}
	if list.KeepInsertedLineVisible != 0 {
		for int(item.ContentBottom) >= int(list.ScrollOffset)+int(list.ViewportHeight) {
			previousOffset := list.ScrollOffset
			UpdateListBoxScroll_4A2D10(list, 1, true)
			if previousOffset == list.ScrollOffset {
				break
			}
		}
	}
	shiftListBoxSelectionAfterInsert_4A3619(win, list)
	return true
}

// StoreInsertedListBoxText_4A3B43 writes a space for a null address or copies
// and terminates the UTF-16 row before removing a trailing line feed.
// GAME.EXE PE32 file offset 0x0A3B43.
func StoreInsertedListBoxText_4A3B43(item *ScrollListBoxItem, goText *string, source *uint16) {
	if goText == nil && source == nil {
		item.Text[0], item.Text[1] = ' ', 0
		return
	}
	var length int
	if goText != nil {
		text, _, _ := strings.Cut(*goText, "\x00")
		length = alloc.StrCopyZero16(item.Text[:], text)
		clear(item.Text[length:])
	} else {
		length = replaceListBoxItemText_4A371C(item, source)
	}
	if length == 0 {
		// For an empty buffer, GAME.EXE tests the word immediately
		// preceding the text, which is the high half of ContentBottom.
		if item.ContentBottom>>16 == '\n' {
			item.ContentBottom &= 0xffff
		}
	} else if item.Text[length-1] == '\n' {
		item.Text[length-1] = 0
	}
}

// shiftListBoxSelectionAfterInsert_4A3619 compares against the insertion
// cursor after it has advanced. PE32 file offset 0x0A3619.
func shiftListBoxSelectionAfterInsert_4A3619(win *Window, list *ScrollListBoxData) {
	if list.MultiSelect == 0 {
		if row := ScrollListBoxSelection(win); row > int(list.InsertIndex) {
			scrollListBoxSetSelection(win, row+1)
		}
		return
	}
	selected := list.SelectionSlots()
	for position, row := range selected {
		if int32(row) < 0 {
			break
		}
		if row > uint32(list.InsertIndex) {
			selected[position] = row + 1
		}
	}
}

// trimFirstListBoxRows_4A38D4 compacts the row records and adjusts selection
// before measuring the remaining rows. PE32 file offset 0x0A38D4.
func trimFirstListBoxRows_4A38D4(win *Window, list *ScrollListBoxData, trim int) bool {
	items := list.AllocatedRows()
	count := int(list.ItemCount)
	if trim < 0 || trim > count || count > len(items) {
		return false
	}
	remaining := copy(items[:count], items[trim:count])
	list.ItemCount, list.InsertIndex = uint16(remaining), uint16(remaining)
	if list.MultiSelect == 0 {
		if row := ScrollListBoxSelection(win); row > 0 {
			scrollListBoxSetSelection(win, row-trim)
		}
	} else {
		selected := list.SelectionSlots()
		// 004A3934 removes entries greater than the trim count. Subtracting the
		// count from the remaining entries can produce a negative terminator.
		for position := 0; position < len(selected); {
			row := int(int32(selected[position]))
			if row < 0 {
				break
			}
			if row > trim {
				RemoveListBoxSelectionEntry_4A3090(selected, position)
				continue
			}
			selected[position] = uint32(row - trim)
			position++
		}
	}
	if int16(list.ScrollOffset) > 0 {
		UpdateListBoxScroll_4A2D10(list, -int32(trim), true)
	}
	reflowScrollListBox_4A3A70(win, true)
	clear(items[remaining:count])
	return true
}

// deleteScrollListBoxRow_4A33C1 moves later items into the deleted row and
// updates selection indices before reflow. GAME.EXE PE32 file offset 0x0A33C1.
func deleteScrollListBoxRow_4A33C1(win *Window, list *ScrollListBoxData, row int) {
	items := list.AllocatedRows()
	count := int(list.ItemCount)
	if row < 0 || row >= count || count > len(items) {
		return
	}
	textOnly := scrollListBoxIsText(win)
	if textOnly {
		height := int(items[row].LineHeight) + 1
		top := int(items[row].ContentBottom) - height
		removed := min(max(int(list.ScrollOffset)-top, 0), height)
		list.ScrollOffset -= uint16(removed)
	}
	copy(items[row:count], items[row+1:count])
	list.ItemCount--
	list.InsertIndex = list.ItemCount
	if textOnly {
		items[list.ItemCount] = ScrollListBoxItem{}
	} else {
		// The viewport alignment can still use this row's old bottom.
		items[list.ItemCount].Text[0] = 0
	}
	if list.MultiSelect == 0 {
		selected := ScrollListBoxSelection(win)
		if selected == row {
			scrollListBoxSetSelection(win, -1)
		} else if selected > row {
			scrollListBoxSetSelection(win, selected-1)
		}
	} else if textOnly {
		scrollListBoxClearSelection(list, win)
	} else {
		selected := list.SelectionSlots()
		for position := 0; position < len(selected); {
			selectedRow := int(int32(selected[position]))
			if selectedRow < 0 {
				break
			}
			if selectedRow == row {
				RemoveListBoxSelectionEntry_4A3090(selected, position)
				continue
			}
			if selectedRow > row {
				selected[position]--
			}
			position++
		}
	}
	reflowScrollListBox_4A3A70(win, !textOnly)
}

// clearScrollListBoxRows_4A332F zeros the row storage and selection.
// The original reflow aligns the empty list to offset zero for every flag.
// GAME.EXE PE32 file offset 0x0A332F.
func clearScrollListBoxRows_4A332F(win *Window, list *ScrollListBoxData) {
	clear(list.AllocatedRows())
	list.ItemCount, list.InsertIndex = 0, 0
	scrollListBoxClearSelection(list, win)
	list.ScrollOffset = 0
	reflowScrollListBox_4A3A70(win, !scrollListBoxIsText(win))
}

// releaseScrollListBoxStorage_4A3153 frees the rows, selection array and data
// record in the order used by GAME.EXE's destroy handler. PE32 file offset
// 0x0A3153. The window cleanup also runs when the window is already destroyed.
func releaseScrollListBoxStorage_4A3153(win *Window) {
	delete(scrollListBoxExts, win)
	data := scrollListBoxData(win)
	if data == nil {
		return
	}
	win.WidgetData = nil
	if data.Items != nil {
		alloc.FreePtr(unsafe.Pointer(data.Items))
	}
	if data.SelectedIndices != nil {
		alloc.FreePtr(unsafe.Pointer(data.SelectedIndices))
	}
	alloc.FreePtr(unsafe.Pointer(data))
}

func listBoxItemAtIndex(list *ScrollListBoxData, row int) *ScrollListBoxItem {
	items := list.AllocatedRows()
	if row < 0 || row >= min(int(list.ItemCount), len(items)) {
		return nil
	}
	return &items[row]
}

func selectableListBoxRow(list *ScrollListBoxData, row int) *ScrollListBoxItem {
	item := listBoxItemAtIndex(list, row)
	if item == nil || item.Text[0] == 0 {
		return nil
	}
	return item
}

// replaceListBoxItemText_4A371C stores the original UTF-16 words in the row
// buffer at PE32 item offset 0x04 and returns the copied length.
// GAME.EXE PE32 file offset 0x0A371C.
func replaceListBoxItemText_4A371C(item *ScrollListBoxItem, source *uint16) int {
	length := alloc.StrLenN(source, len(item.Text)-1)
	copy(item.Text[:length], unsafe.Slice(source, length))
	clear(item.Text[length:])
	return length
}

// selectListBoxRow_4A37E3 handles the selection message, including the row
// alignment for single selection. GAME.EXE PE32 file offset 0x0A37E3.
func selectListBoxRow_4A37E3(win *Window, list *ScrollListBoxData, row int) {
	if row < 0 {
		scrollListBoxClearSelection(list, win)
		return
	}
	item := selectableListBoxRow(list, row)
	if item == nil {
		return
	}
	if list.MultiSelect != 0 {
		if selected := list.SelectionSlots(); len(selected) != 0 {
			selected[0] = uint32(row)
			if len(selected) > 1 {
				selected[1] = ^uint32(0)
			}
		}
		return
	}
	scrollListBoxSetSelection(win, row)
	bottom := int32(item.ContentBottom)
	offset := int32(int16(list.ScrollOffset))
	viewport := int32(int16(list.ViewportHeight))
	switch {
	case bottom < offset:
		win.DispatchWindowMessage(AsWindowEvent(EventListScrollToRow, uintptr(row), 0))
	case bottom > offset+viewport:
		list.ScrollOffset = 0
		if row > 0 {
			list.ScrollOffset = uint16(bottom - viewport)
		}
		UpdateListBoxScroll_4A2D10(list, 0, true)
	}
}

// scrollListBoxToRow_4A39C7 positions and aligns the first visible row against
// the content height. GAME.EXE PE32 file offset 0x0A39C7.
func scrollListBoxToRow_4A39C7(list *ScrollListBoxData, row int) {
	items := list.AllocatedRows()
	rowCount := min(int(int16(list.ItemCount)), len(items))
	offset := int32(0)
	if row > 0 && row <= rowCount {
		offset = int32(int16(items[row-1].ContentBottom + 1))
	}
	viewport := int32(int16(list.ViewportHeight))
	content := int32(list.ContentHeight)
	if offset+viewport >= content {
		offset = content - viewport
	}
	list.ScrollOffset = uint16(offset)
	UpdateListBoxScroll_4A2D10(list, 0, true)
}

// setListBoxFocus_4A311C updates the focus bit before notifying the draw owner.
// The owner receives the window's 32-bit ID and the original focus word.
// GAME.EXE PE32 file offset 0x0A311C.
func setListBoxFocus_4A311C(win *Window, focusWord uint32) WindowEventResp {
	win.DrawData().SetStateFlags(0x2, focusWord != 0)
	return notifyControlFocus(win, WindowFocus(focusWord))
}

// handleListBoxWindowMessage_4A30D0 dispatches list and window messages.
// GAME.EXE PE32 file offset 0x0A30D0.
func handleListBoxWindowMessage_4A30D0(win *Window, e WindowEvent) WindowEventResp {
	d := scrollListBoxData(win)
	if d == nil {
		return RawEventResp(0)
	}
	eventArg, eventDetail := e.EventArgsC()
	switch e := e.(type) {
	case WindowDestroy:
		releaseScrollListBoxStorage_4A3153(win)
		return RawEventResp(0)
	case *StaticTextSetText:
		setListBoxTitle_4A3297(win, e.cStr())
		if scrollListBoxIsText(win) {
			resizeListBoxControls_4A31F2(win, d, win.Size())
			reflowScrollListBox_4A3A70(win, false)
		}
		return RawEventResp(0)
	}
	switch e.EventCode() {
	case EventWindowFocus:
		return setListBoxFocus_4A311C(win, uint32(eventArg))
	case EventControlHeld, EventControlActivated:
		moveListBoxWithArrow_4A3182(win, d, windowEventArg1Pointer(e, eventArg))
	case EventWindowResized:
		size := image.Pt(int(int32(eventArg)), int(int32(eventDetail)))
		resizeListBoxControls_4A31F2(win, d, size)
		reflowScrollListBox_4A3A70(win, false)
	case EventSliderChanged:
		applyListBoxSliderValue_4A3663(win, d, eventDetail)
	case EventListAddText:
		textAddress := (*uint16)(windowEventArg1Pointer(e, eventArg))
		if insertScrollListBoxRow_4A34B8(win, nil, textAddress, int(int32(eventDetail))) {
			return RawEventResp(1)
		}
	case EventListDeleteItem:
		deleteScrollListBoxRow_4A33C1(win, d, int(int32(eventArg)))
	case EventListClear:
		clearScrollListBoxRows_4A332F(win, d)
	case EventListSetInsertIndex:
		row := int(int32(eventArg))
		d.InsertIndex = uint16(min(max(row, 0), int(d.ItemCount)))
	case EventListSetSelection:
		selectListBoxRow_4A37E3(win, d, int(int32(eventArg)))
	case EventListGetSelection:
		if d.MultiSelect != 0 {
			return windowPointerResp{address: unsafe.Pointer(d.SelectedIndices)}
		}
		return RawEventResp(uintptr(selectedListBoxRow(win, d)))
	case EventListToggleSelection:
		if d.MultiSelect != 0 {
			row := int(int32(eventArg))
			if row < 0 {
				scrollListBoxClearSelection(d, win)
			} else if selectableListBoxRow(d, row) != nil {
				scrollListBoxToggleSelection(d, win, row, true)
			}
		}
	case EventListGetItemText:
		if item := listBoxItemAtIndex(d, int(int32(eventArg))); item != nil {
			return windowPointerResp{address: unsafe.Pointer(&item.Text[0])}
		}
	case EventListSetItemText:
		if item := listBoxItemAtIndex(d, int(int32(eventDetail))); item != nil {
			replaceListBoxItemText_4A371C(item, (*uint16)(windowEventArg1Pointer(e, eventArg)))
		}
	case EventListSetScrollUpButton:
		d.ScrollUpButton = windowEventArg1Pointer(e, eventArg)
	case EventListSetScrollDownButton:
		d.ScrollDownButton = windowEventArg1Pointer(e, eventArg)
	case EventListSetScrollbar:
		d.ScrollSlider = windowEventArg1Pointer(e, eventArg)
	case EventListTrimFirstRows:
		rows := int(int32(eventArg))
		if scrollListBoxIsText(win) {
			for range min(rows, int(d.ItemCount)) {
				deleteScrollListBoxRow_4A33C1(win, d, 0)
			}
		} else if trimFirstListBoxRows_4A38D4(win, d, rows) {
			return RawEventResp(1)
		}
	case EventListScrollToRow:
		scrollListBoxToRow_4A39C7(d, int(int32(eventArg)))
	}
	return RawEventResp(0)
}

// ScrollListBoxProcPre is the native-width list-box control procedure. It is
// exported so legacy dialog procedures can delegate without interpreting the
// native Window and ScrollListBoxData layouts as PE32 structures.
func ScrollListBoxProcPre(win *Window, e WindowEvent) WindowEventResp {
	return handleListBoxWindowMessage_4A30D0(win, e)
}

// moveSingleListBoxSelection_4A2956 handles the two arrow and wheel directions
// in the original single-selection procedure. PE32 file offset 0x0A2956.
func moveSingleListBoxSelection_4A2956(win *Window, d *ScrollListBoxData, step int) {
	items := d.AllocatedRows()
	rowCount := min(int(d.ItemCount), len(items))
	if rowCount == 0 {
		return
	}
	previous := ScrollListBoxSelection(win)
	row := 0
	if previous >= 0 {
		row = min(max(previous+step, 0), rowCount-1)
	}
	scrollListBoxSetSelection(win, row)
	offset := int32(int16(d.ScrollOffset))
	bottom := int32(items[row].ContentBottom)
	switch {
	case previous < 0:
		UpdateListBoxScroll_4A2D10(d, 0, true)
	case row < previous && bottom < offset:
		UpdateListBoxScroll_4A2D10(d, -1, true)
	case row > previous && bottom > offset+int32(int16(d.ViewportHeight)):
		UpdateListBoxScroll_4A2D10(d, 1, true)
	}
	// 004A2A32 reloads the selection after the scrollbar's value callback.
	scrollListBoxNotifyOwner(win, AsWindowPointerEvent(EventListSelection, win.C(), uintptr(ScrollListBoxSelection(win))))
}

// handleScrollListBoxKey_4A290A shares Tab handling with the multiple-selection
// path at 004A2E0A. The single-selection path also accepts navigation and
// reports the selected row on Return or Space release.
func handleScrollListBoxKey_4A290A(win *Window, d *ScrollListBoxData, key WindowKeyPress, textOnly, multiSelect bool) WindowEventResp {
	if key.Key == keybind.KeyTab || (textOnly && !key.Pressed) {
		return RawEventResp(1)
	}
	if !textOnly && multiSelect {
		return RawEventResp(0)
	}
	switch key.Key {
	case keybind.KeyUp, keybind.KeyDown:
		if key.pressWord() == KeyPressWord || textOnly && key.Pressed {
			step := -1
			if key.Key == keybind.KeyDown {
				step = 1
			}
			if textOnly {
				scrollListBoxScrollText(win, d, step)
			} else {
				moveSingleListBoxSelection_4A2956(win, d, step)
			}
		}
		return RawEventResp(1)
	case keybind.KeyEnter, keybind.KeySpace:
		if key.pressWord() == KeyReleaseWord {
			row := selectedListBoxRow(win, d)
			scrollListBoxNotifyOwner(win, AsWindowPointerEvent(EventListSelection, win.C(), uintptr(row)))
		}
		return RawEventResp(1)
	case keybind.KeyLeft, keybind.KeyRight:
		if !textOnly {
			return RawEventResp(1)
		}
	}
	return RawEventResp(0)
}

func handleScrollListBoxInput(win *Window, d *ScrollListBoxData, e WindowEvent, multiSelect bool) WindowEventResp {
	textOnly := scrollListBoxIsText(win)
	switch e := e.(type) {
	case *WindowMouseState:
		switch e.State {
		case input.NOX_MOUSE_LEFT_DOWN:
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_DRAG_END, input.NOX_MOUSE_LEFT_UP:
			if textOnly {
				return RawEventResp(1)
			}
			row := scrollListBoxRowAtY_4A2A9E(win, d, uint16(e.Pos.Y))
			scrollListBoxToggleSelection(d, win, row, multiSelect)
			if !multiSelect {
				row = ScrollListBoxSelection(win)
			}
			scrollListBoxNotifyOwner(win, AsWindowPointerEvent(EventListSelection, win.C(), uintptr(row)))
			return RawEventResp(1)
		case input.NOX_MOUSE_RIGHT_DRAG_END, input.NOX_MOUSE_RIGHT_UP:
			if textOnly {
				return RawEventResp(0)
			}
			row := scrollListBoxRowAtY_4A2A9E(win, d, uint16(e.Pos.Y))
			scrollListBoxNotifyOwner(win, AsWindowPointerEvent(EventListSecondaryClick, win.C(), uintptr(row)))
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_PRESSED:
			if win.DrawData().Style.Has(StyleMouseTrack) {
				scrollListBoxNotifyOwner(win, AsWindowPointerEvent(EventControlHeld, win.C(), 0))
			}
			return RawEventResp(1)
		case input.NOX_MOUSE_WHEEL_UP, input.NOX_MOUSE_WHEEL_DOWN:
			delta := e.WheelDelta()
			if textOnly {
				scrollListBoxScrollText(win, d, -delta)
				return RawEventResp(1)
			}
			rows := int(d.ItemCount)
			step, steps := -1, delta
			if delta < 0 {
				step, steps = 1, -max(delta, -rows)
			}
			for range min(steps, rows) {
				if !multiSelect {
					moveSingleListBoxSelection_4A2956(win, d, step)
				} else if offset := int32(int16(d.ScrollOffset)); (step < 0 && d.ScrollUpButton != nil && offset > 0) ||
					(step > 0 && d.ScrollDownButton != nil && offset+int32(int16(d.ViewportHeight)) <= int32(d.ContentHeight)) {
					UpdateListBoxScroll_4A2D10(d, int32(step), true)
				}
			}
			return RawEventResp(1)
		}
	case *WindowMouseEnterLeave:
		if e.Event == EventMouseEnter || e.Event == EventMouseLeave {
			return RawEventResp(1)
		}
	case WindowKeyPress:
		return handleScrollListBoxKey_4A290A(win, d, e, textOnly, multiSelect)
	}
	return RawEventResp(0)
}

// ScrollListBoxProc dispatches input using the current list configuration.
func ScrollListBoxProc(win *Window, e WindowEvent) WindowEventResp {
	d := scrollListBoxData(win)
	if d == nil {
		return RawEventResp(0)
	}
	return handleScrollListBoxInput(win, d, e, d.MultiSelect != 0)
}

// ScrollListBoxInput_4A28E0 uses the selected single or multiple input entry.
// GAME.EXE PE32 file offsets 0x0A28E0 and 0x0A2DE0.
func ScrollListBoxInput_4A28E0(win *Window, e WindowEvent, multiSelect bool) WindowEventResp {
	d := scrollListBoxData(win)
	if d == nil {
		return RawEventResp(0)
	}
	return handleScrollListBoxInput(win, d, e, multiSelect)
}

type listBoxDrawMode uint8

const (
	drawListBoxByFlags listBoxDrawMode = iota
	drawListBoxPlain
	drawListBoxImage
)

func listBoxDrawModeForImage(imageBacked bool) listBoxDrawMode {
	if imageBacked {
		return drawListBoxImage
	}
	return drawListBoxPlain
}

func drawScrollListBox(win *Window, draw *WindowData, mode listBoxDrawMode, fullTextHeight bool) int {
	g := win.GUI()
	r := g.Render()
	if r == nil {
		return 1
	}
	d := scrollListBoxData(win)
	if d == nil {
		return 1
	}
	pos := win.GlobalPos()
	w, h := win.Size().X, win.Size().Y
	data := r.Data()
	defer r.SetTextSmooting(false)
	if d.OwnsScrollbar != 0 {
		w -= 10
	}
	if win.Flags.Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	defer g.preserveRenderClip()()
	textOnly := scrollListBoxIsText(win)
	imageBacked := mode == drawListBoxImage || mode == drawListBoxByFlags && win.Flags.Has(StatusImage)
	if imageBacked {
		// 004A4032 selects the background sprite from the enabled state.
		background := draw.BgImageHnd
		if !win.Flags.IsEnabled() {
			background = draw.DisImageHnd
		}
		if img := r.GetBag().AsImage(background); img != nil {
			backgroundPos := pos
			if textOnly {
				backgroundPos = backgroundPos.Add(draw.ImagePoint())
			}
			g.drawSpriteAt(img, backgroundPos)
		}
	}
	top := pos.Y
	face := draw.Font()
	// 004A3CD7 and 004A4058 pass the inline title to the renderer.
	if title := draw.text[:]; title[0] != 0 {
		fontHeight := r.FontHeight(face)
		drawHeight := fontHeight
		if imageBacked && !textOnly {
			// 004A4085 gives the image title an unrestricted text height.
			drawHeight = 0
		}
		data.SetTextColorPacked(draw.TextColorVal)
		titlePos := pos.Add(image.Pt(1, 0))
		r.DrawStringWrappedUTF16(face, title, image.Rectangle{Min: titlePos, Max: titlePos.Add(image.Pt(w, drawHeight))}, noxrender.TextPlain)
		top += fontHeight + 1
		h -= fontHeight + 1
	}
	border := draw.EnColorVal
	if !imageBacked {
		// 004A3D1E applies the focus border only to an enabled plain list.
		background := draw.BgColorVal
		if !win.Flags.IsEnabled() {
			background = draw.DisColorVal
		} else if draw.StateFlags&0x2 != 0 {
			border = draw.HlColorVal
		}
		if setControlPrimitiveColor(r, background) {
			r.DrawRectFilledOpaquePacked(pos.X, top, w, h, background)
		}
	}
	if setControlPrimitiveColor(r, border) {
		r.DrawBorderPacked(pos.X, top, w, h, border)
	}
	// 004A3DA1/004A40F1 clip the rows to fixed content bounds, not
	// to the scrolled row positions. Empty intersections leave the caller
	// state intact, as in 0049F6F0; clip setup does not enable clipping.
	rowArea := image.Rectangle{Min: image.Pt(pos.X, top), Max: image.Pt(pos.X+w, top+h)}
	data.SetRenderClipRect_49F6F0(rowArea.Min, rowArea.Size())
	if !textOnly {
		drawListBoxRows_4A3DCF(win, draw, d, rowArea)
		return 1
	}
	items := d.AllocatedRows()
	for i := range min(int(d.ItemCount), len(items)) {
		item := &items[i]
		end := int(item.ContentBottom)
		lineH := int(item.renderedHeight(fullTextHeight)) + 1
		start := end - lineH
		if end <= int(d.ScrollOffset) || start > int(d.ScrollOffset)+int(d.ViewportHeight) {
			continue
		}
		y := top + start - int(d.ScrollOffset)
		if scrollListBoxSelected(d, win, i) {
			cl := draw.SelectedColor()
			if _, _, _, a := cl.RGBA(); a != 0 {
				r.DrawRectFilledOpaque(pos.X, y, w, lineH, cl)
			}
		}
		r.Data().SetTextColor(noxcolor.RGBA5551(item.TextColor >> 16))
		r.DrawStringWrappedUTF16(face, item.Text[:], image.Rect(pos.X+5, y+2, pos.X+w-2, y+lineH), noxrender.TextPlain)
	}
	return 1
}

// drawListBoxRows_4A3DCF walks the signed PE32 viewport and draws visible rows.
// GAME.EXE PE32 file offsets 0x0A3DCF and 0x0A411F.
func drawListBoxRows_4A3DCF(win *Window, draw *WindowData, list *ScrollListBoxData, area image.Rectangle) {
	if draw.TextColorVal == noxcolor.Transparent32RGBA5551 {
		return
	}
	r := win.GUI().Render()
	data := r.Data()
	face := draw.Font()
	items := list.AllocatedRows()
	offset := int32(int16(list.ScrollOffset))
	lastVisible := offset + int32(int16(list.ViewportHeight))
	rowY := area.Min.Y - int(offset)
	width := area.Dx()
	textWidth := width - 7
	oneLine := win.Flags.Has(StatusOneLine)
	for index := range min(int(int16(list.ItemCount)), len(items)) {
		if index > 0 && int32(items[index-1].ContentBottom) > lastVisible {
			break
		}
		item := &items[index]
		rowHeight := int(item.renderedHeight(false)) + 1
		y := rowY
		rowY += rowHeight
		if int32(item.ContentBottom) < offset {
			continue
		}
		data.SetTextColorPacked(item.TextColor)
		if scrollListBoxSelected(list, win, index) && setControlPrimitiveColor(r, draw.SelColorVal) {
			r.DrawRectFilledOpaquePacked(area.Min.X, y, width, rowHeight, draw.SelColorVal)
		}
		data.SetTextColorPacked(item.TextColor)
		text := item.Text[:]
		if oneLine {
			text = fitListBoxSingleLine_4A3EEF(r, face, text, textWidth)
		}
		textPos := image.Pt(area.Min.X+5, y+2)
		r.DrawStringWrappedUTF16(face, text, image.Rectangle{Min: textPos, Max: textPos.Add(image.Pt(textWidth, rowHeight))}, noxrender.TextPlain)
	}
}

// fitListBoxSingleLine_4A3EEF removes trailing UTF-16 units until the text fits.
// GAME.EXE PE32 file offsets 0x0A3EEF and 0x0A423F.
func fitListBoxSingleLine_4A3EEF(r *noxrender.NoxRender, face font.Face, units []uint16, width int) []uint16 {
	units = units[:alloc.StrLenS(units)]
	for len(units) > 0 {
		if r.GetStringSizeWrappedUTF16(face, units, 0, noxrender.TextPlain).X <= width {
			return units
		}
		units = units[:len(units)-1]
	}
	return nil
}

// ScrollListBoxDraw renders a list box directly using its current image flag.
func ScrollListBoxDraw(win *Window, draw *WindowData) int {
	return drawScrollListBox(win, draw, drawListBoxByFlags, true)
}

// ScrollListBoxDrawLegacy uses the selected PE32 drawing entry and byte-sized
// row heights. GAME.EXE PE32 file offsets 0x0A3C50 and 0x0A3FC0.
func ScrollListBoxDrawLegacy(win *Window, draw *WindowData, imageBacked bool) int {
	return drawScrollListBox(win, draw, listBoxDrawModeForImage(imageBacked), false)
}

// ScrollListBoxInit restores the native-width callbacks on a list box. A few
// legacy screens customize a list box after the WND parser constructs it and
// used to reinstall the original PE32 callbacks at that point.
func ScrollListBoxInit(win *Window) {
	if d := scrollListBoxData(win); d != nil {
		ScrollListBoxInitWithSelectionMode(win, d.MultiSelect != 0)
	}
}

// ScrollListBoxInitWithSelectionMode reinstalls callbacks using the caller's
// options. GAME.EXE 004A3C00 accepts options before the row storage is attached.
func ScrollListBoxInitWithSelectionMode(win *Window, multiSelect bool) {
	if win.isNilOrDead() {
		return
	}
	if scrollListBoxExts[win] == nil {
		scrollListBoxExts[win] = &scrollListBoxExt{selection: -1}
		win.AddCleanup(func() { delete(scrollListBoxExts, win) })
	}
	installListBoxCallbacks_4A3C00(win, multiSelect)
}

// installListBoxCallbacks_4A3C00 enables the scroll-list input and draw paths.
// GAME.EXE PE32 file offset 0x0A3C00.
func installListBoxCallbacks_4A3C00(win *Window, multiSelect bool) {
	mode := listBoxDrawModeForImage(win.Flags.Has(StatusImage))
	win.SetInputProc(func(win *Window, event WindowEvent) WindowEventResp {
		return ScrollListBoxInput_4A28E0(win, event, multiSelect)
	})
	win.SetDraw(func(win *Window, draw *WindowData) int {
		return drawScrollListBox(win, draw, mode, true)
	})
}
