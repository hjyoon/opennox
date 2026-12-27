package legacy

/*
#include "GAME2_1.h"
#include "GAME2_3.h"

*/
import "C"

func meterWindowPosition(win *C.nox_window) (C.int, C.int) {
	var x, y C.uint
	nox_client_wndGetPosition_46AA60(win, &x, &y)
	return C.int(x), C.int(y)
}

//export sub_470F40_draw
func sub_470F40_draw(win *C.nox_window, _ *C.nox_window_data) C.int {
	return C.int(drawEquippedWeaponMeter_470F40(asWindow(win), nil))
}

//export sub_471250
func sub_471250(win *C.nox_window, _ *C.nox_window_data) C.int {
	return C.int(drawWeaponCharges_471250(asWindow(win), nil))
}

//export sub_471450
func sub_471450(win *C.nox_window, _ *C.nox_window_data) C.int {
	return C.int(drawWeaponChargeNumber_471450(asWindow(win), nil))
}

//export nox_xxx_guiBottleSlotDrawFn_471A80
func nox_xxx_guiBottleSlotDrawFn_471A80(win *C.nox_window, _ *C.nox_window_data) C.int {
	return C.int(drawPotionBottleSlot_471A80(asWindow(win), nil))
}

//export nox_xxx_guiBottleSlotProc_471B90
func nox_xxx_guiBottleSlotProc_471B90(win *C.nox_window, event C.int) C.int {
	return C.int(handlePotionBottleSlotEvent_471B90(asWindow(win), int(event)))
}

//export nox_xxx_drawHealthManaBar_471C00
func nox_xxx_drawHealthManaBar_471C00(win *C.nox_window, _ *C.nox_window_data) C.int {
	return C.int(drawClientFloatingMeter(asWindow(win), nil))
}
