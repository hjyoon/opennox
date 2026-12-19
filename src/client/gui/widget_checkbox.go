package gui

import (
	"image"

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
	return handleControlCaptionAndFocus(win, e)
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
			if e.pressWord() == KeyPressWord {
				notifyControlPointer(win, EventControlActivated, 0)
				win.DrawData().StateFlags ^= controlStateSelected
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
			if win.DrawData().StateFlags&controlStateHighlighted == 0 {
				return RawEventResp(0)
			}
			packedPosition, _ := e.EventArgsC()
			notifyControlPointer(win, EventControlActivated, packedPosition)
			win.DrawData().StateFlags ^= controlStateSelected
			return RawEventResp(1)
		case input.NOX_MOUSE_LEFT_PRESSED:
			packedPosition, _ := e.EventArgsC()
			notifyControlPointer(win, EventControlHeld, packedPosition)
			return RawEventResp(1)
		default:
			return RawEventResp(0)
		}
	default:
		if handleControlHover(win, e) {
			return RawEventResp(1)
		}
		return RawEventResp(0)
	}
}

// drawCheckboxWithoutImage_4A8EA0 draws the checkbox frame and caption.
// GAME.EXE PE32 file offset 0x0A8EA0.
func drawCheckboxWithoutImage_4A8EA0(win *Window, draw *WindowData) int {
	g := win.GUI()
	r := g.Render()
	borderColor := draw.EnColorVal
	backgroundColor := draw.BgColorVal
	pos := win.GlobalPos()
	x, y := pos.X, pos.Y
	if win.Flags.IsEnabled() {
		if draw.StateFlags&controlStateHighlighted != 0 {
			borderColor = draw.HlColorVal
		}
	} else {
		backgroundColor = draw.DisColorVal
	}
	x1 := x + 4
	y1 := y + win.SizeVal.Y/2 - 5
	if setControlPrimitiveColor(r, backgroundColor) {
		r.DrawRectFilledOpaque(x, y, win.SizeVal.X, win.SizeVal.Y, r.Data().Color2())
	}
	if setControlPrimitiveColor(r, borderColor) {
		r.DrawBorder(x1, y1, 10, 10, r.Data().Color2())
	}
	if draw.StateFlags&controlStateSelected != 0 && setControlPrimitiveColor(r, draw.SelColorVal) {
		r.DrawRectFilledOpaque(x1+1, y1+1, 8, 8, r.Data().Color2())
		if setControlPrimitiveColor(r, borderColor) {
			r.DrawVector(image.Pt(x1, y1), image.Pt(9, 9), r.Data().Color2())
			r.DrawVector(image.Pt(x1, y1+9), image.Pt(9, -9), r.Data().Color2())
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
	r := win.GUI().Render()
	pos := win.GlobalPos()
	box := pos.Add(image.Pt(4, win.SizeVal.Y/2-5))
	drawToggleControlImages(win, draw, win.DrawData(), box)
	if draw.TextColorVal == noxcolor.Transparent32RGBA5551 {
		return 1
	}
	face := draw.Font()
	labelPosition := box.Add(image.Pt(16, 5-r.FontHeight(face)/2))
	if win.Flags.Has(StatusSmoothText) {
		r.SetTextSmooting(true)
	}
	defer r.SetTextSmooting(false)
	r.Data().SetTextColor(noxcolor.RGBA5551(draw.TextColorVal))
	r.DrawStringWrappedUTF16(face, draw.text[:], image.Rectangle{Min: labelPosition, Max: labelPosition.Add(image.Pt(win.SizeVal.X, 0))}, noxrender.TextPlain)
	return 1
}
