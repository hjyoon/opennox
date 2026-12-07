package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// This is a scalar 16-byte record. Window, owner and thumb pointers are typed
// native fields on gui.Window, never appended to this record as DWORDs.
type game3SliderData struct {
	Min   int32   // PE32 +0x00. Signed minimum set at 004B512C.
	Max   int32   // PE32 +0x04. Signed maximum set at 004B512E.
	Scale float32 // PE32 +0x08. Pixels per unit stored at 004B5150.
	Value int32   // PE32 +0x0C. Current value stored at 004B517A.
}

func game3Slider(w *gui.Window) *game3SliderData {
	if w == nil {
		return nil
	}
	return (*game3SliderData)(w.WidgetData)
}
func sliderWidgetEvent(w *gui.Window, e int, a, b uintptr) uintptr {
	if w == nil {
		return 0
	}
	r := w.DispatchWindowMessage(gui.AsWindowEvent(e, a, b))
	if r == nil {
		return 0
	}
	return r.EventRespC()
}
func game3SliderInput(win *gui.Window, vertical bool, event int, firstWord, secondWord uintptr) int32 {
	return int32(gui.EventRespInt(gui.HandleSliderInput_4B4860(win, vertical, uint32(event), uint32(firstWord), uint32(secondWord))))
}

func game3SliderPre(win *gui.Window, vertical bool, event int, firstWord, secondWord uintptr) int32 {
	if win == nil {
		return 0
	}
	if event == 2 {
		alloc.FreeWithCRT(win.WidgetData)
		win.WidgetData = nil
		return 0
	}
	state := game3Slider(win)
	if state == nil {
		return 0
	}
	switch event {
	case gui.EventSliderSetValue:
		gui.SetSliderValue_4B5167(win, vertical, false, int32(firstWord))
	case gui.EventSliderSetRange:
		gui.SetSliderRange_4B5124(win, vertical, false, int32(firstWord), int32(secondWord))
	case gui.EventControlActivated:
		if vertical {
			owner := win.DrawData().Window
			owner.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventSliderCommitted, win.C(), uintptr(uint32(state.Value))))
		}
	case gui.EventWindowFocus:
		return int32(gui.EventRespInt(gui.HandleSliderFocus_4B5038(win, uint32(firstWord))))
	case gui.EventControlHeld:
		gui.HandleSliderTrackPosition_4B507B(win, vertical, uint32(secondWord))
	}
	return 0
}

func game3SliderInstall(w *gui.Window, vertical bool) int32 {
	if w == nil {
		return 0
	}
	image := uint32(w.Flags)&0x80 != 0
	var input gui.WindowFunc
	var draw gui.WindowDrawFunc
	if vertical {
		input = func(win *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
			ev := e.EventCode()
			a, b := e.EventArgsC()
			return gui.RawEventResp(game3SliderInput(win, true, ev, a, b))
		}
		draw = func(win *gui.Window, d *gui.WindowData) int {
			if image {
				return 1
			}
			return int(game3SliderDraw(win, d, true, false))
		}
	} else {
		input = func(win *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
			ev := e.EventCode()
			a, b := e.EventArgsC()
			return gui.RawEventResp(game3SliderInput(win, false, ev, a, b))
		}
		draw = func(win *gui.Window, d *gui.WindowData) int {
			return int(game3SliderDraw(win, d, false, image))
		}
	}
	w.SetAllFuncs(input, draw, nil)
	return 0
}

func game3SliderDraw(w *gui.Window, d *gui.WindowData, vertical, usesImage bool) int32 {
	if w == nil || d == nil {
		return 1
	}
	if !usesImage {
		if vertical {
			return int32(gui.DrawVerticalColorSliderTrack_4B5540(w, d))
		}
		return int32(gui.DrawHorizontalColorSliderTrack_4B51E0(w, d))
	}
	handle := d.BgImageHnd
	if !w.GetFlags().IsEnabled() {
		handle = d.DisImageHnd
	}
	if handle != nil {
		position := w.GlobalPos()
		render := GetClient().R2()
		render.DrawImageAt(render.GetBag().AsImage(handle), image.Pt(int(int32(position.X)), int(int32(position.Y))))
	}
	return 1
}

func createGame3SliderThumb(parent *gui.Window, flags gui.StatusFlags, src *gui.WindowData) *gui.Window {
	return gui.CreateSliderThumb_4B5640(parent, flags, src)
}

func newGame3Slider(parent *gui.Window, flags gui.StatusFlags, x, y, width, height int32, draw *gui.WindowData, values *game3SliderData) *gui.Window {
	if draw == nil || values == nil {
		return nil
	}
	vertical := draw.Style&0x10 == 0
	if vertical && draw.Style&8 == 0 {
		return nil
	}
	var g *gui.GUI
	if parent != nil {
		g = parent.GUI()
	} else if front := GetClient(); front != nil && front.Cli() != nil {
		g = front.Cli().GUI
	}
	if g == nil {
		return nil
	}
	pre := func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		a, b := event.EventArgsC()
		return gui.RawEventResp(game3SliderPre(win, vertical, event.EventCode(), a, b))
	}
	win := g.NewWindowRaw(parent, flags|0x100, int(x), int(y), int(width), int(height), pre)
	if win == nil {
		return nil
	}
	game3SliderInstall(win, vertical)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)
	createGame3SliderThumb(win, flags|0x100, draw)
	if values.Max == values.Min {
		values.Max = values.Min + 1
	}
	extent := width - 10
	if vertical {
		extent = height - 10
	}
	values.Scale = float32(float64(extent) / float64(values.Max-values.Min))
	data, free := alloc.New(game3SliderData{})
	if data == nil {
		win.Destroy()
		return nil
	}
	*data = *values
	win.WidgetData = unsafe.Pointer(data)
	win.AddCleanup(func() {
		if win.WidgetData == unsafe.Pointer(data) {
			free()
			win.WidgetData = nil
		}
	})
	return win
}
