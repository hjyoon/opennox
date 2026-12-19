package gui

import (
	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/noxrender"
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
			win.DrawData().StateFlags &^= 0x2
		}
		return notifyControlFocus(win, event)
	case *StaticTextSetText:
		win.DrawData().setControlCaption_4A9261(event)
	}
	return RawEventResp(0)
}

func setControlPrimitiveColor(render *noxrender.NoxRender, word uint32) bool {
	if word == noxcolor.Transparent32RGBA5551 {
		return false
	}
	render.Data().SetColor2Packed(word)
	return true
}
