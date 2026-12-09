package gui

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type RadioButtonData struct {
	CenterLabel uint32 // PE32 +0x00, tested at 004A8919 and 004A8ADF.
}

const EventRadioButtonSelect = 0x4008 // Programmatic selection in GAME.EXE 004A93C0.

func (d *RadioButtonData) CWidgetData() unsafe.Pointer {
	return unsafe.Pointer(d)
}

// RadioButtonProcPre is the native-width implementation of
// nox_xxx_wndRadioButtonProcPre_4A93C0.
func RadioButtonProcPre(win *Window, e WindowEvent) WindowEventResp {
	switch e := e.(type) {
	case *StaticTextSetText:
		win.DrawData().setControlCaption_4A9261(e)
		return RawEventResp(0)
	case WindowFocus:
		if !e {
			win.DrawData().StateFlags &^= 0x2
		}
		focusWord, _ := e.EventArgsC()
		radioButtonNotify(win, EventControlFocusChanged, focusWord, uintptr(win.ID()))
		return RawEventResp(1)
	default:
		if e.EventCode() != EventRadioButtonSelect {
			return RawEventResp(0)
		}
		notifyParent, _ := e.EventArgsC()
		parent := win.Parent()
		if win.DrawData().StateFlags&0x4 == 0 {
			if notifyParent == 1 {
				radioButtonNotify(win, EventControlActivated, uintptr(unsafe.Pointer(win)), 0)
			}
			radioButtonSelectParent(win, parent, false)
		}
		return RawEventResp(0)
	}
}

// RadioButtonInit installs callbacks without routing a Window pointer through
// the original PE32 int ABI (nox_xxx_wndRadioButtonSetAllFn_4A87E0).
func RadioButtonInit(win *Window) {
	if win == nil {
		return
	}
	if win.Flags.Has(StatusImage) {
		win.SetAllFuncs(handleRadioButtonInput_4A84E0, drawRadioButtonWithImage_4A8A20, nil)
	} else {
		win.SetAllFuncs(handleRadioButtonInput_4A84E0, drawRadioButtonWithoutImage_4A8820, nil)
	}
}

func radioButtonNotify(win *Window, code int, firstArg, secondArg uintptr) {
	if parent := win.DrawData().Window; parent != nil {
		parent.DispatchWindowMessage(AsWindowEvent(code, firstArg, secondArg))
	}
}

func radioButtonSelect(win *Window) {
	radioButtonSelectParent(win, win.Parent(), false)
}

func radioButtonSelectParent(win, parent *Window, toggle bool) {
	if parent != nil {
		group := win.DrawData().Group()
		for it := parent.LastChild(); it != nil; it = it.Prev() {
			if it != win && it.DrawData().Group() == group {
				it.DrawData().StateFlags &^= 0x4
			}
		}
	}
	if toggle {
		win.DrawData().StateFlags ^= 0x4
	} else {
		win.DrawData().StateFlags |= 0x4
	}
}

func handleRadioButtonInput_4A84E0(win *Window, e WindowEvent) WindowEventResp {
	switch e := e.(type) {
	case WindowKeyPress:
		switch e.Key {
		case keybind.KeyTab, keybind.KeyRight, keybind.KeyDown, keybind.KeyUp, keybind.KeyLeft:
			return RawEventResp(1)
		case keybind.KeyEnter, keybind.KeySpace:
			if e.Pressed && win.DrawData().StateFlags&0x4 == 0 {
				parent := win.Parent()
				radioButtonNotify(win, EventControlActivated, uintptr(unsafe.Pointer(win)), 0)
				radioButtonSelectParent(win, parent, true)
			}
			return RawEventResp(1)
		default:
			return RawEventResp(0)
		}
	case *WindowMouseState:
		switch e.State {
		case input.NOX_MOUSE_LEFT_DOWN:
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_DRAG_END, input.NOX_MOUSE_LEFT_UP:
			parent := win.Parent()
			if win.DrawData().StateFlags&0x4 != 0 {
				if win.DrawData().StateFlags&0x2 != 0 {
					return RawEventResp(1)
				}
				return RawEventResp(0)
			}
			packedMousePosition, _ := e.EventArgsC()
			radioButtonNotify(win, EventControlActivated, uintptr(unsafe.Pointer(win)), packedMousePosition)
			radioButtonSelectParent(win, parent, false)
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_PRESSED:
			packedMousePosition, _ := e.EventArgsC()
			radioButtonNotify(win, EventControlHeld, uintptr(unsafe.Pointer(win)), packedMousePosition)
			return RawEventResp(1)
		default:
			return RawEventResp(0)
		}
	default:
		switch e.EventCode() {
		case EventMouseEnter:
			if win.DrawData().Style.Has(StyleMouseTrack) {
				win.DrawData().StateFlags |= 0x2
				packedMousePosition, _ := e.EventArgsC()
				radioButtonNotify(win, EventControlMouseEnter, uintptr(unsafe.Pointer(win)), packedMousePosition)
				win.Focus()
			}
			return RawEventResp(1)
		case EventMouseLeave:
			if win.DrawData().Style.Has(StyleMouseTrack) {
				win.DrawData().StateFlags &^= 0x2
				packedMousePosition, _ := e.EventArgsC()
				radioButtonNotify(win, EventControlMouseLeave, uintptr(unsafe.Pointer(win)), packedMousePosition)
			}
			return RawEventResp(1)
		default:
			return RawEventResp(0)
		}
	}
}

func radioButtonCentered(win *Window) bool {
	data := (*RadioButtonData)(win.WidgetData)
	return data != nil && data.CenterLabel != 0
}

// drawRadioButtonCaption_4A88FD keeps the inline caption and its smoothing state.
// GAME.EXE PE32 file offsets 0x0A88FD and 0x0A8AC1.
func drawRadioButtonCaption_4A88FD(win *Window, draw *WindowData, imageMode, textOutline bool) {
	r := win.GUI().Render()
	if win.Flags.Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	defer r.SetTextSmooting(false)
	if draw.TextColorVal == noxcolor.Transparent32RGBA5551 {
		return
	}
	face := draw.Font()
	text := draw.text[:]
	pos := win.GlobalPos()
	fontHeight := r.FontHeight(face)
	var labelPosition image.Point
	if radioButtonCentered(win) {
		width := r.GetStringSizeWrappedUTF16(face, text, 0, noxrender.TextPlain).X
		labelPosition = image.Pt(pos.X+win.SizeVal.X/2-width/2, pos.Y+win.SizeVal.Y/2-fontHeight/2)
	} else if imageMode {
		labelPosition = image.Pt(pos.X+28, pos.Y+(win.SizeVal.Y-fontHeight)/2)
	} else {
		labelPosition = image.Pt(pos.X+18, pos.Y+win.SizeVal.Y/2-fontHeight/2)
	}
	label := image.Rectangle{Min: labelPosition, Max: labelPosition.Add(image.Pt(win.SizeVal.X, 0))}
	if textOutline {
		r.Data().SetTextColor(noxcolor.RGB5551Color(0, 0, 0))
		for _, offset := range [...]image.Point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			r.DrawStringWrappedUTF16(face, text, label.Add(offset), noxrender.TextPlain)
		}
	}
	r.Data().SetTextColor(noxcolor.RGBA5551(draw.TextColorVal))
	r.DrawStringWrappedUTF16(face, text, label, noxrender.TextPlain)
}

// drawRadioButtonWithoutImage_4A8820 draws the radio box and caption.
// GAME.EXE PE32 file offset 0x0A8820.
func drawRadioButtonWithoutImage_4A8820(win *Window, draw *WindowData) int {
	r := win.GUI().Render()
	borderCl := draw.EnabledColor()
	backCl := draw.BackgroundColor()
	if win.Flags.IsEnabled() {
		if draw.StateFlags&0x2 != 0 {
			borderCl = draw.HighlightColor()
		}
	} else {
		backCl = draw.DisabledColor()
	}
	pos := win.GlobalPos()
	box := image.Pt(pos.X+4, pos.Y+win.SizeVal.Y/2-5)
	if backCl.Color32() != noxcolor.Transparent32RGBA5551 {
		r.DrawRectFilledOpaque(box.X, box.Y, 10, 10, backCl)
	}
	if borderCl.Color32() != noxcolor.Transparent32RGBA5551 {
		r.DrawBorder(box.X, box.Y, 10, 10, borderCl)
	}
	if draw.StateFlags&0x4 != 0 {
		if selectedCl := draw.SelectedColor(); selectedCl.Color32() != noxcolor.Transparent32RGBA5551 {
			r.DrawRectFilledOpaque(box.X+1, box.Y+1, 8, 8, selectedCl)
		}
	}
	drawRadioButtonCaption_4A88FD(win, draw, false, false)
	return 1
}

// drawRadioButtonWithImage_4A8A20 draws the radio sprites and caption.
// GAME.EXE PE32 file offset 0x0A8A20.
func drawRadioButtonWithImage_4A8A20(win *Window, draw *WindowData) int {
	return drawRadioButtonImage(win, draw, false)
}

func DrawRadioButtonWithTextOutline(win *Window, draw *WindowData) int {
	return drawRadioButtonImage(win, draw, true)
}

func drawRadioButtonImage(win *Window, draw *WindowData, textOutline bool) int {
	r := win.GUI().Render()
	fg := r.Bag.AsImage(draw.EnImageHnd)
	bg := r.Bag.AsImage(draw.BgImageHnd)
	if win.Flags.IsEnabled() {
		if draw.StateFlags&0x2 != 0 {
			fg = r.Bag.AsImage(draw.HlImageHnd)
		}
	} else {
		bg = r.Bag.AsImage(draw.DisImageHnd)
	}
	pos := win.GlobalPos().Add(draw.ImgPtVal)
	if bg != nil {
		r.DrawImage16(bg, pos)
	}
	if draw.StateFlags&0x4 != 0 {
		if selected := r.Bag.AsImage(draw.SelImageHnd); selected != nil {
			r.DrawImage16(selected, pos)
		}
	} else if fg != nil {
		r.DrawImage16(fg, pos)
	}
	drawRadioButtonCaption_4A88FD(win, draw, true, textOutline)
	return 1
}
