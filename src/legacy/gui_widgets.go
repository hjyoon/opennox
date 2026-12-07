package legacy

/*
#include "GAME2_2.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "client__gui__gadgets__listbox.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

var _ = [1]struct{}{}[unsafe.Sizeof(C.nox_scrollListBox_item{})-unsafe.Sizeof(gui.ScrollListBoxItem{})]
var _ = [1]struct{}{}[unsafe.Sizeof(C.nox_scrollListBox_data{})-unsafe.Sizeof(gui.ScrollListBoxData{})]
var _ = [1]struct{}{}[1056-unsafe.Sizeof(gui.EntryFieldData{})]

//export nox_gui_newStaticText_489300
func nox_gui_newStaticText_489300(par *nox_window, status C.int, px, py, w, h C.int, draw *C.nox_window_data, data *C.nox_staticText_data) *nox_window {
	return (*nox_window)(GetClient().Cli().GUI.NewStaticTextRaw(asWindow(par), gui.StatusFlags(status), int(px), int(py), int(w), int(h), asWindowData(draw), (*gui.StaticTextData)(unsafe.Pointer(data))).C())
}

//export nox_xxx_wndStaticDrawNoImage_488D00
func nox_xxx_wndStaticDrawNoImage_488D00(win *nox_window, draw *C.nox_window_data) int32 {
	return int32(gui.StaticTextDrawNoImage(asWindow(win), asWindowData(draw)))
}

//export nox_gui_newButtonOrCheckbox_4A91A0
func nox_gui_newButtonOrCheckbox_4A91A0(parent *nox_window, flags, x, y, width, height C.int, draw *C.nox_window_data) *nox_window {
	return (*nox_window)(NewButtonOrCheckbox(asWindow(parent), gui.StatusFlags(flags), int(x), int(y), int(width), int(height), asWindowData(draw)).C())
}

//export sub_4B5700
func sub_4B5700(container *nox_window, background, disabled, enabled, selected, highlight unsafe.Pointer) {
	gui.SetChildButtonImages_4B5700(
		asWindow(container),
		noxrender.ImageHandle(background),
		noxrender.ImageHandle(disabled),
		noxrender.ImageHandle(enabled),
		noxrender.ImageHandle(selected),
		noxrender.ImageHandle(highlight),
	)
}

//export nox_xxx_wndButtonProc_4A7F50
func nox_xxx_wndButtonProc_4A7F50(win *nox_window, event, eventDataWord, eventValueWord C.int) C.int {
	return C.int(gui.EventRespInt(gui.HandleButtonInput_4A7F50(asWindow(win), gui.AsWindowEvent(int(event), uintptr(eventDataWord), uintptr(eventValueWord)))))
}

//export nox_xxx_wndButtonDrawNoImg_4A81D0
func nox_xxx_wndButtonDrawNoImg_4A81D0(win *nox_window, draw *C.nox_window_data) int32 {
	return int32(gui.DrawButtonWithoutImage_4A81D0(asWindow(win), asWindowData(draw)))
}

//export nox_gui_newScrollListBox_4A4310
func nox_gui_newScrollListBox_4A4310(par *nox_window, status, px, py, w, h C.int, draw *C.nox_window_data, tdata *C.nox_scrollListBox_data) *nox_window {
	win := Nox_gui_newScrollListBox_4A4310(asWindow(par), gui.StatusFlags(status), int(px), int(py), int(w), int(h), asWindowData(draw), (*gui.ScrollListBoxData)(unsafe.Pointer(tdata)))
	if win == nil {
		return nil
	}
	return (*nox_window)(win.C())
}

func guiEventRespC(resp gui.WindowEventResp) C.uintptr_t {
	if resp == nil {
		return 0
	}
	return C.uintptr_t(resp.EventRespC())
}

//export nox_xxx_wndListboxProc_4A28E0_go
func nox_xxx_wndListboxProc_4A28E0_go(win *nox_window, event C.int, eventDataWord, eventValueWord C.uintptr_t) C.uintptr_t {
	return guiEventRespC(gui.ScrollListBoxProc(asWindow(win), gui.AsWindowEvent(int(event), uintptr(eventDataWord), uintptr(eventValueWord))))
}

//export nox_xxx_wndListboxProcPre_4A30D0_go
func nox_xxx_wndListboxProcPre_4A30D0_go(win *nox_window, event C.int, eventDataWord, eventValueWord C.uintptr_t) C.uintptr_t {
	return guiEventRespC(gui.ScrollListBoxProcPre(asWindow(win), gui.AsWindowEvent(int(event), uintptr(eventDataWord), uintptr(eventValueWord))))
}

//export nox_xxx_wndListboxInit_4A3C00_go
func nox_xxx_wndListboxInit_4A3C00_go(win *nox_window) {
	gui.ScrollListBoxInit(asWindow(win))
}

//export nox_xxx_wndEditProc_487D70_go
func nox_xxx_wndEditProc_487D70_go(win *nox_window, event C.int, eventDataWord, eventValueWord C.uintptr_t) C.uintptr_t {
	return guiEventRespC(gui.EntryFieldProc(asWindow(win), gui.AsWindowEvent(int(event), uintptr(eventDataWord), uintptr(eventValueWord))))
}

//export nox_xxx_wndEditProcPre_488710_go
func nox_xxx_wndEditProcPre_488710_go(win *nox_window, event C.uint, eventDataWord, eventValueWord C.uintptr_t) C.uintptr_t {
	return guiEventRespC(gui.EntryFieldProcPre(asWindow(win), gui.AsWindowEvent(int(event), uintptr(eventDataWord), uintptr(eventValueWord))))
}

//export nox_xxx_wndEditDraw_488160_go
func nox_xxx_wndEditDraw_488160_go(win *nox_window, draw *C.nox_window_data) C.int {
	return C.int(gui.EntryFieldDraw(asWindow(win), asWindowData(draw)))
}

//export nox_gui_newEntryField_488500_go
func nox_gui_newEntryField_488500_go(par *nox_window, status, px, py, w, h C.int, draw *C.nox_window_data, tdata unsafe.Pointer) *nox_window {
	win := Nox_gui_newEntryField_488500(
		asWindow(par), gui.StatusFlags(status), int(px), int(py), int(w), int(h),
		asWindowData(draw), (*gui.EntryFieldData)(tdata),
	)
	if win == nil {
		return nil
	}
	return (*nox_window)(win.C())
}

func Nox_xxx_wndRadioButtonSetAllFn_4A87E0(win *gui.Window) {
	gui.RadioButtonInit(win)
}

var (
	Nox_xxx_wndRadioButtonProcPre_4A93C0 = gui.RadioButtonProcPre
)
