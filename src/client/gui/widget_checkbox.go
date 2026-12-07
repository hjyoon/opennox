package gui

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
)

func NewCheckBoxImg(g *GUI, par *Window, id uint, px, py, w, h int, text string, bg, sel, dis *noxrender.Image) *Window {
	draw, dfree := NewWindowData()
	defer dfree()
	*draw = *par.DrawData()

	draw.Window = par
	draw.Style = StyleCheckBox | StyleMouseTrack
	draw.SetHighlightColor(noxcolor.RGB5551Color(192, 128, 128))
	draw.SetTextColor(noxcolor.RGB5551Color(240, 180, 42))
	draw.SetText(text)
	draw.SetBackgroundImage(bg)
	draw.SetSelectedImage(sel)
	draw.SetDisabledImage(dis)
	draw.SetEnabledImage(nil)
	draw.SetHighlightImage(nil)
	status := StatusEnabled | StatusImage | StatusNoFocus

	win := NewCheckBoxRaw(g, par, status, px, py, w, h, draw)
	win.SetID(id)
	if par != nil {
		par.DispatchWindowMessage(WindowNewChild{ID: id})
	}
	return win
}

func NewCheckBoxRaw(g *GUI, parent *Window, status StatusFlags, px, py, w, h int, draw *WindowData) *Window {
	btn := g.NewWindowRaw(parent, status, px, py, w, h, checkboxMessageProc_4A92C0)
	if btn == nil {
		return nil
	}
	installCheckboxCallbacks_4A8E60(btn)
	if draw.Window == nil {
		draw.Window = btn
	}
	btn.CopyDrawData(draw)
	return btn
}

func checkboxMessageProc_4A92C0(win *Window, e WindowEvent) WindowEventResp {
	switch e := e.(type) {
	case WindowFocus:
		if !e {
			win.DrawData().StateFlags &^= 0x2
		}
		// TODO
		focused, _ := e.EventArgsC()
		win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlFocusChanged, focused, uintptr(win.ID())))
		return RawEventResp(1)
	case *StaticTextSetText:
		win.DrawData().setControlCaption_4A9261(e)
		return RawEventResp(0)
	default:
		return RawEventResp(0)
	}
}

func installCheckboxCallbacks_4A8E60(win *Window) {
	if !win.Flags.Has(StatusImage) {
		win.SetAllFuncs(checkboxInputProc_4A8C00, drawCheckboxWithoutImage_4A8EA0, nil)
	} else {
		win.SetAllFuncs(checkboxInputProc_4A8C00, drawCheckboxImage_4A9050, nil)
	}
}

func checkboxInputProc_4A8C00(win *Window, e WindowEvent) WindowEventResp {
	switch e := e.(type) {
	case WindowKeyPress:
		switch e.Key {
		case keybind.KeyTab, keybind.KeyRight, keybind.KeyDown, keybind.KeyUp, keybind.KeyLeft:
			return RawEventResp(1)
		case keybind.KeyEnter, keybind.KeySpace:
			if e.Pressed {
				win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlActivated, uintptr(unsafe.Pointer(win)), 0))
				win.DrawData().StateFlags ^= 4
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
			if (win.DrawData().StateFlags & 2) == 0 {
				return RawEventResp(0)
			}
			packedPosition, _ := e.EventArgsC()
			win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlActivated, uintptr(unsafe.Pointer(win)), packedPosition))
			win.DrawData().StateFlags ^= 4
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_PRESSED:
			packedPosition, _ := e.EventArgsC()
			win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlHeld, uintptr(unsafe.Pointer(win)), packedPosition))
			return RawEventResp(1)
		default:
			return RawEventResp(0)
		}
	default:
		switch e.EventCode() {
		case EventMouseEnter:
			if win.DrawData().Style.Has(StyleMouseTrack) {
				win.DrawData().StateFlags |= 0x2
				packedPosition, _ := e.EventArgsC()
				win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlMouseEnter, uintptr(unsafe.Pointer(win)), packedPosition))
				win.Focus()
			}
			return RawEventResp(1)
		case EventMouseLeave:
			if win.DrawData().Style.Has(StyleMouseTrack) {
				win.DrawData().StateFlags &^= 0x2
				packedPosition, _ := e.EventArgsC()
				win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlMouseLeave, uintptr(unsafe.Pointer(win)), packedPosition))
			}
			return RawEventResp(1)
		default:
			return RawEventResp(0)
		}
	}
}

// drawCheckboxWithoutImage_4A8EA0 draws the checkbox frame and caption.
// GAME.EXE PE32 file offset 0x0A8EA0.
func drawCheckboxWithoutImage_4A8EA0(win *Window, draw *WindowData) int {
	g := win.GUI()
	r := g.Render()
	borderCl := draw.EnabledColor()
	backCl := draw.BackgroundColor()
	pos := win.GlobalPos()
	x, y := pos.X, pos.Y
	if win.Flags.IsEnabled() {
		if draw.StateFlags&2 != 0 {
			borderCl = draw.HighlightColor()
		}
	} else {
		backCl = draw.DisabledColor()
	}
	x1 := x + 4
	y1 := y + win.SizeVal.Y/2 - 5
	if backCl.Color32() != noxcolor.Transparent32RGBA5551 {
		r.DrawRectFilledOpaque(x, y, win.SizeVal.X, win.SizeVal.Y, backCl)
	}
	if borderCl.Color32() != noxcolor.Transparent32RGBA5551 {
		r.DrawBorder(x1, y1, 10, 10, borderCl)
	}
	if draw.StateFlags&4 != 0 {
		if selCl := draw.SelectedColor(); selCl.Color32() != noxcolor.Transparent32RGBA5551 {
			r.DrawRectFilledOpaque(x1+1, y1+1, 8, 8, selCl)
			if borderCl.Color32() != noxcolor.Transparent32RGBA5551 {
				r.DrawVector(image.Pt(x1, y1), image.Pt(9, 9), borderCl)
				r.DrawVector(image.Pt(x1, y1+9), image.Pt(9, -9), borderCl)
			}
		}
	}
	if draw.TextColorVal == noxcolor.Transparent32RGBA5551 {
		return 1
	}
	face := draw.Font()
	labelPosition := image.Pt(x1+14, y1+5-r.FontHeight(face)/2)
	if win.Flags.Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	defer r.SetTextSmooting(false)
	r.Data().SetTextColor(noxcolor.RGBA5551(draw.TextColorVal))
	r.DrawStringWrappedUTF16(face, draw.text[:], image.Rectangle{Min: labelPosition, Max: labelPosition.Add(image.Pt(win.SizeVal.X, 0))}, noxrender.TextPlain)
	return 1
}

// drawCheckboxImage_4A9050 draws the checkbox sprites and caption.
// GAME.EXE PE32 file offset 0x0A9050.
func drawCheckboxImage_4A9050(win *Window, draw *WindowData) int {
	g := win.GUI()
	r := g.Render()
	overlayImage := r.Bag.AsImage(draw.EnImageHnd)
	backgroundImage := r.Bag.AsImage(draw.BgImageHnd)
	pos := win.GlobalPos()
	x := pos.X
	y := pos.Y + win.SizeVal.Y/2
	if win.Flags.IsEnabled() {
		if draw.StateFlags&2 != 0 {
			overlayImage = r.Bag.AsImage(draw.HlImageHnd)
		}
	} else {
		backgroundImage = r.Bag.AsImage(draw.DisImageHnd)
	}
	x1 := x + 4
	y1 := y - 5
	if backgroundImage != nil {
		r.DrawImage16(backgroundImage, image.Pt(x1+win.DrawData().ImgPtVal.X, y1+win.DrawData().ImgPtVal.Y))
	}
	if draw.StateFlags&0x4 != 0 {
		selectedImage := r.Bag.AsImage(draw.SelImageHnd)
		if selectedImage != nil {
			r.DrawImage16(selectedImage, image.Pt(x1+win.DrawData().ImgPtVal.X, y1+win.DrawData().ImgPtVal.Y))
		}
	} else {
		if overlayImage != nil {
			r.DrawImage16(overlayImage, image.Pt(x1+win.DrawData().ImgPtVal.X, y1+win.DrawData().ImgPtVal.Y))
		}
	}
	if draw.TextColorVal == noxcolor.Transparent32RGBA5551 {
		return 1
	}
	face := draw.Font()
	labelPosition := image.Pt(x1+16, y1+5-r.FontHeight(face)/2)
	if win.Flags.Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	defer r.SetTextSmooting(false)
	r.Data().SetTextColor(noxcolor.RGBA5551(draw.TextColorVal))
	r.DrawStringWrappedUTF16(face, draw.text[:], image.Rectangle{Min: labelPosition, Max: labelPosition.Add(image.Pt(win.SizeVal.X, 0))}, noxrender.TextPlain)
	return 1
}
