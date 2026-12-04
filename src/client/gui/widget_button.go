package gui

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
)

func NewButtonRaw(g *GUI, parent *Window, status StatusFlags, px, py, w, h int, draw *WindowData) *Window {
	btn := g.NewWindowRaw(parent, status, px, py, w, h, handleButtonFocusAndText_4A9250)
	if btn == nil {
		return nil
	}
	installButtonCallbacks_4A8340(btn)
	if draw.Window == nil {
		draw.Window = btn
	}
	btn.CopyDrawData(draw)
	return btn
}

func handleButtonFocusAndText_4A9250(win *Window, e WindowEvent) WindowEventResp {
	switch e := e.(type) {
	case WindowFocus:
		if !e {
			win.DrawData().StateFlags &^= 0x2
		}
		focusWord, _ := e.EventArgsC()
		win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlFocusChanged, focusWord, uintptr(win.ID())))
		return RawEventResp(1)
	case *StaticTextSetText:
		win.DrawData().SetText(e.Str)
		return RawEventResp(0)
	default:
		return RawEventResp(0)
	}
}

func installButtonCallbacks_4A8340(win *Window) {
	if !win.Flags.Has(StatusImage) {
		win.SetAllFuncs(HandleButtonInput_4A7F50, DrawButtonWithoutImage_4A81D0, nil)
	} else {
		win.SetAllFuncs(HandleButtonInput_4A7F50, drawButtonWithImage_4A8380, nil)
	}
}

func SetChildButtonImages_4B5700(container *Window, background, disabled, enabled, selected, highlight noxrender.ImageHandle) {
	if container == nil {
		return
	}
	button := container.LastChildPtr
	button.Flags |= StatusImage
	installButtonCallbacks_4A8340(button)
	draw := button.DrawData()
	draw.BgImageHnd = background
	draw.EnImageHnd = enabled
	draw.DisImageHnd = disabled
	draw.SelImageHnd = selected
	draw.HlImageHnd = highlight
}

func HandleButtonInput_4A7F50(win *Window, e WindowEvent) WindowEventResp {
	switch e := e.(type) {
	case WindowKeyPress:
		switch e.Key {
		case keybind.KeyTab, keybind.KeyRight, keybind.KeyDown, keybind.KeyUp, keybind.KeyLeft:
			return RawEventResp(1)
		case keybind.KeyEnter, keybind.KeySpace:
			if e.Pressed {
				win.DrawData().StateFlags |= 0x4
				return RawEventResp(1)
			}
			if win.DrawData().StateFlags&0x4 != 0 {
				win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlActivated, uintptr(unsafe.Pointer(win)), 0))
				win.DrawData().StateFlags &^= 0x4
			}
			return RawEventResp(1)
		default:
			return RawEventResp(0)
		}
	case *WindowMouseState:
		switch e.State {
		case input.NOX_MOUSE_LEFT_DOWN:
			win.DrawData().StateFlags |= 0x4
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_DRAG_END, input.NOX_MOUSE_LEFT_UP:
			if (win.DrawData().StateFlags & 4) == 0 {
				return RawEventResp(0)
			}
			packedMousePosition, _ := e.EventArgsC()
			win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlActivated, uintptr(unsafe.Pointer(win)), packedMousePosition))
			win.DrawData().StateFlags &^= 0x4
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_PRESSED:
			packedMousePosition, _ := e.EventArgsC()
			win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlHeld, uintptr(unsafe.Pointer(win)), packedMousePosition))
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
				win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlMouseEnter, uintptr(unsafe.Pointer(win)), packedMousePosition))
				win.Focus()
			}
			return RawEventResp(1)
		case EventMouseLeave:
			if win.DrawData().Style.Has(StyleMouseTrack) {
				win.DrawData().StateFlags &^= 0x2
				packedMousePosition, _ := e.EventArgsC()
				win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlMouseLeave, uintptr(unsafe.Pointer(win)), packedMousePosition))
			}
			if win.DrawData().StateFlags&0x4 != 0 {
				win.DrawData().StateFlags &^= 0x4
			}
			return RawEventResp(1)
		default:
			return RawEventResp(0)
		}
	}
}

func DrawButtonWithoutImage_4A81D0(win *Window, draw *WindowData) int {
	g := win.GUI()
	r := g.Render()
	borderCl := draw.EnabledColor()
	backCl := draw.BackgroundColor()
	gpos := win.GlobalPos()
	x, y := gpos.X, gpos.Y
	if win.Flags.IsEnabled() {
		if draw.StateFlags&4 != 0 {
			backCl = draw.SelectedColor()
		} else if draw.StateFlags&2 != 0 {
			borderCl = draw.HighlightColor()
		}
	} else {
		backCl = draw.DisabledColor()
	}
	if borderCl.Color32() != noxcolor.Transparent32RGBA5551 {
		r.DrawBorder(x, y, win.SizeVal.X, win.SizeVal.Y, borderCl)
	}
	if backCl.Color32() != noxcolor.Transparent32RGBA5551 {
		r.DrawRectFilledOpaque(x+1, y+1, win.SizeVal.X-2, win.SizeVal.Y-2, backCl)
	}
	text := draw.Text()
	textCl := draw.TextColor()
	if text == "" || textCl.Color32() == noxcolor.Transparent32RGBA5551 {
		return 1
	}
	x2 := x + win.SizeVal.X/2
	y2 := y + win.SizeVal.Y/2
	if win.Flags.Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	defer r.SetTextSmooting(false)
	font := draw.Font()
	tw := r.GetStringSizeWrapped(font, text, 0).X
	th := r.FontHeight(font)
	pt := image.Pt(x2-tw/2, y2-th/2)
	r.Data().SetTextColor(textCl)
	r.DrawStringWrapped(font, text, image.Rectangle{Min: pt, Max: pt.Add(image.Pt(win.SizeVal.X, 0))})
	return 1
}

func drawButtonWithImage_4A8380(win *Window, draw *WindowData) int {
	g := win.GUI()
	r := g.Render()
	fgImg := r.Bag.AsImage(draw.EnImageHnd)
	bgImg := r.Bag.AsImage(draw.BgImageHnd)
	pos := win.GlobalPos()
	x, y := pos.X, pos.Y
	if win.Flags.IsEnabled() {
		if draw.StateFlags&4 != 0 {
			fgImg = r.Bag.AsImage(draw.SelImageHnd)
		} else if draw.StateFlags&2 != 0 {
			fgImg = r.Bag.AsImage(draw.HlImageHnd)
		}
	} else {
		bgImg = r.Bag.AsImage(draw.DisImageHnd)
	}
	if bgImg != nil {
		r.DrawImage16(bgImg, image.Pt(x+win.DrawData().ImgPtVal.X, y+win.DrawData().ImgPtVal.Y))
	}
	if fgImg != nil {
		r.DrawImage16(fgImg, image.Pt(x+win.DrawData().ImgPtVal.X, y+win.DrawData().ImgPtVal.Y))
	}
	text := draw.Text()
	textCl := draw.TextColor()
	if text == "" || textCl.Color32() == noxcolor.Transparent32RGBA5551 {
		return 1
	}
	x += win.SizeVal.X / 2
	y += win.SizeVal.Y / 2
	if win.Flags.Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	defer r.SetTextSmooting(false)
	font := draw.Font()
	tw := r.GetStringSizeWrapped(font, text, 0).X
	th := r.FontHeight(font)
	pt := image.Pt(x-tw/2, y-th/2)
	r.Data().SetTextColor(textCl)
	r.DrawStringWrapped(font, text, image.Rectangle{Min: pt, Max: pt.Add(image.Pt(win.SizeVal.X, 0))})
	return 1
}
