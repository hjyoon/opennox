package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guimeter.h"

*/
import "C"

import (
	"unsafe"
)

func meterRootNative() *nox_window { return (*nox_window)(clientMeterRoot.C()) }

var clientMeterRecords = (*[7]C.nox_window_yyy)(unsafe.Pointer(clientTubeMeters))

type clientMeterState struct {
	font                              unsafe.Pointer
	barsVisible, iconPhase, iconTicks C.uint32_t
	poisoned                          C.uint32_t
	healthColor, healthShadow         C.uint32_t
	bluePotion, curePotion            C.uint32_t
	apple, meat                       C.uint32_t
}

var meterState = (*clientMeterState)(unsafe.Pointer(clientTubeState))

var (
	_ [unsafe.Sizeof(clientMeterState{})]byte = [unsafe.Sizeof(clientTubeStorage{})]byte{}
	_ [C.sizeof_nox_window_yyy]byte           = [unsafe.Sizeof(clientTubeRecord{})]byte{}
)

//export nox_client_meter_visible_storage
func nox_client_meter_visible_storage() *C.uint32_t { return &meterState.barsVisible }

func clientMeterString(key string, line int32) *wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(key), nil, internCStr(clientMeterSource), line)
}

//export nox_client_guiHealthManaState
func nox_client_guiHealthManaState(index C.int, state *C.nox_client_gui_health_mana_state) C.int {
	root := meterRootNative()
	if state == nil || root == nil || index < 0 || index >= 2 {
		return 0
	}
	meter := &clientMeterRecords[index]
	if meter.win == nil {
		return 0
	}
	state.current, state.maximum = meter.field_1, meter.field_2
	state.primary_color, state.secondary_color = meter.color_1, meter.color_2
	state.poisoned = C.int(bool2int(meterState.poisoned != 0))
	state.meter_x, state.meter_y = meterWindowPosition(meter.win)
	state.root_x, state.root_y = meterWindowPosition(root)
	state.poison_tube_ready = C.int(bool2int(clientPoisonTube != nil))
	return 1
}

//export sub_4710B0
func sub_4710B0() C.int {
	return C.int(equippedWeaponMeterTooltip_4710B0())
}

//export sub_471160
func sub_471160(parent *C.nox_window, x, y, w, h C.int) C.int {
	return C.int(bool2int(initWeaponCharges_471160(asWindow(parent), int32(x), int32(y), int32(w), int32(h))))
}

//export nox_xxx_guiHealthManaInit_4714E0
func nox_xxx_guiHealthManaInit_4714E0() C.int { return C.int(Nox_xxx_guiHealthManaInit_4714E0()) }

func init() {
	weaponMeterEventC = unsafe.Pointer(C.sub_470E90)
	weaponMeterDrawC = unsafe.Pointer(C.sub_470F40_draw)
	weaponMeterTooltipC = unsafe.Pointer(C.sub_4710B0)
	weaponChargeDrawC = unsafe.Pointer(C.sub_471250)
	weaponChargeNumberDrawC = unsafe.Pointer(C.sub_471450)
	clientMeterBottleCallbacks = clientMeterCallbacks{unsafe.Pointer(C.nox_xxx_guiBottleSlotProc_471B90), unsafe.Pointer(C.nox_xxx_guiBottleSlotDrawFn_471A80)}
	clientMeterTubeCallbacks = clientMeterCallbacks{unsafe.Pointer(C.nox_xxx_guiHealthManaTubeProc_472100), unsafe.Pointer(C.nox_xxx_guiHealthManaTubeDraw_471D10)}
	clientMeterFloatingCallbacks = clientMeterCallbacks{draw: unsafe.Pointer(C.nox_xxx_drawHealthManaBar_471C00)}
}

//export nox_xxx_guiHealthManaTubeDraw_471D10
func nox_xxx_guiHealthManaTubeDraw_471D10(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawClientTube(asWindow(win), asWindowData(draw)))
}
