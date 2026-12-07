package gui

import (
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// SliderData records the PE32 offsets used by GAME.EXE 004B4EE0.
type SliderData struct {
	Min                uint32 // 0x00
	Max                uint32 // 0x04
	PixelsPerValueBits uint32 // 0x08, IEEE-754 float32
	Value              uint32 // 0x0C
}

func (d *SliderData) CWidgetData() unsafe.Pointer {
	return unsafe.Pointer(d)
}

// NewSliderRaw constructs a slider at GAME.EXE 004B4EE0, PE32 file offset
// 0x0B4EE0, using native-width window and draw data handles.
func NewSliderRaw(g *GUI, parent *Window, status StatusFlags, x, y, width, height int, draw *WindowData, options *SliderData) *Window {
	if g == nil || draw == nil || options == nil || (!draw.Style.IsVertSlider() && !draw.Style.IsHorizSlider()) {
		return nil
	}
	win := g.NewWindowRaw(parent, status|StatusTabStop, x, y, width, height, sliderProcPre)
	if win == nil {
		return nil
	}
	win.SetAllFuncs(sliderInput, sliderDraw, nil)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)
	if CreateSliderThumb_4B5640(win, win.GetFlags(), draw) == nil {
		win.Destroy()
		return nil
	}
	state, release := newGUIData(g, SliderData{})
	*state = *options
	if state.Max == state.Min {
		state.Max = state.Min + 1
	}
	if int32(state.Value) < int32(state.Min) || int32(state.Value) > int32(state.Max) {
		state.Value = state.Min
	}
	win.WidgetData = unsafe.Pointer(state)
	win.AddCleanup(func() {
		if win.WidgetData == unsafe.Pointer(state) {
			win.WidgetData = nil
			release()
		}
	})
	sliderRecalculate(win)
	return win
}

// CreateSliderThumb_4B5640 initializes the child button with the track colors
// or sprites specified by GAME.EXE. PE32 file offset 0x0B5640.
func CreateSliderThumb_4B5640(slider *Window, status StatusFlags, track *WindowData) *Window {
	if slider == nil || track == nil {
		return nil
	}
	draw := WindowData{Window: slider, Style: StylePushButton, TextColorVal: track.TextColorVal}
	if status.Has(StatusImage) {
		draw.BgImageHnd = track.BgImageHnd
		draw.EnImageHnd = track.EnImageHnd
		draw.DisImageHnd = track.DisImageHnd
		draw.SelImageHnd = track.SelImageHnd
		draw.HlImageHnd = track.HlImageHnd
	} else {
		draw.BgColorVal = track.EnColorVal
		draw.EnColorVal = track.BgColorVal
		draw.SelColorVal = track.SelColorVal
	}
	thumbStatus := status&^StatusHidden | StatusEnabled | StatusDraggable
	size := slider.Size()
	width, height := size.X, 10
	if track.Style.IsHorizSlider() {
		width, height = 10, size.Y
	}
	return NewButtonRaw(slider.GUI(), slider, thumbStatus, 0, 0, width, height, &draw)
}

func sliderData(win *Window) *SliderData {
	if win == nil || win.WidgetData == nil {
		return nil
	}
	return (*SliderData)(win.WidgetData)
}

func sliderVertical(win *Window) bool {
	if win == nil {
		return false
	}
	style := win.DrawData().Style
	return style.IsVertSlider() && !style.IsHorizSlider()
}

func sliderDrawsImageTrack(win *Window) bool {
	// GAME.EXE 004B5620 leaves the track blank so the child alone draws the thumb.
	return win != nil && win.Flags.Has(StatusImage) && !sliderVertical(win)
}

func sliderTrackLength(win *Window) int {
	if win == nil {
		return 0
	}
	thumbSize := image.Pt(10, 10)
	if thumb := win.LastChild(); thumb != nil {
		thumbSize = thumb.Size()
	}
	if sliderVertical(win) {
		return max(win.Size().Y-thumbSize.Y, 0)
	}
	return max(win.Size().X-thumbSize.X, 0)
}

func sliderUpdateScale(win *Window, d *SliderData) {
	step := float32(0)
	if d.Max != d.Min {
		step = float32(sliderTrackLength(win)) / float32(d.Max-d.Min)
	}
	d.PixelsPerValueBits = math.Float32bits(step)
}

func sliderRecalculate(win *Window) {
	d := sliderData(win)
	if d == nil {
		return
	}
	if int32(d.Max) < int32(d.Min) {
		d.Max = d.Min
	}
	d.Value = uint32(min(max(int32(d.Value), int32(d.Min)), int32(d.Max)))
	sliderUpdateScale(win, d)
	sliderPositionThumb(win)
}

func sliderUsesLiveThumbTravel(win *Window) bool {
	// The scroll list and resized thumbs use their current movement area.
	if owner := win.DrawData().Window; owner != nil && owner.DrawData().Style.IsScrollListBox() {
		return true
	}
	if thumb := win.LastChild(); thumb != nil {
		if sliderVertical(win) {
			return thumb.Size().Y != 10
		}
		return thumb.Size().X != 10
	}
	return false
}

// SetSliderValue_4B5167 accepts the signed range and positions the thumb
// using the stored scale. GAME.EXE PE32 file offsets 0x0B5167 and 0x0B54B8.
func SetSliderValue_4B5167(win *Window, vertical, liveThumbTravel bool, value int32) {
	state := sliderData(win)
	if state == nil || value < int32(state.Min) || value > int32(state.Max) {
		return
	}
	state.Value = uint32(value)
	if liveThumbTravel {
		sliderUpdateScale(win, state)
		sliderPositionThumb(win)
		return
	}
	if vertical {
		value = int32(state.Max) - value
	}
	offset := sliderScaledThumbOffset_4B49DD(value, math.Float32frombits(state.PixelsPerValueBits))
	setSliderThumbAxisOffset(win, vertical, offset)
}

// SetSliderRange_4B5124 resets the value to the minimum and stores the new
// pixels-per-value ratio. GAME.EXE PE32 file offsets 0x0B5124 and 0x0B546C.
func SetSliderRange_4B5124(win *Window, vertical, liveThumbTravel bool, minimum, maximum int32) {
	state := sliderData(win)
	if state == nil {
		return
	}
	state.Min, state.Max, state.Value = uint32(minimum), uint32(maximum), uint32(minimum)
	if liveThumbTravel {
		sliderRecalculate(win)
		return
	}
	travel := int32(win.Size().X) - 10
	if vertical {
		travel = int32(win.Size().Y) - 10
	}
	valueRange := maximum - minimum
	scale := sliderRangeScale_4B514C(travel, valueRange)
	state.PixelsPerValueBits = math.Float32bits(scale)
	var offset int32
	if vertical {
		offset = sliderScaledThumbOffset_4B49DD(valueRange, scale)
	}
	setSliderThumbAxisOffset(win, vertical, offset)
}

func sliderRangeScale_4B514C(travel, valueRange int32) float32 {
	if valueRange == 0 {
		return 0
	}
	distance, span := float64(travel), float64(valueRange)
	scale := float32(distance / span)
	// The FSTPS at 004B5150 and 004B5496 rounds toward zero.
	if math.FMA(math.Abs(float64(scale)), math.Abs(span), -math.Abs(distance)) > 0 {
		scale = math.Nextafter32(scale, 0)
	}
	return scale
}

func setSliderThumbAxisOffset(win *Window, vertical bool, offset int32) {
	thumb := win.LastChild()
	if thumb == nil {
		return
	}
	x, y := offset, int32(0)
	if vertical {
		x, y = 0, offset
	}
	// GAME.EXE 0046A9B0 adds the size in PE32 words before fixing the bounds.
	size := thumb.Size()
	thumb.SetOffs(image.Pt(int(x), int(y)))
	thumb.SetEnd(image.Pt(int(x+int32(size.X)), int(y+int32(size.Y))))
	thumb.fixCoords()
}

func sliderPositionThumb(win *Window) {
	d := sliderData(win)
	if d == nil {
		return
	}
	thumb := win.LastChild()
	if thumb == nil {
		return
	}
	step := math.Float32frombits(d.PixelsPerValueBits)
	if sliderVertical(win) {
		y := int(math.Round(float64(float32(d.Max-d.Value) * step)))
		thumb.SetPos(image.Pt(0, min(max(y, 0), sliderTrackLength(win))))
	} else {
		x := int(math.Round(float64(float32(d.Value-d.Min) * step)))
		thumb.SetPos(image.Pt(min(max(x, 0), sliderTrackLength(win)), 0))
	}
}

func notifySliderOwner(win *Window, event WindowEvent) {
	win.DrawData().Window.DispatchWindowMessage(event)
}

func sliderSetValue(win *Window, value uint32, notify bool) {
	d := sliderData(win)
	if d == nil {
		return
	}
	if int32(d.Max) < int32(d.Min) {
		d.Max = d.Min
	}
	d.Value = uint32(min(max(int32(value), int32(d.Min)), int32(d.Max)))
	sliderUpdateScale(win, d)
	sliderPositionThumb(win)
	if notify {
		notifySliderOwner(win, AsWindowPointerEvent(EventSliderChanged, win.C(), uintptr(d.Value)))
	}
}

func sliderValueAt(win *Window, pos image.Point) uint32 {
	d := sliderData(win)
	if d == nil {
		return 0
	}
	thumbSize := image.Pt(10, 10)
	if thumb := win.LastChild(); thumb != nil {
		thumbSize = thumb.Size()
	}
	global := win.GlobalPos()
	coord := pos.X - global.X - thumbSize.X/2
	if sliderVertical(win) {
		coord = pos.Y - global.Y - thumbSize.Y/2
	}
	return sliderValueForOffset(win, coord)
}

func sliderValueForOffset(win *Window, offset int) uint32 {
	d := sliderData(win)
	if d == nil {
		return 0
	}
	track := sliderTrackLength(win)
	if track <= 0 || int32(d.Max) <= int32(d.Min) {
		return d.Min
	}
	offset = min(max(offset, 0), track)
	rng := uint64(d.Max - d.Min)
	delta := uint32((uint64(offset)*rng + uint64(track)/2) / uint64(track))
	if sliderVertical(win) {
		return d.Max - delta
	}
	return d.Min + delta
}

func sliderValueFromThumb(win *Window) uint32 {
	thumb := win.LastChild()
	if thumb == nil {
		if d := sliderData(win); d != nil {
			return d.Value
		}
		return 0
	}
	offset := thumb.Offs().X
	if sliderVertical(win) {
		offset = thumb.Offs().Y
	}
	return sliderValueForOffset(win, offset)
}

func sliderEventFromThumb(win *Window, ptr uintptr) bool {
	thumb := win.LastChild()
	return thumb != nil && ptr == uintptr(thumb.C())
}

func sliderProcPre(win *Window, e WindowEvent) WindowEventResp {
	d := sliderData(win)
	if d == nil {
		return RawEventResp(0)
	}
	eventArg, eventDetail := e.EventArgsC()
	switch e.(type) {
	case WindowDestroy:
		alloc.FreePtr(win.WidgetData)
		win.WidgetData = nil
		return RawEventResp(0)
	}
	switch e.EventCode() {
	case EventWindowFocus:
		return HandleSliderFocus_4B5038(win, uint32(eventArg))
	case EventControlHeld:
		value := sliderValueFromThumb(win)
		if !sliderEventFromThumb(win, eventArg) {
			sx := uint16(eventDetail)
			sy := uint16(eventDetail >> 16)
			value = sliderValueAt(win, image.Pt(int(sx), int(sy)))
		}
		sliderSetValue(win, value, true)
	case EventControlActivated:
		if sliderEventFromThumb(win, eventArg) {
			sliderSetValue(win, sliderValueFromThumb(win), false)
		}
		if sliderVertical(win) {
			notifySliderOwner(win, AsWindowPointerEvent(EventSliderCommitted, win.C(), uintptr(d.Value)))
		}
	case EventSliderSetValue:
		SetSliderValue_4B5167(win, sliderVertical(win), sliderUsesLiveThumbTravel(win), int32(eventArg))
	case EventSliderSetRange:
		SetSliderRange_4B5124(win, sliderVertical(win), sliderUsesLiveThumbTravel(win), int32(eventArg), int32(eventDetail))
	case 0x4004:
		// sub_46AB20 updates the bounds before this notification. Recompute the
		// scale so resized tracks keep mapping their full range to both ends.
		sliderRecalculate(win)
	}
	return RawEventResp(0)
}

func sliderInput(win *Window, event WindowEvent) WindowEventResp {
	if mouse, ok := event.(*WindowMouseState); ok {
		switch mouse.State {
		case input.NOX_MOUSE_LEFT_DRAG_END, input.NOX_MOUSE_LEFT_UP:
			sliderSetValue(win, sliderValueAt(win, mouse.Pos), true)
			return RawEventResp(1)
		}
	}
	if event == nil {
		return RawEventResp(0)
	}
	keyWord, transitionWord := event.EventArgsC()
	return HandleSliderInput_4B4860(win, sliderVertical(win), uint32(event.EventCode()), uint32(keyWord), uint32(transitionWord))
}

// HandleSliderFocus_4B5038 sets the focus bit and notifies the draw owner.
// GAME.EXE PE32 file offsets 0x0B5038 and 0x0B5400.
func HandleSliderFocus_4B5038(win *Window, focusWord uint32) WindowEventResp {
	win.DrawData().SetStateFlags(0x2, focusWord != 0)
	notifySliderOwner(win, AsWindowEvent(EventControlFocusChanged, uintptr(focusWord), uintptr(win.ID())))
	return RawEventResp(1)
}

// HandleSliderInput_4B4860 handles mouse tracking and keyboard branches used
// by the horizontal and vertical controls. GAME.EXE PE32 file offsets
// 0x0B4860 and 0x0B4BA0.
func HandleSliderInput_4B4860(win *Window, vertical bool, event, keyWord, transitionWord uint32) WindowEventResp {
	if win.isNilOrDead() {
		return RawEventResp(0)
	}
	draw := win.DrawData()
	switch event {
	case uint32(input.NOX_MOUSE_LEFT_DOWN):
		return RawEventResp(1)
	case uint32(input.NOX_MOUSE_LEFT_PRESSED):
		if draw.Style.Has(StyleMouseTrack) {
			notifySliderOwner(win, AsWindowPointerEvent(EventControlHeld, win.C(), 0))
		}
	case EventMouseEnter:
		if draw.Style.Has(StyleMouseTrack) {
			draw.BgColorVal = draw.HlColorVal // GAME.EXE 004B489A writes Window +0x38.
			notifySliderOwner(win, AsWindowPointerEvent(EventControlMouseEnter, win.C(), 0))
			if !win.isNilOrDead() {
				win.Focus()
			}
		}
	case EventMouseLeave:
		if draw.Style.Has(StyleMouseTrack) {
			draw.BgColorVal = draw.EnColorVal
			notifySliderOwner(win, AsWindowPointerEvent(EventControlMouseLeave, win.C(), 0))
		}
	case EventKeyPress:
		return handleSliderKey_4B497C(win, vertical, keybind.Key(keyWord), transitionWord)
	default:
		return RawEventResp(0)
	}
	return RawEventResp(1)
}

// handleSliderKey_4B497C follows the direction lookup tables at 004B4AC0
// and 004B4E00. The slider owner receives the changed value before the thumb
// is moved using the live range and scale.
func handleSliderKey_4B497C(win *Window, vertical bool, key keybind.Key, transitionWord uint32) WindowEventResp {
	increase, decrease := keybind.KeyLeft, keybind.KeyRight
	if vertical {
		increase, decrease = keybind.KeyUp, keybind.KeyDown
	}
	switch key {
	case keybind.KeyTab, keybind.KeyUp, keybind.KeyDown, keybind.KeyLeft, keybind.KeyRight:
	default:
		return RawEventResp(0)
	}
	state := sliderData(win)
	if transitionWord != KeyPressWord || state == nil {
		return RawEventResp(1)
	}
	value := int32(state.Value)
	switch {
	case key == increase && value < int32(state.Max)-1:
		value += 2
	case key == decrease && value > int32(state.Min)+1:
		value -= 2
	default:
		return RawEventResp(1)
	}
	state.Value = uint32(value)
	notifySliderOwner(win, AsWindowPointerEvent(EventSliderChanged, win.C(), uintptr(state.Value)))
	if win.isNilOrDead() || sliderData(win) != state {
		return RawEventResp(1)
	}
	scale := math.Float32frombits(state.PixelsPerValueBits)
	units := int32(state.Value - state.Min)
	if vertical {
		units = int32(state.Max - state.Value)
	}
	setSliderThumbAxisOffset(win, vertical, sliderScaledThumbOffset_4B49DD(units, scale))
	return RawEventResp(1)
}

// sliderScaledThumbOffset_4B49DD applies the game's x87 precision53 and
// toward-zero multiplication before reading the low word from 00566DCC.
func sliderScaledThumbOffset_4B49DD(units int32, pixelsPerValue float32) int32 {
	a, b := float64(units), float64(pixelsPerValue)
	pixels := float64(a * b)
	residual := math.FMA(a, b, -pixels)
	if pixels > 0 && residual < 0 || pixels < 0 && residual > 0 {
		pixels = math.Nextafter(pixels, 0)
	}
	if !(pixels >= -0x1p63 && pixels < 0x1p63) {
		return 0
	}
	return int32(int64(pixels))
}

func sliderDraw(win *Window, draw *WindowData) int {
	if win.Flags.Has(StatusImage) {
		if sliderDrawsImageTrack(win) {
			return drawHorizontalImageSliderTrack_4B52C0(win, draw)
		}
		return 1
	}
	if sliderVertical(win) {
		return DrawVerticalColorSliderTrack_4B5540(win, draw)
	}
	return DrawHorizontalColorSliderTrack_4B51E0(win, draw)
}

// drawHorizontalImageSliderTrack_4B52C0 paints the state image at the window
// origin. GAME.EXE PE32 file offset 0x0B52C0.
func drawHorizontalImageSliderTrack_4B52C0(win *Window, draw *WindowData) int {
	r := win.GUI().Render()
	if r == nil {
		return 1
	}
	handle := draw.BgImageHnd
	if !win.Flags.IsEnabled() {
		handle = draw.DisImageHnd
	}
	if img := r.Bag.AsImage(handle); img != nil {
		position := win.GlobalPos()
		r.DrawImage16(img, image.Pt(int(int32(position.X)), int(int32(position.Y))))
	}
	return 1
}

// DrawHorizontalColorSliderTrack_4B51E0 paints the track and optional focus
// border. GAME.EXE PE32 file offset 0x0B51E0.
func DrawHorizontalColorSliderTrack_4B51E0(win *Window, draw *WindowData) int {
	return drawColorSliderTrack(win, draw, false)
}

// DrawVerticalColorSliderTrack_4B5540 also selects the line color on focus.
// GAME.EXE PE32 file offset 0x0B5540.
func DrawVerticalColorSliderTrack_4B5540(win *Window, draw *WindowData) int {
	return drawColorSliderTrack(win, draw, true)
}

func drawColorSliderTrack(win *Window, draw *WindowData, vertical bool) int {
	r := win.GUI().Render()
	if r == nil {
		return 1
	}
	position, size := win.GlobalPos(), win.Size()
	x, y := int32(position.X), int32(position.Y)
	width, height := int32(size.X), int32(size.Y)
	background, line := draw.BgColorVal, draw.EnColorVal
	if !win.Flags.IsEnabled() {
		background = draw.DisColorVal
	} else if draw.StateFlags&0x2 != 0 {
		if vertical {
			line = draw.SelColorVal
		}
		if draw.HlColorVal != noxcolor.Transparent32RGBA5551 {
			border := noxcolor.RGBA5551(draw.HlColorVal)
			r.Data().SetColor2(border)
			r.DrawBorder(int(x), int(y), int(width), int(height), border)
		}
	}
	if background != noxcolor.Transparent32RGBA5551 {
		color := noxcolor.RGBA5551(background)
		r.Data().SetColor2(color)
		r.DrawRectFilledOpaque(int(x+1), int(y+1), int(width-2), int(height-2), color)
	}
	if line != noxcolor.Transparent32RGBA5551 {
		color := noxcolor.RGBA5551(line)
		r.Data().SetColor2(color)
		if vertical {
			r.DrawRectFilledOpaque(int(x+width/2-1), int(y+4), 3, int(height-8), color)
		} else {
			r.DrawRectFilledOpaque(int(x), int(y+height/2-1), int(width), 3, color)
		}
	}
	return 1
}
