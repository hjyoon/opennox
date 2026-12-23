package legacy

/*
#include "game3_widgets_native.h"
typedef const nox_scrollListBox_data nox_const_scroll_list_data;
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

func game3ListData(w *C.nox_window) *gui.ScrollListBoxData {
	if w == nil {
		return nil
	}
	return (*gui.ScrollListBoxData)(w.widget_data)
}

//export nox_xxx_wndListBoxFirstVisible
func nox_xxx_wndListBoxFirstVisible(w *C.nox_window) C.int {
	return C.int(gui.FirstVisibleListRow_4A4800(game3ListData(w)))
}

//export sub_4A4800
func sub_4A4800(d *C.nox_const_scroll_list_data) C.int {
	return C.int(gui.FirstVisibleListRow_4A4800((*gui.ScrollListBoxData)(unsafe.Pointer(d))))
}

//export nox_xxx_wndListBox_4A2D10
func nox_xxx_wndListBox_4A2D10(w *C.nox_window, delta, update C.int) C.int {
	d := game3ListData(w)
	if d == nil || d.Items == nil || d.ItemCount > d.Capacity {
		return 0
	}
	return C.int(gui.EventRespInt(gui.UpdateListBoxScroll_4A2D10(d, int32(delta), update != 0)))
}

//export nox_xxx_wndListBox_4A3A70
func nox_xxx_wndListBox_4A3A70(w *C.nox_window) C.int {
	d := game3ListData(w)
	if d == nil || d.Items == nil || d.ItemCount > d.Capacity {
		return 0
	}
	d.ReflowRows_4A3A70(false)
	return nox_xxx_wndListBox_4A2D10(w, 0, 1)
}

//export nox_xxx_wndListBoxAddLine_4A3AC0
func nox_xxx_wndListBoxAddLine_4A3AC0(text *C.wchar2_t, color C.int, w *C.nox_window) C.int {
	d := game3ListData(w)
	if d == nil || d.Items == nil || d.InsertIndex >= d.Capacity || d.ItemCount >= d.Capacity {
		return 0
	}
	item := &d.AllocatedRows()[d.InsertIndex]
	item.TextColor = uint32(w.draw_data.text_color)
	if packed, ok := DefaultListBoxColor_85B480(int(color)); ok {
		item.TextColor = packed
	}
	gui.StoreInsertedListBoxText_4A3B43(item, nil, (*uint16)(unsafe.Pointer(text)))
	var height C.int
	if uint32(w.flags)&0x4000 != 0 {
		height = C.int(nox_xxx_guiFontHeightMB_43F320(w.draw_data.font))
	} else {
		width := d.RowWrapWidth_4A3ACD(int(w.width))
		nox_xxx_drawGetStringSize_43F840(w.draw_data.font, (*C.wchar2_t)(unsafe.Pointer(&item.Text[0])), nil, &height, int32(width))
	}
	item.LineHeight = (item.LineHeight & 0xffffff00) | uint32(uint8(height))
	d.InsertIndex++
	d.ItemCount++
	return nox_xxx_wndListBox_4A3A70(w)
}

//export sub_4A3090
func sub_4A3090(raw *C.short, index C.int) *C.short {
	d := (*gui.ScrollListBoxData)(unsafe.Pointer(raw))
	if d == nil || d.SelectedIndices == nil || index < 0 || int(index) >= int(d.Capacity) {
		return raw
	}
	gui.RemoveListBoxSelectionEntry_4A3090(d.SelectionSlots(), int(index))
	return raw
}

//export nox_xxx_wndListboxProcWithoutData10_4A28E0
func nox_xxx_wndListboxProcWithoutData10_4A28E0(w *C.nox_window, e C.int, a, b C.uintptr_t) C.int {
	return C.int(guiEventRespC(gui.ScrollListBoxInput_4A28E0(asWindow(w), gui.AsWindowEvent(int(e), uintptr(a), uintptr(b)), false)))
}

//export nox_xxx_wndListboxProcWithData10_4A2DE0
func nox_xxx_wndListboxProcWithData10_4A2DE0(w *C.nox_window, e C.int, a, b C.uintptr_t) C.int {
	return C.int(guiEventRespC(gui.ScrollListBoxInput_4A28E0(asWindow(w), gui.AsWindowEvent(int(e), uintptr(a), uintptr(b)), true)))
}

//export nox_xxx_wndListboxProcPre_4A30D0
func nox_xxx_wndListboxProcPre_4A30D0(w *C.nox_window, e C.uint, a, b C.uintptr_t) C.uintptr_t {
	return guiEventRespC(gui.ScrollListBoxProcPre(asWindow(w), gui.AsWindowEvent(int(e), uintptr(a), uintptr(b))))
}

//export nox_xxx_wndListboxInit_4A3C00
func nox_xxx_wndListboxInit_4A3C00(w *C.nox_window, options *C.nox_scrollListBox_data) {
	if w == nil {
		return
	}
	win := asWindow(w)
	if options != nil {
		gui.ScrollListBoxInitWithSelectionMode(win, options.field_4 != 0)
		return
	}
	gui.ScrollListBoxInit(win)
}

func game3ListDraw(w *C.nox_window, d *C.nox_window_data, imageBacked bool) C.int {
	if w == nil || d == nil {
		return 1
	}
	data := game3ListData(w)
	if data == nil || data.ItemCount > data.Capacity {
		return 1
	}
	return C.int(gui.ScrollListBoxDrawLegacy(asWindow(w), asWindowData(d), imageBacked))
}

//export nox_xxx_wndListboxDrawNoImage_4A3C50
func nox_xxx_wndListboxDrawNoImage_4A3C50(w *C.nox_window, d *C.nox_window_data) C.int {
	return game3ListDraw(w, d, false)
}

//export nox_xxx_wndListboxDrawWithImage_4A3FC0
func nox_xxx_wndListboxDrawWithImage_4A3FC0(w *C.nox_window, d *C.nox_window_data) C.int {
	return game3ListDraw(w, d, true)
}
