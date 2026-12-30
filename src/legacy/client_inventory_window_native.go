package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guiinv.h"
#include "client__gui__guimeter.h"
#include "client__gui__window.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type inventoryWindowView struct {
	panel, weapon, identify, slider, weaponHUD  *nox_window
	journal, stats, scrollUp, scrollDown, close *nox_window
}

var inventoryWindows = (*inventoryWindowView)(unsafe.Pointer(&inventoryWindowOwner))

func init() {
	inventoryWindowABI.root = inventoryWidgetCallbacks{draw: unsafe.Pointer(C.nox_xxx_movEax1Sub_4661C0)}
	inventoryWindowABI.hover = inventoryWidgetCallbacks{unsafe.Pointer(C.nox_xxx_XorEaxEaxSub_464BA0), unsafe.Pointer(C.nox_xxx_movEax1Sub_4661C0), unsafe.Pointer(C.nox_xxx_inventroryOnHovewerSub_4667E0)}
	inventoryWindowABI.initializer = unsafe.Pointer(C.sub_466220)
	inventoryWindowABI.panel = inventoryWidgetCallbacks{unsafe.Pointer(C.sub_464BD0), unsafe.Pointer(C.nox_xxx_inventoryDrawAllMB_463430), unsafe.Pointer(C.sub_466620)}
	inventoryWindowABI.overlay = inventoryWidgetCallbacks{event: unsafe.Pointer(C.sub_464BD0), draw: unsafe.Pointer(C.nox_xxx_movEax1Sub_4661C0)}
	inventoryWindowABI.alternate = inventoryWidgetCallbacks{unsafe.Pointer(C.sub_464770), unsafe.Pointer(C.sub_4625D0), unsafe.Pointer(C.sub_4661D0)}
	inventoryWindowABI.hud = inventoryWidgetCallbacks{event: unsafe.Pointer(C.nox_xxx_inventoryWndProc_464BB0), draw: unsafe.Pointer(C.nox_xxx_inventoryDrawProc_466580)}
	inventoryWindowABI.toggle = inventoryWidgetCallbacks{unsafe.Pointer(C.sub_466550), unsafe.Pointer(C.nox_xxx_movEax1Sub_4661C0), unsafe.Pointer(C.sub_466160)}
	inventoryWindowABI.sliderEvent = unsafe.Pointer(C.sub_466BF0)
	inventoryWindowABI.thumbEvent = unsafe.Pointer(C.sub_466BA0)
	inventoryWindowABI.buttonTooltip = unsafe.Pointer(C.sub_466E20)
	inventoryWindowABI.identifyDraw = unsafe.Pointer(C.sub_466F50)
}

//export nox_xxx_wndCreateInventoryMB_465E00
func nox_xxx_wndCreateInventoryMB_465E00() *C.nox_window {
	return (*C.nox_window)(newInventoryWindow().C())
}

//export sub_466220
func sub_466220(_ *C.nox_window, event C.int, senderWord, sliderValue C.uintptr_t) C.uintptr_t {
	var control *gui.Window
	if event == gui.EventControlActivated {
		control = AsWindowP(alloc.PointerFromNativeWord(uintptr(senderWord)))
	}
	return C.uintptr_t(handleInventoryPanelControl_466220(int(event), control, uintptr(sliderValue)))
}

//export sub_466550
func sub_466550(win *C.nox_window, event C.int, eventData, eventValue C.uintptr_t) C.int {
	return C.int(handleInventoryToggle_466550(int(event)))
}

//export sub_466950
func sub_466950(parent *C.nox_window) C.int {
	return C.int(bool2int(createInventoryScroll_466950(asWindow(parent))))
}

//export sub_466C40
func sub_466C40(parent *C.nox_window) C.int {
	return C.int(bool2int(createInventoryPanelButtons_466C40(asWindow(parent))))
}

//export sub_466ED0
func sub_466ED0(parent *C.nox_window) C.int {
	return C.int(bool2int(createInventoryIdentifyWindow_466ED0(asWindow(parent))))
}
