package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guiinv.h"

*/
import "C"

//export nox_xxx_inventoryDrawAllMB_463430
func nox_xxx_inventoryDrawAllMB_463430(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawInventoryWindow_463430(asWindow(win)))
}

//export nox_xxx_guiDrawInventoryTray_4643B0
func nox_xxx_guiDrawInventoryTray_4643B0(left, top C.int) C.int {
	return C.int(drawInventoryTray(int32(left), int32(top)))
}
