package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guiinv.h"

*/
import "C"

import (
	"unsafe"
)

var inventoryImages = (*[C.NOX_INV_IMG_COUNT]*nox_video_bag_image_t)(unsafe.Pointer(&inventoryImageHandles))

var (
	_ [len(inventoryImageHandles)]byte = [C.NOX_INV_IMG_COUNT]byte{}
	_ [inventoryImageJournalLit]byte   = [C.NOX_INV_IMG_JOURNAL_LIT]byte{}
	_ [inventoryImageStats]byte        = [C.NOX_INV_IMG_STATS]byte{}
	_ [inventoryImageStatsLit]byte     = [C.NOX_INV_IMG_STATS_LIT]byte{}
)

//export sub_465D50_draw
func sub_465D50_draw(win *C.nox_window) C.int {
	return C.int(drawInventoryCurrentWeapon_465D50(asWindow(win)))
}

//export sub_465DE0
func sub_465DE0(value C.int) C.int { return C.int(updateInventoryPlayerLevel(int32(value))) }

//export nox_xxx_movEax1Sub_4661C0
func nox_xxx_movEax1Sub_4661C0(win *C.nox_window, data unsafe.Pointer) C.int { return 1 }

//export nox_xxx_inventoryDrawProc_466580
func nox_xxx_inventoryDrawProc_466580(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawInventoryHUD_466580(asWindow(win), asWindowData(draw)))
}

//export sub_466620
func sub_466620(control, _ C.int, packed C.uint) C.int {
	return C.int(inventoryPanelTooltip_466620(uint32(packed)))
}

//export sub_466BA0
func sub_466BA0(win *C.nox_window, event C.int, eventData, eventValue C.uintptr_t) C.int {
	return C.int(inventoryThumbPointer_466BA0(asWindow(win), int(event), uintptr(eventData), uintptr(eventValue)))
}

//export sub_466BF0
func sub_466BF0(win *C.nox_window, event C.int, eventData, eventValue C.uintptr_t) C.int {
	return C.int(inventorySliderPointer_466BF0(asWindow(win), int(event), uintptr(eventData), uintptr(eventValue)))
}

//export sub_466F50
func sub_466F50(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawInventoryIdentifyIcon_466F50(asWindow(win), asWindowData(draw)))
}

//export nox_xxx_inventoryLoadImages_467050
func nox_xxx_inventoryLoadImages_467050() *C.nox_things_imageRef_t {
	return (*C.nox_things_imageRef_t)(loadInventoryImages().C())
}
