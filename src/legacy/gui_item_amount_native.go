package legacy

/*
#include "GAME2_1.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "client__gui__window.h"
#include "noxstring.h"

_Static_assert(sizeof(nox_gui_item_amount_callback_t) == sizeof(uintptr_t),
	"item-amount callback must occupy one native pointer slot");
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

var itemAmountProc = struct{ pointer, draw, controls unsafe.Pointer }{
	C.sub_4BFDD0, C.sub_4C0030, C.sub_4C01C0,
}

var (
	_ [unsafe.Sizeof(itemAmountAttributes{}) - C.sizeof_nox_modifier_attrs_t]struct{}
	_ [C.sizeof_nox_modifier_attrs_t - unsafe.Sizeof(itemAmountAttributes{})]struct{}
)

func nativeItemAmountAction(callback C.nox_gui_item_amount_callback_t) itemAmountAction {
	if callback == nil {
		return itemAmountAction{}
	}
	return itemAmountAction{
		identity: unsafe.Pointer(callback),
		run: func(pos *ntype.Point32, id, thing, amount, extra uint32) {
			callItemAmountCallback(callback, (*C.int2)(unsafe.Pointer(pos)), C.uint32_t(id), C.uint32_t(thing), C.uint32_t(amount), C.uint32_t(extra))
		},
	}
}

//export nox_gui_item_amount_state
func nox_gui_item_amount_state(amount, maxAmount *C.uint32_t) C.int {
	active, current, limit := Nox_gui_itemAmountState()
	if amount != nil {
		*amount = C.uint32_t(current)
	}
	if maxAmount != nil {
		*maxAmount = C.uint32_t(limit)
	}
	return C.int(bool2int(active))
}

//export nox_gui_item_amount_copy_attrs
func nox_gui_item_amount_copy_attrs(item *nox_drawable, attrs *C.nox_item_amount_const_attrs_t) {
	copyItemAmountAttributes(asDrawable(item), (*itemAmountAttributes)(unsafe.Pointer(attrs)))
}

//export nox_gui_item_amount_call_callback
func nox_gui_item_amount_call_callback(callback C.nox_gui_item_amount_callback_t, pos *C.int2, amount C.uint32_t) {
	callItemAmountAction(nativeItemAmountAction(callback), (*ntype.Point32)(unsafe.Pointer(pos)), uint32(amount))
}

//export sub_4BFD40
func sub_4BFD40() { toggleItemAmount_4BFD40() }

//export sub_4BFDD0
func sub_4BFDD0(win *nox_window, event C.int, packed, unused C.uintptr_t) C.int {
	return C.int(itemAmountPointerEvent_4BFDD0(asWindow(win), int32(event), uintptr(packed)))
}

//export sub_4BFE40
func sub_4BFE40() C.int { return C.int(ItemAmountCancel4BFE40()) }

//export nox_gui_itemAmount_init_4BFEF0
func nox_gui_itemAmount_init_4BFEF0() C.int { return C.int(Nox_gui_itemAmount_init_4BFEF0()) }

//export sub_4C0030
func sub_4C0030(win *nox_window, draw unsafe.Pointer) C.int {
	return C.int(drawItemAmountDialog_4C0030(asWindow(win)))
}

//export sub_4C01C0
func sub_4C01C0(win *nox_window, event C.int, control *nox_window, arg C.uintptr_t) C.int {
	HandleItemAmountButton_4C01C0(asWindow(win), int(event), asWindow(control), uintptr(arg))
	return 0
}

//export nox_gui_itemAmount_free_4C03E0
func nox_gui_itemAmount_free_4C03E0() { Nox_gui_itemAmount_free_4C03E0() }

//export nox_gui_itemAmountDialog_4C0430
func nox_gui_itemAmountDialog_4C0430(title *wchar2_t, x, y C.int, id, thing C.uint32_t, attrs *C.nox_item_amount_const_attrs_t, maximum, extra C.uint32_t, accept, cancel C.nox_gui_item_amount_callback_t) C.int {
	openItemAmount((*uint16)(unsafe.Pointer(title)), int32(x), int32(y), uint32(id), uint32(thing),
		(*itemAmountAttributes)(unsafe.Pointer(attrs)), uint32(maximum), uint32(extra), nativeItemAmountAction(accept), nativeItemAmountAction(cancel))
	return 0
}

//export sub_4C0560
func sub_4C0560(x, y C.int) C.int { return C.int(positionItemAmount_4C0560(int32(x), int32(y))) }

//export sub_4C05F0
func sub_4C05F0(priceMode, unitPrice C.int) C.int {
	return C.int(itemAmountSetPrice_4C05F0(int32(priceMode), int32(unitPrice)))
}
