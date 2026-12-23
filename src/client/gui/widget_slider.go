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
	// GAME.EXE 004B4EE0 binds horizontal or vertical handlers at creation.
	vertical := !draw.Style.IsHorizSlider()
	win := g.NewWindowRaw(parent, status|StatusTabStop, x, y, width, height, sliderWindowMessageFunc_4B5010(vertical))
	if win == nil {
		return nil
	}
	win.SetAllFuncs(func(win *Window, event WindowEvent) WindowEventResp {
		return handleSliderInputEvent_4B4860(win, event, vertical)
	}, sliderTrackDrawFunc_4B51A0(win.Flags, vertical), nil)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)
	if CreateSliderThumb_4B5640(win, win.GetFlags(), draw) == nil {
		win.Destroy()
		return nil
	}
	extent := width
	if vertical {
		extent = height
	}
	maximum, scale := InitialSliderRange_4B4F86(int32(options.Min), int32(options.Max), int32(extent))
	options.Max = uint32(maximum)
	options.PixelsPerValueBits = math.Float32bits(scale)
	state, release := newGUIData(g, SliderData{})
	*state = *options
	win.WidgetData = unsafe.Pointer(state)
	win.AddCleanup(func() {
		if win.WidgetData == unsafe.Pointer(state) {
			win.WidgetData = nil
			release()
		}
	})
	if sliderUsesLiveThumbTravel(win, vertical) {
		if int32(state.Value) < int32(state.Min) || int32(state.Value) > int32(state.Max) {
			state.Value = state.Min
		}
		sliderRecalculate(win, vertical)
	}
	return win
}

// InitialSliderRange_4B4F86 initializes the upper endpoint and stored ratio.
// GAME.EXE PE32 file offset 0x0B4F86.
func InitialSliderRange_4B4F86(minimum, maximum, extent int32) (int32, float32) {
	if maximum == minimum {
		maximum++
	}
	return maximum, sliderRangeScale_4B514C(extent-10, maximum-minimum)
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

func sliderTrackLength(win *Window, vertical bool) int {
	if win == nil {
		return 0
	}
	thumbSize := image.Pt(10, 10)
	if thumb := win.LastChild(); thumb != nil {
		thumbSize = thumb.Size()
	}
	if vertical {
		return max(win.Size().Y-thumbSize.Y, 0)
	}
	return max(win.Size().X-thumbSize.X, 0)
}

func sliderUpdateScale(win *Window, d *SliderData, vertical bool) {
	step := float32(0)
	if d.Max != d.Min {
		step = float32(sliderTrackLength(win, vertical)) / float32(d.Max-d.Min)
	}
	d.PixelsPerValueBits = math.Float32bits(step)
}

func sliderRecalculate(win *Window, vertical bool) {
	d := sliderData(win)
	if d == nil {
		return
	}
	if int32(d.Max) < int32(d.Min) {
		d.Max = d.Min
	}
	d.Value = uint32(min(max(int32(d.Value), int32(d.Min)), int32(d.Max)))
	sliderUpdateScale(win, d, vertical)
	sliderPositionThumb(win, vertical)
}

func sliderUsesLiveThumbTravel(win *Window, vertical bool) bool {
	// The scroll list and resized thumbs use their current movement area.
	if owner := win.DrawData().Window; owner != nil && owner.DrawData().Style.IsScrollListBox() {
		return true
	}
	if thumb := win.LastChild(); thumb != nil {
		if vertical {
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
		sliderUpdateScale(win, state, vertical)
		sliderPositionThumb(win, vertical)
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
		sliderRecalculate(win, vertical)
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
	thumb.SetPos(image.Pt(int(x), int(y)))
}

func sliderPositionThumb(win *Window, vertical bool) {
	d := sliderData(win)
	if d == nil {
		return
	}
	thumb := win.LastChild()
	if thumb == nil {
		return
	}
	step := math.Float32frombits(d.PixelsPerValueBits)
	if vertical {
		y := int(math.Round(float64(float32(d.Max-d.Value) * step)))
		thumb.SetPos(image.Pt(0, min(max(y, 0), sliderTrackLength(win, vertical))))
	} else {
		x := int(math.Round(float64(float32(d.Value-d.Min) * step)))
		thumb.SetPos(image.Pt(min(max(x, 0), sliderTrackLength(win, vertical)), 0))
	}
}

func notifySliderOwner(win *Window, event WindowEvent) {
	win.DrawData().Window.DispatchWindowMessage(event)
}

func sliderSetValue(win *Window, vertical bool, value uint32, notify bool) {
	d := sliderData(win)
	if d == nil {
		return
	}
	if int32(d.Max) < int32(d.Min) {
		d.Max = d.Min
	}
	d.Value = uint32(min(max(int32(value), int32(d.Min)), int32(d.Max)))
	sliderUpdateScale(win, d, vertical)
	sliderPositionThumb(win, vertical)
	if notify {
		notifySliderOwner(win, AsWindowPointerEvent(EventSliderChanged, win.C(), uintptr(d.Value)))
	}
}

func sliderValueAt(win *Window, vertical bool, pos image.Point) uint32 {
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
	if vertical {
		coord = pos.Y - global.Y - thumbSize.Y/2
	}
	return sliderValueForOffset(win, vertical, coord)
}

func sliderValueForOffset(win *Window, vertical bool, offset int) uint32 {
	d := sliderData(win)
	if d == nil {
		return 0
	}
	track := sliderTrackLength(win, vertical)
	if track <= 0 || int32(d.Max) <= int32(d.Min) {
		return d.Min
	}
	offset = min(max(offset, 0), track)
	rng := uint64(d.Max - d.Min)
	delta := uint32((uint64(offset)*rng + uint64(track)/2) / uint64(track))
	if vertical {
		return d.Max - delta
	}
	return d.Min + delta
}

func sliderValueFromThumb(win *Window, vertical bool) uint32 {
	thumb := win.LastChild()
	if thumb == nil {
		if d := sliderData(win); d != nil {
			return d.Value
		}
		return 0
	}
	offset := thumb.Offs().X
	if vertical {
		offset = thumb.Offs().Y
	}
	return sliderValueForOffset(win, vertical, offset)
}

func sliderEventFromThumb(win *Window, ptr uintptr) bool {
	thumb := win.LastChild()
	return thumb != nil && ptr == uintptr(thumb.C())
}

// sliderWindowMessageFunc_4B5010 binds the PE32 message handler at
// file offset 0x0B5010 or 0x0B5320.
func sliderWindowMessageFunc_4B5010(vertical bool) WindowFunc {
	return func(win *Window, event WindowEvent) WindowEventResp {
		return handleSliderWindowMessage_4B5010(win, event, vertical, true)
	}
}

// UseOriginalVerticalTrackClick_4B535B makes a vertical slider report clicks
// from the cursor position, including when the slider is owned by a list.
// GAME.EXE PE32 file offset 0x0B535B.
func UseOriginalVerticalTrackClick_4B535B(slider *Window) {
	slider.SetMessageProc(func(win *Window, event WindowEvent) WindowEventResp {
		return handleSliderWindowMessage_4B5010(win, event, true, false)
	})
}

func handleSliderWindowMessage_4B5010(win *Window, event WindowEvent, vertical, centerTrackClicks bool) WindowEventResp {
	state := sliderData(win)
	if state == nil {
		return RawEventResp(0)
	}
	firstWord, secondWord := event.EventArgsC()
	switch event.(type) {
	case WindowDestroy:
		alloc.FreePtr(win.WidgetData)
		win.WidgetData = nil
		return RawEventResp(0)
	}
	switch event.EventCode() {
	case EventWindowFocus:
		return HandleSliderFocus_4B5038(win, uint32(firstWord))
	case EventControlHeld:
		if sliderEventFromThumb(win, firstWord) {
			sliderSetValue(win, vertical, sliderValueFromThumb(win, vertical), true)
		} else if centerTrackClicks && sliderUsesLiveThumbTravel(win, vertical) {
			cursor := image.Pt(int(uint16(secondWord)), int(uint16(secondWord>>16)))
			sliderSetValue(win, vertical, sliderValueAt(win, vertical, cursor), true)
		} else {
			HandleSliderTrackPosition_4B507B(win, vertical, uint32(secondWord))
		}
	case EventControlActivated:
		if sliderEventFromThumb(win, firstWord) {
			sliderSetValue(win, vertical, sliderValueFromThumb(win, vertical), false)
		}
		if vertical {
			notifySliderOwner(win, AsWindowPointerEvent(EventSliderCommitted, win.C(), uintptr(state.Value)))
		}
	case EventSliderSetValue:
		_, alignedByList := event.(listBoxSliderAlignment)
		SetSliderValue_4B5167(win, vertical, !alignedByList && sliderUsesLiveThumbTravel(win, vertical), int32(firstWord))
	case EventSliderSetRange:
		SetSliderRange_4B5124(win, vertical, sliderUsesLiveThumbTravel(win, vertical), int32(firstWord), int32(secondWord))
	case EventWindowResized:
		// SetSize updates the bounds before this notification. Recompute the
		// scale so resized tracks keep mapping their full range to both ends.
		sliderRecalculate(win, vertical)
	}
	return RawEventResp(0)
}

func handleSliderInputEvent_4B4860(win *Window, event WindowEvent, vertical bool) WindowEventResp {
	if event == nil {
		return RawEventResp(0)
	}
	firstWord, secondWord := event.EventArgsC()
	return HandleSliderInput_4B4860(win, vertical, uint32(event.EventCode()), uint32(firstWord), uint32(secondWord))
}

// HandleSliderFocus_4B5038 sets the focus bit and notifies the draw owner.
// GAME.EXE PE32 file offsets 0x0B5038 and 0x0B5400.
func HandleSliderFocus_4B5038(win *Window, focusWord uint32) WindowEventResp {
	win.DrawData().SetStateFlags(0x2, focusWord != 0)
	return notifyControlFocus(win, WindowFocus(focusWord))
}

// HandleSliderInput_4B4860 handles the horizontal and vertical controls.
// GAME.EXE PE32 file offsets 0x0B4860 and 0x0B4BA0.
func HandleSliderInput_4B4860(win *Window, vertical bool, event, firstWord, secondWord uint32) WindowEventResp {
	if win.isNilOrDead() {
		return RawEventResp(0)
	}
	draw := win.DrawData()
	switch event {
	case uint32(input.NOX_MOUSE_LEFT_DOWN):
		return RawEventResp(1)
	case uint32(input.NOX_MOUSE_LEFT_DRAG_END), uint32(input.NOX_MOUSE_LEFT_UP):
		cursor, start, extent := sliderCursorAxis(win, vertical, firstWord)
		// GAME.EXE 004B4944 caps the cursor before subtracting half the stock thumb.
		setSliderThumbAxisOffset(win, vertical, min(cursor, start+extent-10)-start-5)
		win.DispatchWindowMessage(AsWindowEvent(EventControlHeld, 0, uintptr(firstWord)))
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
		return handleSliderKey_4B497C(win, vertical, keybind.Key(firstWord), secondWord)
	default:
		return RawEventResp(0)
	}
	return RawEventResp(1)
}

func sliderCursorAxis(win *Window, vertical bool, packedCursor uint32) (cursor, start, extent int32) {
	origin, size := win.GlobalPos(), win.Size()
	if vertical {
		return int32(packedCursor >> 16), int32(origin.Y), int32(size.Y)
	}
	return int32(uint16(packedCursor)), int32(origin.X), int32(size.X)
}

// HandleSliderTrackPosition_4B507B processes a packed cursor in a held
// message. GAME.EXE PE32 file offsets 0x0B507B and 0x0B535B.
func HandleSliderTrackPosition_4B507B(win *Window, vertical bool, packedCursor uint32) {
	state := sliderData(win)
	if state == nil {
		return
	}
	cursor, start, extent := sliderCursorAxis(win, vertical, packedCursor)
	switch {
	case state.Min == state.Max:
		setSliderThumbAxisOffset(win, vertical, 0)
		state.Value = state.Min
	case cursor < start:
		setSliderThumbAxisOffset(win, vertical, 0)
		state.Value = state.Min
		if vertical {
			state.Value = state.Max
		}
	case cursor >= start+extent:
		thumbSize := win.LastChild().Size()
		thumbExtent := int32(thumbSize.X)
		if vertical {
			thumbExtent = int32(thumbSize.Y)
		}
		setSliderThumbAxisOffset(win, vertical, extent-thumbExtent)
		state.Value = state.Max
		if vertical {
			state.Value = state.Min
		}
	default:
		scale := math.Float32frombits(state.PixelsPerValueBits)
		position := sliderTrackValue_4B50E5(cursor-start, scale)
		state.Value = uint32(min(position, int32(state.Max)))
		if vertical {
			state.Value = state.Max - state.Value
		}
	}
	notifySliderOwner(win, AsWindowPointerEvent(EventSliderChanged, win.C(), uintptr(state.Value)))
}

func sliderTrackValue_4B50E5(cursorDistance int32, pixelsPerValue float32) int32 {
	distance, scale := float64(cursorDistance), float64(pixelsPerValue)
	value := float64(distance / scale)
	// Match the original FPU precision53 and toward-zero division.
	if math.FMA(-math.Abs(value), math.Abs(scale), math.Abs(distance)) < 0 {
		value = math.Nextafter(value, 0)
	}
	return truncateSliderCoordinate_566DCC(value)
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
	return truncateSliderCoordinate_566DCC(pixels)
}

func truncateSliderCoordinate_566DCC(value float64) int32 {
	if !(value >= -0x1p63 && value < 0x1p63) {
		return 0
	}
	return int32(int64(value))
}

// sliderTrackDrawFunc_4B51A0 selects the callback once, like the PE32
// installers at file offsets 0x0B51A0 and 0x0B5500.
func sliderTrackDrawFunc_4B51A0(status StatusFlags, vertical bool) WindowDrawFunc {
	if vertical {
		if status.Has(StatusImage) {
			return drawVerticalImageSliderTrack_4B5620
		}
		return DrawVerticalColorSliderTrack_4B5540
	}
	if status.Has(StatusImage) {
		return drawHorizontalImageSliderTrack_4B52C0
	}
	return DrawHorizontalColorSliderTrack_4B51E0
}

// drawVerticalImageSliderTrack_4B5620 leaves drawing to the child thumb.
// GAME.EXE PE32 file offset 0x0B5620.
func drawVerticalImageSliderTrack_4B5620(*Window, *WindowData) int {
	return 1
}

// drawHorizontalImageSliderTrack_4B52C0 paints the state image at the window
// origin. GAME.EXE PE32 file offset 0x0B52C0.
func drawHorizontalImageSliderTrack_4B52C0(win *Window, draw *WindowData) int {
	g := win.GUI()
	r := g.Render()
	if r == nil {
		return 1
	}
	handle := draw.BgImageHnd
	if !win.Flags.IsEnabled() {
		handle = draw.DisImageHnd
	}
	if img := r.Bag.AsImage(handle); img != nil {
		g.drawSpriteAt(img, win.GlobalPos())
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
	data := r.Data()
	if !win.Flags.IsEnabled() {
		background = draw.DisColorVal
	} else if draw.StateFlags&0x2 != 0 {
		if vertical {
			line = draw.SelColorVal
		}
		if border := draw.HlColorVal; border != noxcolor.Transparent32RGBA5551 {
			data.SetColor2Packed(border)
			r.DrawBorderPacked(int(x), int(y), int(width), int(height), border)
		}
	}
	if background != noxcolor.Transparent32RGBA5551 {
		data.SetColor2Packed(background)
		r.DrawRectFilledOpaquePacked(int(x+1), int(y+1), int(width-2), int(height-2), background)
	}
	if line != noxcolor.Transparent32RGBA5551 {
		data.SetColor2Packed(line)
		if vertical {
			r.DrawRectFilledOpaquePacked(int(x+width/2-1), int(y+4), 3, int(height-8), line)
		} else {
			r.DrawRectFilledOpaquePacked(int(x), int(y+height/2-1), int(width), 3, line)
		}
	}
	return 1
}
