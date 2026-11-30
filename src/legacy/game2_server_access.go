package legacy

/*
#include "game2_server_bridge.h"
*/
import "C"
import (
	"unsafe"
)

var serverAccessState = (*C.nox_gui_server_access_state)(unsafe.Pointer(serverAccessWindows))

var (
	_ [unsafe.Sizeof(serverAccessWindowState{})]byte               = [C.sizeof_nox_gui_server_access_state]byte{}
	_ [unsafe.Offsetof(serverAccessWindowState{}.active_list)]byte = [unsafe.Offsetof(C.nox_gui_server_access_state{}.active_list)]byte{}
)

//export nox_gui_server_access_storage
func nox_gui_server_access_storage() *C.nox_gui_server_access_state { return serverAccessState }

//export nox_xxx_guiServerAccessLoad_4541D0
func nox_xxx_guiServerAccessLoad_4541D0(parent *C.nox_window) *C.nox_window {
	s := serverAccessState
	if s.root != nil {
		return nil
	}
	lang := int(C.nox_strman_get_lang_code())
	if C.int(nox_xxx_guiFontHeightMB_43F320(nil)) > 10 {
		lang = 2
	}
	path := (*C.char)(g2ServerPointerSlot(0x587000, uintptr(127824+4*lang)))
	s.root = nox_new_window_from_file(path, unsafe.Pointer(C.nox_xxx_windowAccessProc_454BA0))
	if s.root == nil {
		return nil
	}
	nox_draw_setTabWidth_43FE20(100)
	sub_46B120(s.root, parent)
	s.wnd_10102 = g2ServerChild(s.root, 10102)
	s.wnd_10103 = g2ServerChild(s.root, 10103)
	s.wnd_10104 = g2ServerChild(s.root, 10104)
	s.wnd_10105 = g2ServerChild(s.root, 10105)
	s.wnd_10109 = g2ServerChild(s.root, 10109)
	s.wnd_10111 = g2ServerChild(s.root, 10111)
	s.wnd_10112 = g2ServerChild(s.root, 10112)
	s.wnd_10113 = g2ServerChild(s.root, 10113)
	s.wnd_10123 = g2ServerChild(s.root, 10123)
	s.wnd_10125 = g2ServerChild(s.root, 10125)
	s.wnd_10126 = g2ServerChild(s.root, 10126)
	s.wnd_10127 = g2ServerChild(s.root, 10127)
	s.wnd_10128 = g2ServerChild(s.root, 10128)
	s.wnd_10129 = g2ServerChild(s.root, 10129)
	s.wnd_10130 = g2ServerChild(s.root, 10130)
	s.wnd_10131 = g2ServerChild(s.root, 10131)
	s.wnd_10132 = g2ServerChild(s.root, 10132)
	s.wnd_10133 = g2ServerChild(s.root, 10133)
	s.wnd_10200 = g2ServerChild(s.root, 10200)
	slider := loadImageHandle("UISlider")
	lit := loadImageHandle("UISliderLit")
	for _, row := range []struct {
		list            *C.nox_window
		thumb, up, down int
	}{{s.wnd_10109, 10190, 10188, 10189}, {s.wnd_10105, 10187, 10185, 10186}, {s.wnd_10200, 10203, 10201, 10202}} {
		d := g2ServerList(row.list)
		thumb, up, down := g2ServerChild(s.root, row.thumb), g2ServerChild(s.root, row.up), g2ServerChild(s.root, row.down)
		if thumb.field_100 != nil {
			thumb.field_100.width = 16
			thumb.field_100.height = 10
		}
		C.sub_4B5700(thumb, nil, nil, unsafe.Pointer(slider), unsafe.Pointer(lit), unsafe.Pointer(lit))
		nox_xxx_wnd_46B280(thumb, row.list)
		nox_xxx_wnd_46B280(up, row.list)
		nox_xxx_wnd_46B280(down, row.list)
		d.Field_9 = unsafe.Pointer(thumb)
		d.Field_7 = unsafe.Pointer(up)
		d.Field_8 = unsafe.Pointer(down)
	}
	sub_454740()
	sub_454640()
	if g2ServerGame(1) {
		nox_xxx_wndSetDrawFn_46B340(s.root, unsafe.Pointer(C.sub_454A90))
	}
	C.nox_xxx_wndRetNULL_46A8A0()
	return s.root
}

//export sub_454A90
func sub_454A90(w *C.nox_window, d *C.nox_window_data) C.int {
	return C.int(drawServerAccessTab(asWindow(w), asWindowData(d)))
}

//export nox_xxx_windowAccessProc_454BA0
func nox_xxx_windowAccessProc_454BA0(unused1 *C.nox_window, event C.int, a, b C.uintptr_t) C.int {
	handleServerAccessEvent(int(event), uintptr(a), uintptr(b))
	return 0
}

//export sub_455770
func sub_455770() C.int { return C.int(bool2int(serverAccessHasRemoteSelection())) }

//export sub_4557D0
func sub_4557D0(destroy C.int) C.int {
	return C.int(clearServerAccessWindows(int32(destroy)))
}

//export sub_455800
func sub_455800() *C.int {
	refreshServerAccessUI455800()
	return nil
}

//export sub_455920
func sub_455920(name *C.wchar2_t) C.int {
	return C.int(addServerAccessPlayer((*uint16)(unsafe.Pointer(name))))
}

//export sub_455950
func sub_455950(name *C.wchar2_t) { Sub_455950((*uint16)(unsafe.Pointer(name))) }

//export sub_4559B0
func sub_4559B0(name *C.wchar2_t) C.int {
	return C.int(findServerAccessPlayer((*uint16)(unsafe.Pointer(name))))
}
