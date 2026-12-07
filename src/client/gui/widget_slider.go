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
	win.SetAllFuncs(sliderProc, sliderDraw, nil)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)
	if CreateSliderThumb_4B5640(win, win.GetFlags(), draw) == nil {
		win.Destroy()
		return nil
	}
	state, _ := newGUIData(g, SliderData{})
	*state = *options
	if state.Max == state.Min {
		state.Max = state.Min + 1
	}
	if state.Value < state.Min || state.Value > state.Max {
		state.Value = state.Min
	}
	win.WidgetData = unsafe.Pointer(state)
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
	if d.Max < d.Min {
		d.Max = d.Min
	}
	d.Value = min(max(d.Value, d.Min), d.Max)
	sliderUpdateScale(win, d)
	sliderPositionThumb(win)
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

func sliderNotify(win *Window, code int, eventArg, eventDetail uintptr) {
	if parent := win.DrawData().Window; parent != nil {
		parent.DispatchWindowMessage(AsWindowEvent(code, eventArg, eventDetail))
	}
}

func sliderSetValue(win *Window, value uint32, notify bool) {
	d := sliderData(win)
	if d == nil {
		return
	}
	if d.Max < d.Min {
		d.Max = d.Min
	}
	d.Value = min(max(value, d.Min), d.Max)
	sliderUpdateScale(win, d)
	sliderPositionThumb(win)
	if notify {
		sliderNotify(win, EventSliderChanged, uintptr(unsafe.Pointer(win)), uintptr(d.Value))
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
	if track <= 0 || d.Max <= d.Min {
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
	switch e := e.(type) {
	case WindowDestroy:
		alloc.FreePtr(win.WidgetData)
		win.WidgetData = nil
		return RawEventResp(0)
	case WindowFocus:
		win.DrawData().SetStateFlags(0x2, bool(e))
		sliderNotify(win, EventControlFocusChanged, eventArg, uintptr(win.ID()))
		return RawEventResp(1)
	}
	switch e.EventCode() {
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
		sliderNotify(win, EventSliderCommitted, uintptr(unsafe.Pointer(win)), uintptr(d.Value))
	case 0x400A:
		sliderSetValue(win, uint32(eventArg), false)
	case 0x400B:
		d.Min, d.Max = uint32(eventArg), uint32(eventDetail)
		d.Value = d.Min
		sliderRecalculate(win)
	case 0x4004:
		// sub_46AB20 updates the bounds before this notification. Recompute the
		// scale so resized tracks keep mapping their full range to both ends.
		sliderRecalculate(win)
	}
	return RawEventResp(0)
}

func sliderProc(win *Window, e WindowEvent) WindowEventResp {
	switch e := e.(type) {
	case *WindowMouseState:
		switch e.State {
		case input.NOX_MOUSE_LEFT_DOWN:
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_DRAG_END, input.NOX_MOUSE_LEFT_UP:
			sliderSetValue(win, sliderValueAt(win, e.Pos), true)
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_PRESSED:
			sliderNotify(win, EventControlHeld, uintptr(unsafe.Pointer(win)), 0)
			return RawEventResp(1)
		}
	case *WindowMouseEnterLeave:
		switch e.Event {
		case EventMouseEnter:
			win.DrawData().StateFlags |= 0x2
			sliderNotify(win, EventControlMouseEnter, uintptr(unsafe.Pointer(win)), 0)
			win.Focus()
			return RawEventResp(1)
		case EventMouseLeave:
			win.DrawData().StateFlags &^= 0x2
			sliderNotify(win, EventControlMouseLeave, uintptr(unsafe.Pointer(win)), 0)
			return RawEventResp(1)
		}
	case WindowKeyPress:
		if !e.Pressed {
			return RawEventResp(1)
		}
		d := sliderData(win)
		if d == nil {
			return RawEventResp(0)
		}
		switch e.Key {
		case keybind.KeyUp, keybind.KeyRight:
			if d.Value < d.Max {
				value := d.Value + 2
				if d.Max-d.Value < 2 {
					value = d.Max
				}
				sliderSetValue(win, value, true)
			}
			return RawEventResp(1)
		case keybind.KeyDown, keybind.KeyLeft:
			if d.Value > d.Min {
				value := d.Value - 2
				if d.Value-d.Min < 2 {
					value = d.Min
				}
				sliderSetValue(win, value, true)
			}
			return RawEventResp(1)
		case keybind.KeyTab, keybind.KeyEnter, keybind.KeySpace:
			return RawEventResp(1)
		}
	}
	return RawEventResp(0)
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
