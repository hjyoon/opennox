package gui

import (
	"image"

	noxcolor "github.com/opennox/libs/color"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/noxrender"
)

const (
	controlStateHighlighted uint32 = 0x2
	controlStateSelected    uint32 = 0x4
)

func notifyControlPointer(win *Window, code int, value uintptr) {
	win.DrawData().Window.DispatchWindowMessage(AsWindowPointerEvent(code, win.C(), value))
}

func notifyControlFocus(win *Window, focus WindowFocus) WindowEventResp {
	// GAME.EXE 0046B0A0 reads the ID DWORD even during destroy-time focus loss.
	win.DrawData().Window.DispatchWindowMessage(AsWindowEvent(EventControlFocusChanged, uintptr(focus), uintptr(uint32(win.id))))
	return RawEventResp(1)
}

func handleControlCaptionAndFocus(win *Window, event WindowEvent) WindowEventResp {
	switch event := event.(type) {
	case WindowFocus:
		if !event.Focused() {
			win.DrawData().StateFlags &^= controlStateHighlighted
		}
		return notifyControlFocus(win, event)
	case *StaticTextSetText:
		win.DrawData().setControlCaption_4A9261(event)
	}
	return RawEventResp(0)
}

func handleControlHover(win *Window, event WindowEvent) bool {
	code := event.EventCode()
	if code != EventMouseEnter && code != EventMouseLeave {
		return false
	}
	draw := win.DrawData()
	if draw.Style.Has(StyleMouseTrack) {
		entering := code == EventMouseEnter
		draw.SetStateFlags(controlStateHighlighted, entering)
		position, _ := event.EventArgsC()
		if entering {
			notifyControlPointer(win, EventControlMouseEnter, position)
			win.Focus()
		} else {
			notifyControlPointer(win, EventControlMouseLeave, position)
		}
	}
	return true
}

func setControlPrimitiveColor(render *noxrender.NoxRender, word uint32) bool {
	if word == noxcolor.Transparent32RGBA5551 {
		return false
	}
	render.Data().SetColor2Packed(word)
	return true
}

func controlImageLayers(render *noxrender.NoxRender, draw *WindowData, enabled bool) (background, overlay *noxrender.Image) {
	backgroundHandle, overlayHandle := draw.BgImageHnd, draw.EnImageHnd
	if !enabled {
		backgroundHandle = draw.DisImageHnd
	} else if draw.StateFlags&controlStateHighlighted != 0 {
		overlayHandle = draw.HlImageHnd
	}
	return render.Bag.AsImage(backgroundHandle), render.Bag.AsImage(overlayHandle)
}

func drawControlImageLayer(render *noxrender.NoxRender, img *noxrender.Image, origin image.Point, offsets *WindowData) {
	if img != nil {
		render.DrawImage16(img, origin.Add(offsets.ImgPtVal))
	}
}

// Checkbox and radio callbacks read the selected bit and image after drawing
// the background, using each widget's source for the live image offsets.
func drawToggleControlImages(win *Window, draw, offsets *WindowData, origin image.Point) {
	render := win.GUI().Render()
	background, overlay := controlImageLayers(render, draw, win.Flags.IsEnabled())
	drawControlImageLayer(render, background, origin, offsets)
	if draw.StateFlags&controlStateSelected != 0 {
		overlay = render.Bag.AsImage(draw.SelImageHnd)
	}
	drawControlImageLayer(render, overlay, origin, offsets)
}

func drawControlCaption(render *noxrender.NoxRender, draw *WindowData, face font.Face, pos image.Point, width int) {
	render.Data().SetTextColorPacked(draw.TextColorVal)
	bounds := image.Rectangle{Min: pos, Max: pos.Add(image.Pt(width, 0))}
	render.DrawStringWrappedUTF16(face, draw.text[:], bounds, noxrender.TextPlain)
}
