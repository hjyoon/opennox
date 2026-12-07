package gui

import (
	"image"
	"image/color"
	"strings"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// ScrollListBoxItem follows the PE32 record initialized by GAME.EXE 004A4310.
type ScrollListBoxItem struct {
	ContentBottom uint32      // 0, 0; cumulative bottom edge in pixels
	Text          [256]uint16 // 1, 4
	TextColor     uint32      // 129, 516; text color
	LineHeight    uint32      // 130, 520; rendered line height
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
	LineHeight              uint16             // 0, 2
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
	SelectedIndices         *uint32            // 12, 48; selected indices for multiselect
	ViewportHeight          uint16             // 13, 52; viewport height
	ScrollOffset            uint16             // 13, 54; scroll offset
}

func (d *ScrollListBoxData) CWidgetData() unsafe.Pointer {
	return unsafe.Pointer(d)
}

type scrollListBoxExt struct {
	selection int
	textOnly  bool
}

type ScrollListBoxAssets struct {
	LoadImage func(name string) *noxrender.Image
	UpText    string
	DownText  string
}

var scrollListBoxExts = make(map[*Window]*scrollListBoxExt)

// NewScrollListBoxRaw is the native-width replacement for
// nox_gui_newScrollListBox_4A4310. The original constructor and callbacks use
// PE32 byte offsets and pass Window and WindowData pointers through C int.
func NewScrollListBoxRaw(g *GUI, parent *Window, status StatusFlags, px, py, w, h int, draw *WindowData, opts *ScrollListBoxData, assetsArg ...ScrollListBoxAssets) *Window {
	if g == nil || draw == nil || opts == nil || !draw.Style.IsScrollListBox() {
		return nil
	}
	if g.Render() != nil {
		if fh := g.Render().FontHeight(g.Render().Fonts.AsFont(draw.FontC())); int(opts.LineHeight) < fh {
			opts.LineHeight = uint16(fh)
		}
	}
	if opts.LineHeight == 0 {
		opts.LineHeight = 1
	}
	win := g.NewWindowRaw(parent, status, px, py, w, h, scrollListBoxProcPre)
	if win == nil {
		return nil
	}
	win.SetAllFuncs(scrollListBoxProc, scrollListBoxDraw, nil)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)

	d, _ := newGUIData(g, ScrollListBoxData{})
	*d = *opts
	d.Items = nil
	d.SelectedIndices = nil
	if d.Capacity != 0 {
		items, _ := makeGUIData(g, []ScrollListBoxItem(nil), int(d.Capacity))
		d.Items = &items[0]
	}
	d.ContentHeight = 0
	d.ItemCount = 0
	d.InsertIndex = 0
	d.ViewportHeight = uint16(max(h-scrollListBoxTitleHeight(win), 0))
	d.ScrollOffset = 0
	if d.MultiSelect != 0 && d.Capacity != 0 {
		selected, _ := makeGUIData(g, []uint32(nil), int(d.Capacity))
		for i := range selected {
			selected[i] = ^uint32(0)
		}
		d.SelectedIndices = &selected[0]
	}
	win.WidgetData = unsafe.Pointer(d)
	scrollListBoxExts[win] = &scrollListBoxExt{selection: -1}
	win.AddCleanup(func() { releaseScrollListBoxStorage_4A3153(win) })
	if d.OwnsScrollbar != 0 {
		var assets ScrollListBoxAssets
		if len(assetsArg) != 0 {
			assets = assetsArg[0]
		}
		if !scrollListBoxInitControls(g, win, status, w, h, assets) {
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

func scrollListBoxInitControls(g *GUI, win *Window, status StatusFlags, w, h int, assets ScrollListBoxAssets) bool {
	d := scrollListBoxData(win)
	if d == nil {
		return false
	}
	titleH := scrollListBoxTitleHeight(win)
	innerH := h - titleH
	buttonH := 10
	sliderW := 10
	if status.Has(StatusImage) {
		buttonH = 13
		sliderW = 9
	}
	childStatus := (status &^ (StatusHidden | StatusBorder)) | StatusActive | StatusEnabled

	upDraw := scrollListBoxControlDraw(win, StylePushButton,
		[4]string{"DefaultLBUpButton", "DefaultLBUpButtonLit", "DefaultLBUpButtonDis", "DefaultLBUpButtonLit"},
		assets.UpText, assets)
	up := NewButtonRaw(g, win, childStatus, w-10, titleH, 10, buttonH, &upDraw)
	if up == nil {
		return false
	}
	d.ScrollUpButton = unsafe.Pointer(up)

	downDraw := scrollListBoxControlDraw(win, StylePushButton,
		[4]string{"DefaultLBDownButton", "DefaultLBDownButtonLit", "DefaultLBDownButtonDis", "DefaultLBDownButtonLit"},
		assets.DownText, assets)
	down := NewButtonRaw(g, win, childStatus, w-10, titleH+innerH-buttonH, 10, buttonH, &downDraw)
	if down == nil {
		return false
	}
	d.ScrollDownButton = unsafe.Pointer(down)

	sliderDraw := scrollListBoxControlDraw(win, StyleVertSlider,
		[4]string{"DefaultSliderThumb", "DefaultSliderThumbLit", "DefaultSliderThumbDis", "DefaultSliderThumbLit"},
		"", assets)
	slider := NewSliderRaw(g, win, childStatus, w-sliderW, titleH+buttonH, sliderW, innerH-2*buttonH,
		&sliderDraw, &SliderData{})
	if slider == nil {
		return false
	}
	d.ScrollSlider = unsafe.Pointer(slider)
	return true
}

func scrollListBoxLayoutControls(win *Window, size image.Point) {
	d := scrollListBoxData(win)
	if d == nil {
		return
	}
	titleH := scrollListBoxTitleHeight(win)
	innerH := max(size.Y-titleH, 0)

	up := scrollListBoxWindow(d.ScrollUpButton)
	down := scrollListBoxWindow(d.ScrollDownButton)
	slider := scrollListBoxWindow(d.ScrollSlider)
	if up != nil {
		up.SetPos(image.Pt(size.X-up.Size().X, titleH))
	}
	if down != nil {
		down.SetPos(image.Pt(size.X-down.Size().X, titleH+max(innerH-down.Size().Y, 0)))
	}
	if slider != nil {
		upH, downH := 0, 0
		if up != nil {
			upH = up.Size().Y
		}
		if down != nil {
			downH = down.Size().Y
		}
		slider.SetPos(image.Pt(size.X-slider.Size().X, titleH+upH))
		slider.SetSize(image.Pt(slider.Size().X, max(innerH-upH-downH, 0)))
	}
	d.ViewportHeight = uint16(min(max(innerH, 0), int(^uint16(0))))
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
	scrollListBoxReflow(list)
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
	scrollListBoxReflow(list)
}

func scrollListBoxIsText(win *Window) bool {
	ext := scrollListBoxExts[win]
	return ext != nil && ext.textOnly
}

func AddScrollListBoxLine(win *Window, text string) {
	scrollListBoxAddLine(win, text, -1)
}

// AddScrollListBoxLineColor adds a line using the list box palette. A negative
// index uses the widget's text color.
func AddScrollListBoxLineColor(win *Window, text string, colorIndex int) {
	scrollListBoxAddLine(win, text, colorIndex)
}

func scrollListBoxItems(d *ScrollListBoxData) []ScrollListBoxItem {
	if d == nil || d.Items == nil || d.Capacity == 0 {
		return nil
	}
	return unsafe.Slice(d.Items, int(d.Capacity))
}

func scrollListBoxSelection(win *Window) int {
	if ext := scrollListBoxExts[win]; ext != nil {
		return ext.selection
	}
	return -1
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
	if win == nil || win.DrawData().Text() == "" || win.GUI().Render() == nil {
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
		return scrollListBoxSelection(win) == ind
	}
	if d.SelectedIndices == nil {
		return false
	}
	for _, v := range unsafe.Slice(d.SelectedIndices, int(d.Capacity)) {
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
	if d.SelectedIndices != nil {
		selected := unsafe.Slice(d.SelectedIndices, int(d.Capacity))
		for i := range selected {
			selected[i] = ^uint32(0)
		}
	}
}

func scrollListBoxToggleSelection(d *ScrollListBoxData, win *Window, ind int) {
	if d.MultiSelect == 0 {
		if ind == scrollListBoxSelection(win) && d.RequireSelection == 0 {
			ind = -1
		}
		if ind < 0 && d.RequireSelection != 0 {
			return
		}
		scrollListBoxSetSelection(win, ind)
		return
	}
	if d.SelectedIndices == nil || ind < 0 {
		return
	}
	sel := unsafe.Slice(d.SelectedIndices, int(d.Capacity))
	for i, v := range sel {
		if int32(v) < 0 {
			sel[i] = uint32(ind)
			if i+1 < len(sel) {
				sel[i+1] = ^uint32(0)
			}
			return
		}
		if int(v) == ind {
			copy(sel[i:], sel[i+1:])
			sel[len(sel)-1] = ^uint32(0)
			return
		}
	}
}

// scrollListBoxRowAtY_4A2A9E uses the cumulative row bottoms tested by the
// four click paths at 004A2A9E, 004A2B6A, 004A2E75 and 004A2F79. The list's
// input dispatcher supplies the screen Y word even for a released drag.
func scrollListBoxRowAtY_4A2A9E(win *Window, d *ScrollListBoxData, screenY uint16) int {
	rowsTop := int32(win.GlobalPos().Y + scrollListBoxTitleHeight(win))
	scrollOffset := int32(int16(d.ScrollOffset))
	contentY := int32(screenY) - rowsTop + scrollOffset
	lastVisibleY := scrollOffset + int32(int16(d.ViewportHeight))
	items := scrollListBoxItems(d)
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

// scrollListBoxStepRows_4A2D10 makes the new first row begin at the top of
// the viewport. GAME.EXE PE32 file offset 0x0A2D10.
func scrollListBoxStepRows_4A2D10(win *Window, step int) {
	d := scrollListBoxData(win)
	items := scrollListBoxItems(d)
	if len(items) == 0 || d.ItemCount == 0 {
		return
	}
	items = items[:min(int(d.ItemCount), len(items))]
	row := int(FirstVisibleListRow_4A4800(d))
	row = min(max(row+step, 0), len(items)-1)
	offset := 0
	if row > 0 {
		offset = int(items[row-1].ContentBottom) + 1
	}
	scrollListBoxApplyScroll(d, offset, true)
}

// FirstVisibleListRow_4A4800 returns row zero when the stored offset
// reaches the end of the list. GAME.EXE PE32 file offset 0x0A4800.
func FirstVisibleListRow_4A4800(list *ScrollListBoxData) int32 {
	if list == nil {
		return 0
	}
	items := scrollListBoxItems(list)
	rowCount := int(list.ItemCount)
	if rowCount > len(items) {
		return 0
	}
	offset := int32(int16(list.ScrollOffset))
	for row := range rowCount {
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

func scrollListBoxReflow(win *Window) {
	d := scrollListBoxData(win)
	if d == nil {
		return
	}
	items := scrollListBoxItems(d)
	total := 0
	for i := 0; i < int(d.ItemCount); i++ {
		total += int(items[i].LineHeight) + 1
		items[i].ContentBottom = uint32(total)
	}
	d.ContentHeight = uint32(total)
	if slider := scrollListBoxWindow(d.ScrollSlider); slider != nil {
		maxOff := max(total-int(d.ViewportHeight)+3, 0)
		slider.DispatchWindowMessage(AsWindowEvent(EventSliderSetRange, 0, uintptr(maxOff)))
	}
	scrollListBoxSetScroll(win, int(d.ScrollOffset))
}

func scrollListBoxAddLine(win *Window, str string, colorArg int) bool {
	d := scrollListBoxData(win)
	if d == nil || d.Capacity == 0 {
		return false
	}
	textOnly := scrollListBoxIsText(win)
	followEnd := textOnly && d.KeepInsertedLineVisible != 0 && int(d.ScrollOffset) >= scrollListBoxMaxOffset(d)
	items := scrollListBoxItems(d)
	ind := min(int(d.InsertIndex), int(d.ItemCount))
	if textOnly && d.OverwriteWhenFull != 0 && d.ItemCount >= d.Capacity {
		scrollListBoxDelete(win, 0)
		ind = max(ind-1, 0)
	}
	if int(d.ItemCount) >= int(d.Capacity) {
		if d.OverwriteWhenFull == 0 {
			return false
		}
		ind = min(ind, len(items)-1)
		scrollListBoxNotifyOwner(win, AsWindowEvent(EventListTrimFirstRows, 1, 0))
		copy(items[ind+1:], items[ind:len(items)-1])
	} else {
		copy(items[ind+1:int(d.ItemCount)+1], items[ind:int(d.ItemCount)])
		d.ItemCount++
	}
	d.InsertIndex = uint16(min(ind+1, int(d.ItemCount)))
	item := &items[ind]
	*item = ScrollListBoxItem{}
	str = strings.TrimSuffix(str, "\n")
	alloc.StrCopyZero16(item.Text[:], str)
	item.TextColor = win.DrawData().TextColorVal
	if colorArg >= 0 && colorArg < len(scrollListBoxColors) {
		item.TextColor = scrollListBoxColors[colorArg].Color32()
	}
	height := int(d.LineHeight)
	if r := win.GUI().Render(); r != nil {
		wrapWidth := win.Size().X - 7
		if d.OwnsScrollbar != 0 {
			wrapWidth -= 10
		}
		if win.Flags.Has(StatusOneLine) {
			height = r.FontHeight(win.DrawData().Font())
		} else if sz := r.GetStringSizeWrapped(win.DrawData().Font(), str, max(wrapWidth, 1)); sz.Y > height {
			height = sz.Y
		}
	}
	item.LineHeight = uint32(max(height, 1))
	scrollListBoxReflow(win)
	if textOnly {
		if followEnd {
			scrollListBoxSetScroll(win, scrollListBoxMaxOffset(d))
		}
		return true
	}
	if d.KeepInsertedLineVisible != 0 {
		for int(item.ContentBottom) >= int(d.ScrollOffset)+int(d.ViewportHeight) {
			old := d.ScrollOffset
			scrollListBoxStepRows_4A2D10(win, 1)
			if old == d.ScrollOffset {
				break
			}
		}
	}
	return true
}

func scrollListBoxDelete(win *Window, ind int) bool {
	d := scrollListBoxData(win)
	if d == nil || ind < 0 || ind >= int(d.ItemCount) {
		return false
	}
	items := scrollListBoxItems(d)
	if scrollListBoxIsText(win) {
		height := int(items[ind].LineHeight) + 1
		start := int(items[ind].ContentBottom) - height
		removed := min(max(int(d.ScrollOffset)-start, 0), height)
		d.ScrollOffset -= uint16(removed)
	}
	copy(items[ind:], items[ind+1:int(d.ItemCount)])
	d.ItemCount--
	d.InsertIndex = d.ItemCount
	items[d.ItemCount] = ScrollListBoxItem{}
	if d.MultiSelect == 0 {
		sel := scrollListBoxSelection(win)
		if sel == ind {
			scrollListBoxSetSelection(win, -1)
		} else if sel > ind {
			scrollListBoxSetSelection(win, sel-1)
		}
	} else {
		scrollListBoxClearSelection(d, win)
	}
	scrollListBoxReflow(win)
	return true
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

func selectableListBoxRow(list *ScrollListBoxData, row int) *ScrollListBoxItem {
	items := scrollListBoxItems(list)
	if row < 0 || row >= min(int(list.ItemCount), len(items)) || items[row].Text[0] == 0 {
		return nil
	}
	return &items[row]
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
		if list.SelectedIndices != nil {
			selected := unsafe.Slice(list.SelectedIndices, list.Capacity)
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
		scrollListBoxStepRows_4A2D10(win, 0)
	}
}

// scrollListBoxToRow_4A39C7 positions and aligns the first visible row against
// the content height. GAME.EXE PE32 file offset 0x0A39C7.
func scrollListBoxToRow_4A39C7(win *Window, list *ScrollListBoxData, row int) {
	items := scrollListBoxItems(list)
	rowCount := min(int(list.ItemCount), len(items))
	if rowCount == 0 {
		scrollListBoxSetScroll(win, 0)
		return
	}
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
	scrollListBoxStepRows_4A2D10(win, 0)
}

func scrollListBoxProcPre(win *Window, e WindowEvent) WindowEventResp {
	d := scrollListBoxData(win)
	if d == nil {
		return RawEventResp(0)
	}
	eventArg, eventDetail := e.EventArgsC()
	switch e := e.(type) {
	case WindowDestroy:
		releaseScrollListBoxStorage_4A3153(win)
		return RawEventResp(0)
	case WindowFocus:
		win.DrawData().SetStateFlags(0x2, bool(e))
		scrollListBoxNotifyOwner(win, AsWindowEvent(EventControlFocusChanged, eventArg, uintptr(win.ID())))
		return RawEventResp(1)
	case *StaticTextSetText:
		win.DrawData().SetText(e.Str)
		scrollListBoxLayoutControls(win, win.Size())
		scrollListBoxReflow(win)
		return RawEventResp(0)
	}
	switch e.EventCode() {
	case EventControlHeld, EventControlActivated:
		ptr := windowEventArg1Pointer(e, eventArg)
		if ptr != nil && ptr == d.ScrollUpButton && d.ScrollOffset > 0 {
			scrollListBoxStepRows_4A2D10(win, -1)
		} else if ptr != nil && ptr == d.ScrollDownButton && int(d.ScrollOffset)+int(d.ViewportHeight) <= int(d.ContentHeight) {
			scrollListBoxStepRows_4A2D10(win, 1)
		}
	case 0x4004:
		scrollListBoxLayoutControls(win, image.Pt(int(eventArg), int(eventDetail)))
		scrollListBoxReflow(win)
	case EventSliderChanged:
		if slider := scrollListBoxWindow(d.ScrollSlider); slider != nil {
			if sd := (*SliderData)(slider.WidgetData); sd != nil {
				// The slider has already positioned its thumb. The original
				// 4A30D0 path updates only the list offset here; feeding the
				// clamped offset back into the slider makes the thumb jump away
				// from either endpoint because its range intentionally includes
				// a two-pixel overscroll allowance.
				scrollListBoxSetScrollImpl(win, int(sd.Max)-int(eventDetail), false)
			}
		}
	case EventListAddText:
		if scrollListBoxAddLine(win, alloc.GoString16((*uint16)(windowEventArg1Pointer(e, eventArg))), int(eventDetail)) {
			return RawEventResp(1)
		}
	case EventListDeleteItem:
		scrollListBoxDelete(win, int(eventArg))
	case EventListClear:
		items := scrollListBoxItems(d)
		for i := range items {
			items[i] = ScrollListBoxItem{}
		}
		if eventArg != 1 {
			d.ScrollOffset = 0
		}
		d.ContentHeight, d.ItemCount, d.InsertIndex = 0, 0, 0
		scrollListBoxClearSelection(d, win)
		scrollListBoxReflow(win)
	case EventListSetInsertIndex:
		if int(eventArg) < 0 {
			d.InsertIndex = 0
		} else {
			d.InsertIndex = uint16(min(int(eventArg), int(d.ItemCount)))
		}
	case EventListSetSelection:
		selectListBoxRow_4A37E3(win, d, int(int32(eventArg)))
	case EventListGetSelection:
		if d.MultiSelect != 0 {
			return RawEventResp(uintptr(unsafe.Pointer(d.SelectedIndices)))
		}
		return RawEventResp(uintptr(scrollListBoxSelection(win)))
	case EventListToggleSelection:
		if d.MultiSelect != 0 {
			row := int(int32(eventArg))
			if row < 0 {
				scrollListBoxClearSelection(d, win)
			} else if selectableListBoxRow(d, row) != nil {
				scrollListBoxToggleSelection(d, win, row)
			}
		}
	case EventListGetItemText:
		ind := int(eventArg)
		if ind >= 0 && ind < int(d.ItemCount) {
			return RawEventResp(uintptr(unsafe.Pointer(&scrollListBoxItems(d)[ind].Text[0])))
		}
	case EventListSetItemText:
		ind := int(eventDetail)
		if ind >= 0 && ind < int(d.ItemCount) {
			alloc.StrCopyZero16(scrollListBoxItems(d)[ind].Text[:], alloc.GoString16((*uint16)(windowEventArg1Pointer(e, eventArg))))
		}
	case EventListSetScrollUpButton:
		d.ScrollUpButton = windowEventArg1Pointer(e, eventArg)
	case EventListSetScrollDownButton:
		d.ScrollDownButton = windowEventArg1Pointer(e, eventArg)
	case EventListSetScrollbar:
		d.ScrollSlider = windowEventArg1Pointer(e, eventArg)
		scrollListBoxReflow(win)
	case EventListTrimFirstRows:
		ind := min(int(eventArg), int(d.ItemCount))
		for ind > 0 {
			scrollListBoxDelete(win, 0)
			ind--
		}
	case EventListScrollToRow:
		scrollListBoxToRow_4A39C7(win, d, int(int32(eventArg)))
	}
	return RawEventResp(0)
}

// ScrollListBoxProcPre is the native-width list-box control procedure. It is
// exported so legacy dialog procedures can delegate without interpreting the
// native Window and ScrollListBoxData layouts as PE32 structures.
func ScrollListBoxProcPre(win *Window, e WindowEvent) WindowEventResp {
	return scrollListBoxProcPre(win, e)
}

// moveSingleListBoxSelection_4A2956 handles the two arrow and wheel directions
// in the original single-selection procedure. PE32 file offset 0x0A2956.
func moveSingleListBoxSelection_4A2956(win *Window, d *ScrollListBoxData, step int) {
	items := scrollListBoxItems(d)
	rowCount := min(int(d.ItemCount), len(items))
	if rowCount == 0 {
		return
	}
	previous := scrollListBoxSelection(win)
	row := 0
	if previous >= 0 {
		row = min(max(previous+step, 0), rowCount-1)
	}
	scrollListBoxSetSelection(win, row)
	offset := int32(int16(d.ScrollOffset))
	bottom := int32(items[row].ContentBottom)
	switch {
	case previous < 0:
		scrollListBoxStepRows_4A2D10(win, 0)
	case row < previous && bottom < offset:
		scrollListBoxStepRows_4A2D10(win, -1)
	case row > previous && bottom > offset+int32(int16(d.ViewportHeight)):
		scrollListBoxStepRows_4A2D10(win, 1)
	}
	scrollListBoxNotifyOwner(win, AsWindowPointerEvent(EventListSelection, win.C(), uintptr(row)))
}

// handleScrollListBoxKey_4A290A shares Tab handling with the multiple-selection
// path at 004A2E0A. The single-selection path also accepts navigation and
// reports the selected row on Return or Space release.
func handleScrollListBoxKey_4A290A(win *Window, d *ScrollListBoxData, key WindowKeyPress, textOnly bool) WindowEventResp {
	if key.Key == keybind.KeyTab || (textOnly && !key.Pressed) {
		return RawEventResp(1)
	}
	if !textOnly && d.MultiSelect != 0 {
		return RawEventResp(0)
	}
	switch key.Key {
	case keybind.KeyUp, keybind.KeyDown:
		if key.Pressed {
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
		if !key.Pressed {
			row := scrollListBoxSelection(win)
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

func scrollListBoxProc(win *Window, e WindowEvent) WindowEventResp {
	d := scrollListBoxData(win)
	if d == nil {
		return RawEventResp(0)
	}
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
			scrollListBoxToggleSelection(d, win, row)
			if d.MultiSelect == 0 {
				row = scrollListBoxSelection(win)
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
				if d.MultiSelect == 0 {
					moveSingleListBoxSelection_4A2956(win, d, step)
				} else if offset := int32(int16(d.ScrollOffset)); (step < 0 && d.ScrollUpButton != nil && offset > 0) ||
					(step > 0 && d.ScrollDownButton != nil && offset+int32(int16(d.ViewportHeight)) <= int32(d.ContentHeight)) {
					scrollListBoxStepRows_4A2D10(win, step)
				}
			}
			return RawEventResp(1)
		}
	case *WindowMouseEnterLeave:
		if e.Event == EventMouseEnter || e.Event == EventMouseLeave {
			return RawEventResp(1)
		}
	case WindowKeyPress:
		return handleScrollListBoxKey_4A290A(win, d, e, textOnly)
	}
	return RawEventResp(0)
}

// ScrollListBoxProc is the native-width list-box input procedure.
func ScrollListBoxProc(win *Window, e WindowEvent) WindowEventResp {
	return scrollListBoxProc(win, e)
}

func scrollListBoxDraw(win *Window, draw *WindowData) int {
	r := win.GUI().Render()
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
	clip, clip2, enabled := data.ImageClipBounds(), data.PrimitiveClipBounds(), data.Clip()
	defer func() {
		data.SetClip(enabled)
		data.SetImageClipBounds(clip)
		data.SetPrimitiveClipBounds(clip2)
	}()
	if d.OwnsScrollbar != 0 {
		w -= 10
	}
	if win.Flags.Has(StatusSmoothText) {
		r.SetTextSmooting(true)
		defer r.SetTextSmooting(false)
	}
	if win.Flags.Has(StatusImage) {
		img := draw.BackgroundImage()
		if !win.Flags.IsEnabled() {
			img = draw.DisabledImage()
		}
		if img != nil {
			r.DrawImage16(img, pos.Add(draw.ImagePoint()))
		}
	}
	top := pos.Y
	font := draw.Font()
	if title := draw.Text(); title != "" {
		data.SetTextColor(draw.TextColor())
		r.DrawStringWrapped(font, title, image.Rect(pos.X+1, top, pos.X+w+1, top+r.FontHeight(font)))
		titleH := r.FontHeight(font) + 1
		top += titleH
		h -= titleH
	}
	if !win.Flags.Has(StatusImage) {
		bg := draw.BackgroundColor()
		if !win.Flags.IsEnabled() {
			bg = draw.DisabledColor()
		}
		if _, _, _, a := bg.RGBA(); a != 0 {
			r.DrawRectFilledOpaque(pos.X, top, w, h, bg)
		}
	}
	border := draw.EnabledColor()
	if draw.StateFlags&0x2 != 0 {
		border = draw.HighlightColor()
	}
	if _, _, _, a := border.RGBA(); a != 0 {
		r.DrawBorder(pos.X, top, w, h, border)
	}
	// 004A3DA1/004A40F1 clip the rows to fixed content bounds, not
	// to the scrolled row positions. Empty intersections leave the caller
	// state intact, as in 0049F6F0; clip setup does not enable clipping.
	content := (image.Rectangle{Min: image.Pt(pos.X, top), Max: image.Pt(pos.X+w, top+h)}).Intersect(data.RenderBounds())
	if !content.Empty() {
		data.SetImageClipBounds(content)
		data.SetPrimitiveClipBounds(image.Rectangle{Min: content.Min, Max: content.Max.Sub(image.Pt(1, 1))})
	}
	items := scrollListBoxItems(d)
	for i := 0; i < int(d.ItemCount); i++ {
		item := &items[i]
		end := int(item.ContentBottom)
		lineH := int(item.LineHeight) + 1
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
		text := alloc.GoString16(&item.Text[0])
		r.DrawStringWrapped(font, text, image.Rect(pos.X+5, y+2, pos.X+w-2, y+lineH))
	}
	return 1
}

// ScrollListBoxDraw is the native-width list-box renderer.
func ScrollListBoxDraw(win *Window, draw *WindowData) int {
	return scrollListBoxDraw(win, draw)
}

// ScrollListBoxInit restores the native-width callbacks on a list box. A few
// legacy screens customize a list box after the WND parser constructs it and
// used to reinstall the original PE32 callbacks at that point.
func ScrollListBoxInit(win *Window) {
	if scrollListBoxData(win) == nil {
		return
	}
	if scrollListBoxExts[win] == nil {
		scrollListBoxExts[win] = &scrollListBoxExt{selection: -1}
	}
	win.SetInputProc(scrollListBoxProc)
	win.SetDraw(scrollListBoxDraw)
}
