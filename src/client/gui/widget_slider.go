package gui

import (
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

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

// NewSliderRaw is the native-width replacement for nox_gui_newSlider_4B4EE0.
// In particular, it keeps the parent, WindowData and child thumb pointers out
// of the original PE32 int ABI.
func NewSliderRaw(g *GUI, parent *Window, status StatusFlags, px, py, w, h int, draw *WindowData, opts *SliderData) *Window {
	if g == nil || draw == nil || opts == nil || (!draw.Style.IsVertSlider() && !draw.Style.IsHorizSlider()) {
		return nil
	}
	win := g.NewWindowRaw(parent, status|StatusTabStop, px, py, w, h, sliderProcPre)
	if win == nil {
		return nil
	}
	win.SetAllFuncs(sliderProc, sliderDraw, nil)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)
	d, _ := newGUIData(g, SliderData{})
	*d = *opts
	if d.Max == d.Min {
		d.Max = d.Min + 1
	}
	if d.Value < d.Min || d.Value > d.Max {
		d.Value = d.Min
	}
	win.WidgetData = unsafe.Pointer(d)

	thumbDraw := *draw
	thumbDraw.Window = win
	thumbDraw.Style = StylePushButton | (draw.Style & StyleMouseTrack)
	thumbDraw.SetText("")
	if !status.Has(StatusImage) {
		// The track's line color fills the thumb, and its background outlines it.
		thumbDraw.BgColorVal, thumbDraw.EnColorVal = draw.EnColorVal, draw.BgColorVal
	}
	thumbStatus := ((status | StatusTabStop) &^ StatusHidden) | StatusEnabled | StatusDraggable
	thumbW, thumbH := 10, h
	if draw.Style.IsVertSlider() {
		thumbW, thumbH = w, 10
	}
	thumb := NewButtonRaw(g, win, thumbStatus, 0, 0, thumbW, thumbH, &thumbDraw)
	if thumb == nil {
		return nil
	}
	sliderRecalculate(win)
	return win
}

func sliderData(win *Window) *SliderData {
	if win == nil || win.WidgetData == nil {
		return nil
	}
	return (*SliderData)(win.WidgetData)
}

func sliderVertical(win *Window) bool {
	return win != nil && win.DrawData().Style.IsVertSlider()
}

func sliderDrawsImageTrack(win *Window) bool {
	// The original vertical image slider uses a no-op parent draw callback:
	// only its movable child owns the thumb image. Drawing the parent's image
	// as well leaves a second, immovable thumb at the top of every image-backed
	// scroll list. Horizontal image sliders do use the parent background.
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
	r := win.GUI().Render()
	if r == nil {
		return 1
	}
	pos := win.GlobalPos()
	w, h := win.Size().X, win.Size().Y
	if win.Flags.Has(StatusImage) {
		if !sliderDrawsImageTrack(win) {
			return 1
		}
		img := draw.BackgroundImage()
		if !win.Flags.IsEnabled() {
			img = draw.DisabledImage()
		}
		if img != nil {
			r.DrawImage16(img, pos.Add(draw.ImagePoint()))
		}
		return 1
	}
	bg, track := draw.BackgroundColor(), draw.EnabledColor()
	vertical := sliderVertical(win)
	if !win.Flags.IsEnabled() {
		bg = draw.DisabledColor()
	} else if draw.StateFlags&0x2 != 0 {
		border := draw.HighlightColor()
		if _, _, _, a := border.RGBA(); a != 0 {
			r.DrawBorder(pos.X, pos.Y, w, h, border)
		}
		if vertical {
			track = draw.SelectedColor()
		}
	}
	if _, _, _, a := bg.RGBA(); a != 0 {
		r.DrawRectFilledOpaque(pos.X+1, pos.Y+1, max(w-2, 0), max(h-2, 0), bg)
	}
	if _, _, _, a := track.RGBA(); a != 0 {
		if vertical {
			x := pos.X + w/2
			r.DrawRectFilledOpaque(x-1, pos.Y+4, 3, max(h-8, 0), track)
		} else {
			y := pos.Y + h/2
			r.DrawRectFilledOpaque(pos.X, y-1, w, 3, track)
		}
	}
	return 1
}
