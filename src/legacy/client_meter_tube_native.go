package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guimeter.h"

*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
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
	current := sub_4615C0()
	if current == nil {
		nox_xxx_cursorSetTooltip_4776B0(clientMeterString("ToolTipCurWeapon", 881))
		return 1
	}
	text := (*wchar2_t)(memmap.PtrOff(0x5D4594, 1091968))
	nox_wcscpy(text, nox_xxx_clientAskInfoMb_4BF050(current))
	if current.flags29&0xc != 0 {
		quiverType := memmap.PtrUint32(0x5D4594, 1096292)
		if *quiverType == 0 {
			*quiverType = uint32(nox_xxx_getNameId_4E3AA0(internCStr("Quiver")))
		}
		if quiver := sub_461600(C.int(*quiverType)); quiver != nil {
			nox_wcscat(text, internWStr("\n"))
			nox_wcscat(text, nox_xxx_clientAskInfoMb_4BF050(quiver))
		}
	}
	nox_xxx_cursorSetTooltip_4776B0(text)
	return 1
}

func configureClientMeterWindow(win *nox_window, index int, procedure, draw unsafe.Pointer, label string, line int32) {
	if win == nil {
		return
	}
	nox_window_set_all_funcs(win, procedure, draw, nil)
	if label != "" {
		nox_xxx_wndWddSetTooltip_46B000(&win.draw_data, clientMeterString(label, line))
	}
	*(*uintptr)(unsafe.Pointer(&win.widget_data)) = uintptr(index)
}

func clientMeterWindow(parent *nox_window, flags, x, y, w, h C.int, index int,
	procedure, draw unsafe.Pointer, label string, line int32) *nox_window {
	win := nox_window_new(parent, flags, x, y, w, h, nil)
	configureClientMeterWindow(win, index, procedure, draw, label, line)
	return win
}

//export sub_471160
func sub_471160(parent *C.nox_window, x, y, w, h C.int) C.int {
	charges := &clientMeterRecords[5]
	icon := &clientMeterRecords[6]
	storeWindowReference(&charges.win, nox_window_new(parent, 1032, x, y, w, h, nil))
	storeWindowReference(&icon.win, nox_window_new(parent, 1032, x-17, y-15, 15, 15, nil))
	configureClientMeterWindow(charges.win, 5, nil, C.sub_471250, "ToolTipCharges", 921)
	configureClientMeterWindow(icon.win, 6, nil, C.sub_471450, "ToolTipCharges", 925)
	return C.int(bool2int(charges.win != nil))
}

//export nox_xxx_guiHealthManaInit_4714E0
func nox_xxx_guiHealthManaInit_4714E0() C.int { return C.int(Nox_xxx_guiHealthManaInit_4714E0()) }

func init() {
	clientMeterBottleCallbacks = clientMeterCallbacks{unsafe.Pointer(C.nox_xxx_guiBottleSlotProc_471B90), unsafe.Pointer(C.nox_xxx_guiBottleSlotDrawFn_471A80)}
	clientMeterTubeCallbacks = clientMeterCallbacks{unsafe.Pointer(C.nox_xxx_guiHealthManaTubeProc_472100), unsafe.Pointer(C.nox_xxx_guiHealthManaTubeDraw_471D10)}
	clientMeterFloatingCallbacks = clientMeterCallbacks{draw: unsafe.Pointer(C.nox_xxx_drawHealthManaBar_471C00)}
}

//export nox_xxx_guiHealthManaTubeDraw_471D10
func nox_xxx_guiHealthManaTubeDraw_471D10(win *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawClientTube(asWindow(win), asWindowData(draw)))
}
