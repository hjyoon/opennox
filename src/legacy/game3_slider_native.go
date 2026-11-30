package legacy

/*
#include "game3_widgets_native.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

func game3WidgetEvent(w *C.nox_window, event int, a, b uintptr) uintptr {
	return sliderWidgetEvent(asWindow(w), event, a, b)
}

//export sub_4B4860
func sub_4B4860(w *C.nox_window, e C.int, a, b C.uintptr_t) C.int {
	return C.int(game3SliderInput(asWindow(w), false, int(e), uintptr(a), uintptr(b)))
}

//export nox_xxx_wndScrollBoxDraw_4B4BA0
func nox_xxx_wndScrollBoxDraw_4B4BA0(w *C.nox_window, e C.int, a, b C.uintptr_t) C.int {
	return C.int(game3SliderInput(asWindow(w), true, int(e), uintptr(a), uintptr(b)))
}

//export sub_4B5010
func sub_4B5010(w *C.nox_window, e C.int, a, b C.uintptr_t) C.int {
	return C.int(game3SliderPre(asWindow(w), false, int(e), uintptr(a), uintptr(b)))
}

//export nox_xxx_wndScrollBoxProc_4B5320
func nox_xxx_wndScrollBoxProc_4B5320(w *C.nox_window, e C.int, a, b C.uintptr_t) C.int {
	return C.int(game3SliderPre(asWindow(w), true, int(e), uintptr(a), uintptr(b)))
}

//export sub_4B51A0
func sub_4B51A0(w *C.nox_window) C.int { return C.int(game3SliderInstall(asWindow(w), false)) }

//export nox_xxx_wndScrollBoxSetAllFn_4B5500
func nox_xxx_wndScrollBoxSetAllFn_4B5500(w *C.nox_window) C.int {
	return C.int(game3SliderInstall(asWindow(w), true))
}

//export sub_4B51E0
func sub_4B51E0(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(game3SliderDraw(asWindow(w), asWindowData(d), false, false))
}

//export sub_4B52C0
func sub_4B52C0(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(game3SliderDraw(asWindow(w), asWindowData(d), false, true))
}

//export nox_xxx_wndScrollBoxDraw_4B5540
func nox_xxx_wndScrollBoxDraw_4B5540(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(game3SliderDraw(asWindow(w), asWindowData(d), true, false))
}

//export nox_xxx_wndScrollBoxDraw_4B5620
func nox_xxx_wndScrollBoxDraw_4B5620(w *C.nox_window, d *C.nox_window_data) C.int { return 1 }

//export nox_xxx_wndScrollBoxButtonCreate_4B5640
func nox_xxx_wndScrollBoxButtonCreate_4B5640(parent *C.nox_window, flags C.int, src *C.nox_window_data) *C.nox_window {
	return (*C.nox_window)(createGame3SliderThumb(asWindow(parent), gui.StatusFlags(flags), asWindowData(src)).C())
}

//export nox_gui_newSlider_4B4EE0
func nox_gui_newSlider_4B4EE0(parent *C.nox_window, flags, x, y, width, height C.int, draw *C.nox_window_data, opts *C.float) *C.nox_window {
	return (*C.nox_window)(newGame3Slider(asWindow(parent), gui.StatusFlags(flags), int32(x), int32(y), int32(width), int32(height),
		asWindowData(draw), (*game3SliderData)(unsafe.Pointer(opts))).C())
}
