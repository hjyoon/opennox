package legacy

/*
#include "GAME1_3.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "client__gui__guishop.h"
#include "client__gui__window.h"

typedef const nox_draw_viewport_t nox_shop_const_viewport_t;

*/
import "C"

import "unsafe"

func init() {
	shopWindowEventC = unsafe.Pointer(C.sub_478480)
	shopWindowInputC = unsafe.Pointer(C.sub_478650)
	shopWindowDrawC = unsafe.Pointer(C.sub_478970)
	shopWindowOfferC = unsafe.Pointer(C.sub_478E50)
}

//export nox_client_shop_viewport_init
func nox_client_shop_viewport_init(width, height C.int) {
	initShopViewport(int32(width), int32(height))
}

//export nox_client_shop_viewport
func nox_client_shop_viewport() *C.nox_shop_const_viewport_t {
	return (*C.nox_shop_const_viewport_t)(shopStockViewport_6E0890.C())
}

//export sub_478110
func sub_478110() C.int { return C.int(InitializeShopWindow_478110()) }

//export sub_478480
func sub_478480(win *nox_window, event C.int, arg, value C.uintptr_t) C.int {
	return C.int(handleShopEvent_478480(int(event), uintptr(arg), uintptr(value)))
}

//export sub_478650
func sub_478650(win *nox_window, event C.int, arg, value C.uintptr_t) C.int {
	return C.int(handleShopStockPointer_478650(int(event), uintptr(arg)))
}

//export sub_478970
func sub_478970(win *nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawClientShop_478970(asWindow(win), asWindowData(draw)))
}

//export sub_478C80
func sub_478C80() C.int { return C.int(drawShopStock_478C80()) }

//export sub_478E50
func sub_478E50(win *nox_window, draw *C.nox_window_data, arg C.uintptr_t) C.int {
	showShopItemTooltip_478E50(asWindow(win), asWindowData(draw), uintptr(arg))
	return 1
}
